package batcher

import (
	"context"
	"time"

	"github.com/mlilley/ha-logger/internal/clock"
)

// Batcher accumulates items from itemCh until either maxItems received or
// maxWait elapsed, then invokes flush callback with the accumulated items.
// Returns when ctx is done, or itemCh is closed and remaining items are
// flushed.
//
// On context cnacellation, performs bounded drain until ctx.Done().
//
// Params:
//   - ctx: context
//   - clk: injected clock implementation
//   - itemCh: input channel providing items to batch
//   - maxItems: max no. items per batch
//   - maxWait: max time to wait before flushing a partial batch (0 to batch on size only)
//   - flush: callback invoked to flush batch
func Batcher[T any](
	ctx context.Context,
	clk clock.Clock,
	itemCh <-chan T,
	maxItems int,
	maxWait time.Duration,
	flush func([]T),
) {
	// validate inputs
	if maxItems <= 0 {
		panic("maxItems must be > 0")
	}
	if maxWait < 0 {
		panic("maxWait must be >= 0")
	}

	// if maxWait set to 0; disable batching by time (waits ~forever)
	if maxWait == 0 {
		maxWait = time.Duration(1<<63 - 1)
	}

	batch := make([]T, 0, maxItems)
	var timer clock.Timer
	var timeout <-chan time.Time

	startTimer := func() {
		if timer == nil {
			timer = clk.NewTimer(maxWait)
		} else {
			timer.Reset(maxWait)
		}
		timeout = timer.C()
	}

	stopTimer := func() {
		if timer == nil {
			return
		}
		if !timer.Stop() {
			// already fired; drain channel
			select {
			case <-timer.C():
			default:
			}
		}
		timeout = nil
	}

	flushBatch := func() {
		if len(batch) == 0 {
			return
		}
		flush(batch)
		batch = batch[:0]
	}

	for {
		select {

		case <-ctx.Done():
			// stop signalled; drain remaining, then exit

		drainloop:
			for {
				select {
				case item, ok := <-itemCh:
					// if input closed; stop draining
					if !ok {
						break drainloop
					}
					batch = append(batch, item)
					// if batch full; flush
					if len(batch) >= maxItems {
						flushBatch()
					}
				default:
					// input empty; stop draining
					break drainloop
				}
			}
			flushBatch()
			stopTimer()
			return

		case item, ok := <-itemCh:
			// received item or input closed

			// if input closed; flush, then exit
			if !ok {
				flushBatch()
				stopTimer()
				return
			}

			batch = append(batch, item)

			// if first item of batch; start batch timer
			if len(batch) == 1 {
				startTimer()
			}

			// if batch full; flush
			if len(batch) >= maxItems {
				flushBatch()
				stopTimer()
			}

		case <-timeout:
			// batch timer timed out

			// flush!
			flushBatch()
			stopTimer()
		}
	}
}
