package backoff

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

const (
	sleepFactor = 2
)

// Retry will try to execute a function maxTries, it will sleep between
// minWait to maxWait for each time the given function returns an error
// or until the context is canceled.
// The sleep interval is exponential up to maxWait.  When the number of
// tries is exhausted, the function will return the last error.
// If the given function call was successful, i.e. the given function returns
// nil, Retry will return immediately and also return nil as error.
func Retry(
	ctx context.Context,
	minWait time.Duration,
	maxWait time.Duration,
	maxTries int,
	log *zap.SugaredLogger,
	fun func() error,
) error {
	var err error
	if err = fun(); err != nil {
		w := minWait
		for i := 0; i < maxTries && err != nil; i++ {
			select {
			case <-ctx.Done():
				log.Warnw("context canceled", "error", ctx.Err())
				return ctx.Err()
			default:
				log.Warnw(
					fmt.Sprintf("function returned an error; trying again in %s", w),
					"error",
					err,
				)
				time.Sleep(w)
				if err = fun(); err != nil {
					if w < maxWait {
						w *= sleepFactor
					}
				}
			}
		}
	}
	return err
}
