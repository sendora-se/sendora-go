package sendora

import (
	"context"
	"log/slog"
	"math"
	"net/http"
	"time"
)

const (
	// The most that a call waits across its retries, beside its attempts. A
	// longer wait goes to the caller at once.
	retryBudget = 5 * time.Second
	// The first retry's backoff, which doubles for each retry after it up to
	// the third's, of 2 seconds.
	firstBackoff     = 500 * time.Millisecond
	backoffDoublings = 2
	// The share of the backoff that a wait has at least, which the jitter
	// raises by up to the whole backoff.
	leastOfTheBackoff = 0.5
)

// The retry rules are the TypeScript SDK's.
type caller struct {
	// One attempt at a call: its answer, or the failure that left it
	// without one.
	attempt func(context.Context, call) (reply, *Error)
	// How many attempts may follow the first.
	maxRetries int
	// Where each retry is logged, or nil for nowhere.
	logger *slog.Logger
	// A number from 0 up to 1.
	jitter func() float64
}

// The answer is the first of 2xx, and the error the last attempt's, which
// carries the call's idempotency key. A call that the caller's context ends
// returns the context's cause.
func (calls caller) perform(ctx context.Context, request call) (reply, error) {
	var waited time.Duration

	for failed := 1; ; failed++ {
		answer, failure := calls.attempt(ctx, request)
		if failure != nil && ctx.Err() != nil {
			return reply{}, endedBy(ctx)
		}

		if failure == nil {
			if answer.status >= http.StatusOK && answer.status < http.StatusMultipleChoices {
				return answer, nil
			}

			failure = refused(answer.status, answer.retryAfter, answer.body)
		}

		wait, again := calls.delay(failure, request, failed, waited)
		if !again {
			return reply{}, failure.sentUnder(request.idempotencyKey)
		}

		calls.logRetry(ctx, request, failed, failure, wait)

		if !sleep(ctx, wait) {
			return reply{}, endedBy(ctx)
		}

		waited += wait
	}
}

func endedBy(ctx context.Context) error {
	return context.Cause(ctx) //nolint:wrapcheck // a call returns the caller's own error as it is
}

// How long to wait before the attempt after the one that failed, or false
// when the failure goes to the caller: after the last retry, on a failure
// that the same call would meet again, on a call that may have run and is
// not idempotent, and on a wait past the budget.
func (calls caller) delay(failure *Error, request call, failed int, waited time.Duration) (time.Duration, bool) {
	if failed > calls.maxRetries || !failure.Retryable() {
		return 0, false
	}

	// A rate limit and sending disabled refuse a call before it runs, and a
	// connection that fails to open sends nothing, so even a call that is
	// not idempotent goes again.
	unrun := failure.Code == ErrorCodeRateLimited || failure.Code == ErrorCodeSendingDisabled || failure.details().unsent
	if !request.idempotent && !unrun {
		return 0, false
	}

	wait, given := failure.RetryAfter()
	if !given {
		wait = backoff(failed, calls.jitter())
	}

	// RetryAfter holds a wait to the longest Duration, so this never
	// overflows.
	if wait > retryBudget-waited {
		return 0, false
	}

	return wait, true
}

// From half the backoff up to one and a half times it, in whole
// milliseconds, as the TypeScript SDK rounds it.
func backoff(failed int, jitter float64) time.Duration {
	base := firstBackoff << min(failed-1, backoffDoublings)

	return time.Duration(math.Round(float64(base.Milliseconds())*(leastOfTheBackoff+jitter))) * time.Millisecond
}

// Whether the wait ran its course, rather than the caller's context ending
// it first.
func sleep(ctx context.Context, wait time.Duration) bool {
	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// A retry's line names the route's pattern and never its ids, and nothing
// of the request. A code that this release does not know could hold
// anything, so the line shows it as unknown.
func (calls caller) logRetry(ctx context.Context, request call, failed int, failure *Error, wait time.Duration) {
	if calls.logger == nil {
		return
	}

	calls.logger.LogAttrs(ctx, slog.LevelDebug, "sendora: retrying",
		slog.String("operation", request.operation),
		slog.String("route", request.route),
		slog.Int("attempt", failed),
		slog.Int("status", failure.StatusCode),
		slog.String("code", failure.Code.logged()),
		slog.Duration("delay", wait),
	)
}
