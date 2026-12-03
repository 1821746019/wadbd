package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"fmt"
	"io"
	"math/big"
	"net"
	"testing"
	"time"
)

func packet(command string, version uint32, payload []byte) []byte {
	b := make([]byte, 24+len(payload))
	copy(b, command)
	binary.LittleEndian.PutUint32(b[4:], version)
	binary.LittleEndian.PutUint32(b[12:], uint32(len(payload)))
	binary.LittleEndian.PutUint32(b[20:], ^binary.LittleEndian.Uint32(b))
	copy(b[24:], payload)
	return b
}

func TestRelayRefusesLegacyADB(t *testing.T) {
	for _, response := range []string{"AUTH", "CNXN"} {
		t.Run(response, func(t *testing.T) { checkLegacyRejection(t, response) })
	}
}

func checkLegacyRejection(t *testing.T, response string) {
	client, relayClient := net.Pipe()
	upstream, relayUpstream := net.Pipe()
	defer client.Close()
	defer upstream.Close()
	go func() {
		defer upstream.Close()
		io.ReadFull(upstream, make([]byte, 24))
		upstream.Write(packet(response, 1, []byte("legacy payload")))
	}()
	go func() {
		defer relayClient.Close()
		defer relayUpstream.Close()
		relayADB(relayClient, relayUpstream)
	}()
	client.SetDeadline(time.Now().Add(time.Second))
	if _, err := client.Write(packet("CNXN", 0x01000001, nil)); err != nil {
		t.Fatal(err)
	}
	if received, _ := io.ReadAll(client); len(received) != 0 {
		t.Fatalf("legacy bytes leaked: %q", received)
	}
}

func TestRelayPreservesEndToEndTLSAndRejectsUntrustedClient(t *testing.T) {
	serverCert, serverRoots := newCertificate(t, "adbd")
	clientCert, clientRoots := newCertificate(t, "paired adb host")
	otherCert, _ := newCertificate(t, "unknown host")
	for _, tc := range []struct {
		name        string
		cert        tls.Certificate
		wantSuccess bool
	}{
		{"paired", clientCert, true}, {"unpaired", otherCert, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, relayClient := net.Pipe()
			upstream, relayUpstream := net.Pipe()
			defer client.Close()
			defer upstream.Close()
			serverResult := make(chan error, 1)
			for _, conn := range []net.Conn{client, upstream} {
				conn.SetDeadline(time.Now().Add(3 * time.Second))
			}
			go func() {
				defer upstream.Close()
				serverResult <- serveTLS(upstream, serverCert, clientRoots)
			}()
			go func() {
				defer relayClient.Close()
				defer relayUpstream.Close()
				relayADB(relayClient, relayUpstream)
			}()
			if _, err := client.Write(packet("CNXN", 0x01000001, []byte("host::\x00"))); err != nil {
				t.Fatal(err)
			}
			response := make([]byte, 24)
			if _, err := io.ReadFull(client, response); err != nil || string(response[:4]) != "STLS" {
				t.Fatalf("STLS: %q, %v", response, err)
			}
			if _, err := client.Write(packet("STLS", 0x01000000, nil)); err != nil {
				t.Fatal(err)
			}
			encrypted := tls.Client(client, &tls.Config{RootCAs: serverRoots, ServerName: "adbd", Certificates: []tls.Certificate{tc.cert}, MinVersion: tls.VersionTLS13})
			err := encrypted.HandshakeContext(context.Background())
			var payload []byte
			if err == nil {
				payload, err = io.ReadAll(encrypted)
			}
			serverErr := <-serverResult
			if tc.wantSuccess {
				if err != nil || serverErr != nil || string(payload) != "encrypted device payload" {
					t.Fatalf("payload=%q client=%v server=%v", payload, err, serverErr)
				}
			} else if serverErr == nil || len(payload) != 0 {
				t.Fatalf("unauthorized client reached payload: %q / %v", payload, serverErr)
			}
		})
	}
}

func serveTLS(conn net.Conn, cert tls.Certificate, clients *x509.CertPool) error {
	if _, err := io.ReadFull(conn, make([]byte, 31)); err != nil {
		return err
	}
	if _, err := conn.Write(packet("STLS", 0x01000000, nil)); err != nil {
		return err
	}
	header := make([]byte, 24)
	if _, err := io.ReadFull(conn, header); err != nil {
		return err
	}
	if string(header[:4]) != "STLS" {
		return fmt.Errorf("client did not reply STLS")
	}
	tlsConn := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: clients, MinVersion: tls.VersionTLS13})
	if _, err := tlsConn.Write([]byte("encrypted device payload")); err != nil {
		return err
	}
	return tlsConn.Close()
}

func newCertificate(t *testing.T, name string) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{name}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, IsCA: true, BasicConstraintsValid: true}
	raw, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(raw)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	return tls.Certificate{Certificate: [][]byte{raw}, PrivateKey: key}, roots
}
