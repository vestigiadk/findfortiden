package store

import (
	"context"
	"net"
	"time"
)

const connectAttempts = 5

// retry prøver igen med voksende pause. Private netværk kan være utilgængelige
// kortvarigt, lige efter at en serverless container er startet.
func retry[T any](ctx context.Context, pause time.Duration, f func() (T, error)) (T, error) {
	for attempt := 1; ; attempt++ {
		v, err := f()
		if err == nil || attempt == connectAttempts {
			return v, err
		}
		select {
		case <-ctx.Done():
			return v, err
		case <-time.After(pause):
			pause *= 2
		}
	}
}

func retryDial(dial func(context.Context, string, string) (net.Conn, error), pause time.Duration) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		return retry(ctx, pause, func() (net.Conn, error) { return dial(ctx, network, addr) })
	}
}

func retryLookup(lookup func(context.Context, string) ([]string, error), pause time.Duration) func(context.Context, string) ([]string, error) {
	return func(ctx context.Context, host string) ([]string, error) {
		return retry(ctx, pause, func() ([]string, error) { return lookup(ctx, host) })
	}
}
