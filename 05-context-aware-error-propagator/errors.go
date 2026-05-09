package main

import (
	"context"
	"errors"
	"time"
)

type AuthError struct {
	Msg        string
	StatusCode int
	Err        error
}

func (e AuthError) Error() string {
	return e.Msg
}
func (e AuthError) Unwrap() error {
	return e.Err
}

// impelemnt the timeout and also temproray
func (e AuthError) Timeout() bool {
	type timeout interface {
		Timeout() bool
	}

	if te, ok := e.Err.(timeout); ok {
		return te.Timeout()
	}

	return errors.Is(e.Err, context.DeadlineExceeded)
}

func (e AuthError) Temporary() bool {
	type temporary interface {
		Temporary() bool
	}

	if te, ok := e.Err.(temporary); ok {
		return te.Temporary()
	}

	return errors.Is(e.Err, context.DeadlineExceeded) || errors.Is(e.Err, context.Canceled)
}

type StorageQuotaError struct {
	Msg       string
	ResetTime time.Duration
	Err       error
}

func (e StorageQuotaError) Error() string {
	return e.Msg
}
func (e StorageQuotaError) Unwrap() error {
	return e.Err
}
func (e StorageQuotaError) Timeout() bool {
	type timeout interface {
		Timeout() bool
	}

	if te, ok := e.Err.(timeout); ok {
		return te.Timeout()
	}

	return errors.Is(e.Err, context.DeadlineExceeded)
}
func (e StorageQuotaError) Temporary() bool {
	type temporary interface {
		Temporary() bool
	}

	if te, ok := e.Err.(temporary); ok {
		return te.Temporary()
	}

	return errors.Is(e.Err, context.DeadlineExceeded) || errors.Is(e.Err, context.Canceled)
}

type MetadataError struct {
	Msg string
	Err error
}

func (e MetadataError) Error() string {
	return e.Msg
}
func (e MetadataError) Unwrap() error {
	return e.Err
}
func (e MetadataError) Timeout() bool {
	type timeout interface {
		Timeout() bool
	}

	if te, ok := e.Err.(timeout); ok {
		return te.Timeout()
	}

	return errors.Is(e.Err, context.DeadlineExceeded)
}
func (e MetadataError) Temporary() bool {
	type temporary interface {
		Temporary() bool
	}

	if te, ok := e.Err.(temporary); ok {
		return te.Temporary()
	}

	return errors.Is(e.Err, context.DeadlineExceeded) || errors.Is(e.Err, context.Canceled)
}
