package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"
)

const (
	MAX_RETRIES = 5
)

var (
	ErrTransient = errors.New("transient failure")
)

type Retryer struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxDelay   time.Duration
}

func (r *Retryer) Do(ctx context.Context, fn func(context.Context) error) error {
	var (
		lastError error
	)
	t := time.NewTimer(0)
	if !t.Stop() {
		<-t.C
	}
	// according to the func desc there is no need to call stop or defer the gc can collect it
	for attempt := 1; attempt <= r.MaxRetries; attempt++ {
		err := fn(ctx)
		if err == nil {
			return nil
		}
		// check the error here
		if !isTransient(err) {
			return fmt.Errorf("failed after %d attempts: %w", attempt, err)
		}
		lastError = err
		// don't try again
		if attempt == r.MaxRetries {
			break
		}
		// calc the backoff
		delay := min(r.BaseDelay*(1<<(attempt-1)), r.MaxDelay)

		// add some jitter to the delay
		delay += time.Duration(rand.Int63n(int64(delay / 10)))
		// wait for the delay
		t.Reset(delay)
		select {
		case <-t.C:
			// if the timer expired, then the context is still valid
		case <-ctx.Done():
			return fmt.Errorf("context done: %w", ctx.Err())
		}
	}
	return fmt.Errorf("failed after %d attempts: %w", r.MaxRetries, lastError)
}
func isTransient(err error) bool {
	if errors.Is(err, ErrTransient) {
		return true
	}
	// check if it a tiemout
	var netError interface{ Timeout() bool }
	if errors.As(err, &netError) {
		return netError.Timeout()
	}
	return false
}

type timeoutError struct {
	error
}

func (e timeoutError) Timeout() bool { return true }

func mockDB(ctx context.Context) error {
	// simulate success
	if rand.Intn(2) == 0 {
		return nil
	}
	// simulate a transient error
	if rand.Intn(10) == 0 {
		return ErrTransient
	}
	// simulate a timeout
	return timeoutError{errors.New("timeout")}
}
func main() {
	var r Retryer
	r.MaxRetries = MAX_RETRIES
	r.BaseDelay = 100 * time.Millisecond
	r.MaxDelay = 2 * time.Second
	err := r.Do(context.Background(), mockDB)
	if err != nil {
		fmt.Println(err)
	}
}
