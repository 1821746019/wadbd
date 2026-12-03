package main

import (
	"fmt"
	"syscall"
)

// Open before the first snapshot so a startup-time change cannot be missed.
func watchModule(dir string, wake func(), fatal func(error)) error {
	fd, err := syscall.InotifyInit1(syscall.IN_CLOEXEC)
	if err != nil {
		return err
	}
	mask := uint32(syscall.IN_CREATE | syscall.IN_DELETE | syscall.IN_MOVED_FROM | syscall.IN_MOVED_TO | syscall.IN_DELETE_SELF | syscall.IN_MOVE_SELF)
	if _, err := syscall.InotifyAddWatch(fd, dir, mask); err != nil {
		syscall.Close(fd)
		return err
	}
	go func() {
		defer syscall.Close(fd)
		buf := make([]byte, 4096)
		for {
			n, err := syscall.Read(fd, buf)
			if err == syscall.EINTR {
				continue
			}
			if err != nil || n == 0 {
				fatal(fmt.Errorf("module file watcher stopped: %v", err))
				return
			}
			wake()
		}
	}()
	return nil
}

func watchNetwork(wake func(), fatal func(error)) error {
	fd, err := syscall.Socket(syscall.AF_NETLINK, syscall.SOCK_RAW|syscall.SOCK_CLOEXEC, syscall.NETLINK_ROUTE)
	if err != nil {
		return err
	}
	// IPv4 assignment/removal and link changes can both affect the Wi-Fi bind.
	const linkGroup = 1
	const ipv4AddressGroup = 0x10
	if err := syscall.Bind(fd, &syscall.SockaddrNetlink{Family: syscall.AF_NETLINK, Groups: linkGroup | ipv4AddressGroup}); err != nil {
		syscall.Close(fd)
		return err
	}
	go func() {
		defer syscall.Close(fd)
		buf := make([]byte, 8192)
		for {
			n, _, err := syscall.Recvfrom(fd, buf, 0)
			if err == syscall.EINTR {
				continue
			}
			// The event is a hint; an overflow also calls for a fresh snapshot.
			if err == syscall.ENOBUFS {
				wake()
				continue
			}
			if err != nil || n == 0 {
				fatal(fmt.Errorf("network watcher stopped: %v", err))
				return
			}
			wake()
		}
	}()
	return nil
}
