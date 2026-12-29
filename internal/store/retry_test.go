package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetry(t *testing.T) {
	failure := errors.New("ingen forbindelse")
	for name, c := range map[string]struct {
		failures, wantCalls int
		wantErr             error
	}{
		"første forsøg": {0, 1, nil},
		"tredje forsøg": {2, 3, nil},
		"giver op":      {99, connectAttempts, failure},
	} {
		calls := 0
		_, err := retry(t.Context(), time.Microsecond, func() (int, error) {
			calls++
			if calls <= c.failures {
				return 0, failure
			}
			return 1, nil
		})
		if calls != c.wantCalls || !errors.Is(err, c.wantErr) {
			t.Errorf("%s: %d kald, fejl %v", name, calls, err)
		}
	}
}

func TestRetryStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	calls := 0
	retry(ctx, time.Hour, func() (int, error) { calls++; return 0, errors.New("fejl") })
	if calls != 1 {
		t.Errorf("ventede ét kald, fik %d", calls)
	}
}
