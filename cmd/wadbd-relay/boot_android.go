package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"
)

func waitBoot(dir string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	events := newEventSource()
	if err := watchModule(dir, events.wake, events.fatal); err != nil {
		return err
	}
	if err := watchNetwork(events.wake, events.fatal); err != nil {
		return err
	}
	properties := newPropertySource("sys.boot_completed", "wifi.interface")
	properties.watch(events.wake)
	err := reconcileOnEvents(ctx, events.wakeups, func() (bool, error) {
		if err := events.failure(); err != nil {
			return false, err
		}
		if _, err := os.Stat(filepath.Join(dir, "tls-on-boot")); err != nil {
			return false, err
		}
		if moduleDisabled(dir) {
			return false, errors.New("module is disabled or being removed")
		}
		values := properties.snapshot()
		if values["sys.boot_completed"] != "1" {
			return true, nil
		}
		_, err := wifiIPv4(values["wifi.interface"])
		return err != nil, nil
	})
	if err != nil {
		return err
	}
	return ctx.Err()
}
