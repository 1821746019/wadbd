package main

import "context"

type eventSource struct {
	wakeups chan struct{}
	errors  chan error
}

func newEventSource() *eventSource {
	return &eventSource{wakeups: make(chan struct{}, 1), errors: make(chan error, 1)}
}

func (events *eventSource) wake() {
	select {
	case events.wakeups <- struct{}{}:
	default:
	}
}

func (events *eventSource) fatal(err error) {
	select {
	case events.errors <- err:
	default:
	}
	events.wake()
}

func (events *eventSource) failure() error {
	select {
	case err := <-events.errors:
		return err
	default:
		return nil
	}
}

func reconcileOnEvents(ctx context.Context, wakeups <-chan struct{}, reconcile func() (bool, error)) error {
	for {
		again, err := reconcile()
		if err != nil || !again {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-wakeups:
		}
	}
}
