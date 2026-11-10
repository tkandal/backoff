package backoff

import (
	"fmt"
	"time"

	"go.uber.org/zap"
)

// Retry will try to execute a function maxTries, it will sleep between
// minWait to maxWait for each time the given function returns an error.
// The sleep interval is exponential up to maxWait.  When the number of
// tries is exhausted, the function will return the last error.
// If the given function call was successful, i.e. the given function returns
// nil, Retry will return immediately and also return nil as error.
func Retry(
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
			log.Warnw(
				fmt.Sprintf("function returned an error; trying again in %s", w),
				"error",
				err,
			)
			time.Sleep(w)
			if err = fun(); err != nil {
				if w < maxWait {
					w *= 2
				}
			}
		}
	}
	return err
}
