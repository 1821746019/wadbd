package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestRouteReconcilesOnlyOnEvents(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wakeups := make(chan struct{}, 1)
	calls := make(chan int, 16)
	var reads atomic.Int32
	done := make(chan error, 1)
	go func() {
		done <- reconcileOnEvents(ctx, wakeups, func() (bool, error) {
			count := int(reads.Add(1))
			calls <- count
			return count < 2, nil
		})
	}()
	select {
	case <-calls:
	case <-time.After(time.Second):
		t.Fatal("initial state was not read")
	}
	select {
	case <-calls:
		t.Fatal("received a second read without an event")
	case <-time.After(30 * time.Millisecond):
	}
	wakeups <- struct{}{}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("event was ignored")
	}
	if reads.Load() != 2 {
		t.Fatalf("got %d reads", reads.Load())
	}
}

func TestRouteWatchFailureIsNotSilentlyIgnored(t *testing.T) {
	ctx := context.Background()
	stop := errors.New("required watcher failed")
	err := reconcileOnEvents(ctx, make(chan struct{}), func() (bool, error) { return false, stop })
	if !errors.Is(err, stop) {
		t.Fatalf("got %v, want fatal watcher failure", err)
	}
}
