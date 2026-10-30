package client

import (
	"context"
	"math/rand/v2"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const maxAttempts = 5
const baseBackoff = 100
const maxBackoff = 2 * time.Second

func retry(ctx context.Context, f func() error) error {
	for i := range maxAttempts {
		err := f()
		if err == nil {
			return nil
		}
		if !isRetryable(err) {
			return err
		}
		backoff := min(time.Duration(baseBackoff<<i)*time.Millisecond, maxBackoff)
		jitter := time.Duration(rand.IntN(50)) * time.Millisecond
		if i == maxAttempts-1 {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(backoff + jitter):
		}
	}
	return nil
}

func isRetryable(err error) bool {
	switch status.Code(err) {
	case codes.Aborted, codes.Unavailable, codes.ResourceExhausted:
		return true
	default:
		return false
	}
}
