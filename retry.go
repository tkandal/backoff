package backoff

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

const (
	// DefaultMaxTries is the maximum number of calls before giving
	// up if the given function returns error,
	DefaultMaxTries = 16
	// DefaultMinWait is the default minimum time to wait for next
	// try if the given function returns error.
	DefaultMinWait = 500 * time.Millisecond
	// DefaultMaxWait is the default maximum time to wait for next
	// try if the given function returns error.
	DefaultMaxWait = 32 * time.Second
	// DefaultExponential is factor to be used for exponential
	// backoff time between tries if the given function returns error.
	DefaultExponential = 2
)

type retryOptions struct {
	MaxTries    uint
	MinWait     time.Duration
	MaxWait     time.Duration
	Exponential uint
	Debug       bool
}

// RetryOption configures the behavior of [Retry].
type RetryOption func(*retryOptions)

// MaxTries is option for how many times the given function
// should be tried if it returns error.
func MaxTries(t uint) RetryOption {
	return func(args *retryOptions) {
		args.MaxTries = t
	}
}

// MinWait is the minimum wait time before next try if
// the given function returns error.
func MinWait(d time.Duration) RetryOption {
	return func(args *retryOptions) {
		args.MinWait = d
	}
}

// MaxWait is the maximum wait time before next try
// if the given function returns error.
func MaxWait(d time.Duration) RetryOption {
	return func(args *retryOptions) {
		args.MaxWait = d
	}
}

// Exponential is factor to be used for exponential backoff
// time between tries if the given function returns error.
func Exponential(e uint) RetryOption {
	return func(args *retryOptions) {
		args.Exponential = e
	}
}

// Debug turns on or off debug logging, debug logging
// is by default turned off.
func Debug(b bool) RetryOption {
	return func(args *retryOptions) {
		args.Debug = b
	}
}

// Retry will try to execute a function maxTries, it will sleep between
// minWait to maxWait for each time the given function returns an error
// or until the context is canceled.
// The sleep interval is exponential up to maxWait.  When the number of
// tries is exhausted, the function will return the last error.
// If the given function call was successful, i.e. the given function returns
// nil, Retry will return immediately and also return nil as error.
func Retry(
	ctx context.Context,
	log *zap.SugaredLogger,
	fun func() error,
	opts ...RetryOption,
) error {
	args := &retryOptions{
		MaxTries:    DefaultMaxTries,
		MinWait:     DefaultMinWait,
		MaxWait:     DefaultMaxWait,
		Exponential: DefaultExponential,
		Debug:       false,
	}

	for _, opt := range opts {
		opt(args)
	}
	before := time.Now()
	var err error
	if err = fun(); err != nil {
		w := args.MinWait
		for i := uint(1); i < args.MaxTries && err != nil; i++ {
			select {
			case <-ctx.Done():
				log.Warnw("context canceled", "error", ctx.Err())
				return ctx.Err()
			default:
				if args.Debug {
					log.Debugw(
						fmt.Sprintf(
							"function returned an error after %d tries; trying again in %s",
							i,
							w,
						),
						"error",
						err,
					)
				}
				time.Sleep(w)
				if err = fun(); err != nil {
					if w < args.MaxWait {
						w *= time.Duration(args.Exponential)
					}
				}
			}
		}
	}
	if err != nil && args.Debug {
		log.Debugw(
			fmt.Sprintf(
				"maximum number of calls exhausted after %d tries; total elapsed time %s",
				args.MaxTries,
				time.Since(before),
			),
			"error",
			err,
		)
	}
	return err
}
