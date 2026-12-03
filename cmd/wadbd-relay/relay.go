package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

const (
	adbHeaderSize        = 24
	adbInitialPayloadMax = 4096
	adbTLSVersion        = 0x01000000
	negotiationTimeout   = 5 * time.Second
)

func readADBPacket(r io.Reader, command string, maxPayload uint32) ([]byte, error) {
	header := make([]byte, adbHeaderSize)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, err
	}
	if string(header[:4]) != command || binary.LittleEndian.Uint32(header[20:]) != ^binary.LittleEndian.Uint32(header) {
		return nil, fmt.Errorf("expected valid ADB %s header", command)
	}
	size := binary.LittleEndian.Uint32(header[12:])
	if size > maxPayload {
		return nil, fmt.Errorf("invalid %s payload length: %d", command, size)
	}
	packet := append(header, make([]byte, size)...)
	_, err := io.ReadFull(r, packet[adbHeaderSize:])
	return packet, err
}

func passADBPacket(dst, src net.Conn, command string, maxPayload uint32) error {
	packet, err := readADBPacket(src, command, maxPayload)
	if err != nil {
		return err
	}
	if command == "STLS" && binary.LittleEndian.Uint32(packet[4:]) != adbTLSVersion {
		return errors.New("unsupported ADB STLS version")
	}
	_, err = dst.Write(packet)
	return err
}

// TLS is negotiated by the original ADB endpoints, never terminated here.
// Reject legacy AUTH or cleartext CNXN from a stale or incorrect upstream port.
func relayADB(client, upstream net.Conn) error {
	deadline := time.Now().Add(negotiationTimeout)
	if err := client.SetDeadline(deadline); err != nil {
		return err
	}
	if err := upstream.SetDeadline(deadline); err != nil {
		return err
	}
	if err := passADBPacket(upstream, client, "CNXN", adbInitialPayloadMax); err != nil {
		return err
	}
	if err := passADBPacket(client, upstream, "STLS", 0); err != nil {
		return err
	}
	if err := passADBPacket(upstream, client, "STLS", 0); err != nil {
		return err
	}
	if err := client.SetDeadline(time.Time{}); err != nil {
		return err
	}
	if err := upstream.SetDeadline(time.Time{}); err != nil {
		return err
	}

	copied := make(chan error, 1)
	go func() {
		_, err := io.Copy(upstream, client)
		client.Close()
		upstream.Close()
		copied <- err
	}()
	_, err := io.Copy(client, upstream)
	// Either endpoint may go away first; ADB does not use a TCP half-close.
	client.Close()
	upstream.Close()
	<-copied
	return err
}
