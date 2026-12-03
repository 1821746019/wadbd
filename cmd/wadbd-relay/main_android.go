package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	fixedPort       = 5555
	refreshInterval = 2 * time.Second
	maxClients      = 32
	socketName      = ".relay.sock"
)

type route struct {
	wifiAddr   netip.Addr
	targetPort uint16
}

type listenerState struct {
	route    route
	listener net.Listener
	cancel   context.CancelFunc
}

func main() {
	if len(os.Args) != 3 || (os.Args[1] != "serve" && os.Args[1] != "status") {
		log.Fatal("usage: wadbd-relay {serve|status} MODULE_DIR")
	}
	if os.Geteuid() != 0 {
		log.Fatal("root required")
	}
	var err error
	if os.Args[1] == "serve" {
		err = serve(os.Args[2])
	} else {
		err = query(os.Args[2])
	}
	if err != nil {
		log.Fatal(err)
	}
}

func query(dir string) error {
	conn, err := net.DialTimeout("unix", filepath.Join(dir, socketName), time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(time.Second))
	line, err := bufio.NewReader(io.LimitReader(conn, 128)).ReadString('\n')
	if err != nil {
		return err
	}
	address, err := netip.ParseAddrPort(strings.TrimSpace(line))
	if err != nil || address.Port() != fixedPort {
		return errors.New("TLS relay is not listening")
	}
	fmt.Println(address)
	return nil
}

func serve(dir string) error {
	lock, err := os.OpenFile(filepath.Join(dir, ".relay.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	socket := filepath.Join(dir, socketName)
	if err := os.Remove(socket); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	monitor, err := net.Listen("unix", socket)
	if err != nil {
		return err
	}
	defer monitor.Close()
	if err := os.Chmod(socket, 0600); err != nil {
		return err
	}
	var ready atomic.Value
	ready.Store("")
	go func() {
		for {
			conn, err := monitor.Accept()
			if err != nil {
				return
			}
			conn.SetWriteDeadline(time.Now().Add(time.Second))
			fmt.Fprintln(conn, ready.Load().(string))
			conn.Close()
		}
	}()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()
	clients := make(chan struct{}, maxClients)
	var state *listenerState
	closeListener := func() {
		if state == nil {
			return
		}
		ready.Store("")
		state.cancel()
		state.listener.Close()
		state = nil
	}
	defer closeListener()
	var previousError string
	for {
		next, enabled, err := readRoute(ctx, dir)
		if err != nil || state != nil && state.route != next {
			closeListener()
		}
		if !enabled {
			return err
		}
		if err == nil && state == nil {
			state, err = listen(ctx, next, clients)
			if err == nil {
				ready.Store(state.listener.Addr().String())
			}
		}
		if err == nil {
			previousError = ""
		} else if err.Error() != previousError {
			previousError = err.Error()
			log.Print(err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func readRoute(ctx context.Context, dir string) (route, bool, error) {
	if _, err := os.Stat(filepath.Join(dir, ".relay-enabled")); err != nil {
		return route{}, false, nil
	}
	for _, flag := range []string{"disable", "remove"} {
		if _, err := os.Stat(filepath.Join(dir, flag)); !errors.Is(err, os.ErrNotExist) {
			return route{}, false, nil
		}
	}
	queryCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	raw, err := exec.CommandContext(queryCtx, "/system/bin/getprop").Output()
	if err != nil {
		return route{}, true, err
	}
	properties := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, found := strings.Cut(line, "]: [")
		if found {
			properties[strings.TrimPrefix(key, "[")] = strings.TrimSuffix(value, "]")
		}
	}
	if properties["persist.adb.tls_server.enable"] != "1" {
		return route{}, false, nil
	}
	if properties["ro.adb.secure"] != "1" {
		return route{}, false, errors.New("native ADB authentication is required")
	}
	legacy := properties["service.adb.tcp.port"]
	if legacy == "" {
		legacy = properties["persist.adb.tcp.port"]
	}
	legacyPort, _ := strconv.ParseUint(legacy, 10, 16)
	if legacyPort == fixedPort {
		return route{}, true, errors.New("legacy ADB owns port 5555; disable it separately first")
	}
	port, err := strconv.ParseUint(properties["service.adb.tls.port"], 10, 16)
	if err != nil || port == 0 || port == fixedPort || properties["init.svc.adbd"] != "running" {
		return route{}, true, errors.New("no usable native TLS listener yet")
	}
	ifaceName := properties["wifi.interface"]
	if ifaceName == "" {
		ifaceName = "wlan0"
	}
	iface, err := net.InterfaceByName(ifaceName)
	if err != nil {
		return route{}, true, err
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return route{}, true, err
	}
	for _, addr := range addrs {
		prefix, err := netip.ParsePrefix(addr.String())
		if err == nil && prefix.Addr().Is4() && prefix.Addr().IsGlobalUnicast() {
			return route{wifiAddr: prefix.Addr(), targetPort: uint16(port)}, true, nil
		}
	}
	return route{}, true, errors.New("Wi-Fi has no usable IPv4 address")
}

func listen(ctx context.Context, next route, clients chan struct{}) (*listenerState, error) {
	l, err := net.Listen("tcp4", netip.AddrPortFrom(next.wifiAddr, fixedPort).String())
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		for {
			client, err := l.Accept()
			if err != nil {
				return
			}
			select {
			case clients <- struct{}{}:
				go func() {
					defer func() { <-clients }()
					defer client.Close()
					dialer := net.Dialer{Timeout: time.Second}
					upstream, err := dialer.DialContext(ctx, "tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(next.targetPort))))
					if err != nil {
						return
					}
					defer upstream.Close()
					stop := context.AfterFunc(ctx, func() { client.Close(); upstream.Close() })
					defer stop()
					_ = relayADB(client, upstream)
				}()
			default:
				client.Close()
			}
		}
	}()
	return &listenerState{route: next, listener: l, cancel: cancel}, nil
}
