package batcher

import (
	"context"
	"sync"
	"testing"
	"time"

	bjclock "github.com/benbjohnson/clock"
	"github.com/mlilley/ha-logger/internal/batcher"
	"github.com/mlilley/ha-logger/test/mocks"
	"github.com/stretchr/testify/assert"
)

func setup(mu *sync.Mutex, maxItems int, maxWait time.Duration) (mockClock *bjclock.Mock, itemCh chan int, flushCh chan struct{}, flushed *[][]int, ctx context.Context, cancel context.CancelFunc) {
	mockClock = bjclock.NewMock()
	clk := mocks.MockClock{C: mockClock}
	itemCh = make(chan int)
	flushCh = make(chan struct{})
	flushed = &[][]int{}
	flusher := func(batch []int) {
		copy := append([]int(nil), batch...)
		tmp := append(*flushed, copy)
		flushed = &tmp
		flushCh <- struct{}{}
	}
	ctx, cancel = context.WithCancel(context.Background())
	go batcher.Batcher(
		ctx,
		clk,
		itemCh,
		maxItems,
		maxWait,
		flusher,
	)
	return
}

func waitFlush(t, flushCh chan struct{}) {
	select {
	case <-flushCh:

	}
}

func Test_Batcher_batches_by_size(t *testing.T) {
	mu := sync.Mutex{}

	// Bug: test doesn't know if batcher has flushed when checking
	// len(flushed), even with the mutex.
	// Fix is to synchronize on flusher using a channel written to
	// by flusher, but that's a shit tonne extra code in the test.

	_, itemCh, flushCh, _, cancel := setup(&mu, 5, 5*time.Second)
	defer cancel()

	assert.Equal(t, 0, len(*flushed), "Should have no batches")
	mu.Unlock()
	itemCh <- 1
	itemCh <- 2
	itemCh <- 3
	itemCh <- 4
	mu.Lock()
	assert.Equal(t, 0, len(*flushed), "Should still have no batches")
	mu.Unlock()
	itemCh <- 5
	mu.Lock()
	assert.Equal(t, 1, len(*flushed), "Should have 1 batch")
	mu.Unlock()
	itemCh <- 6
	itemCh <- 7
	itemCh <- 8
	itemCh <- 9
	mu.Lock()
	assert.Equal(t, 1, len(*flushed), "Should still have 1 batch")
	mu.Unlock()
	itemCh <- 10
	mu.Lock()
	assert.Equal(t, 2, len(*flushed), "Should have 2 batches")
	mu.Unlock()
}

//func Test_Batcher_batches_by_size_multi(t *testing.T)

// 	if len(flushedBatches) != 0 {
// 		t.Fatalf("flushed batches not 0")
// 	}
// 	itemCh <- 1
// 	itemCh <- 2
// 	if len(flushedBatches) != 0 {
// 		t.Fatalf("flushed batches not 0")
// 	}

// 	mock.Add(4 * time.Second)

// 	mu.Lock()
// 	if len(got) != 0 {
// 		t.Fatalf("unexpected flush before timeout: %+v", got)
// 	}
// 	mu.Unlock()

// 	// Hit the time limit: should flush [1,2]
// 	mock.Add(1 * time.Second)

// 	mock.Add(0) // yield
// 	mu.Lock()
// 	if len(got) != 1 || len(got[0]) != 2 || got[0][0] != 1 || got[0][1] != 2 {
// 		t.Fatalf("expected flush [1,2], got %+v", got)
// 	}
// 	mu.Unlock()

// 	// Now test size flush: send 3 quickly => flush [3,4,5]
// 	itemCh <- 3
// 	itemCh <- 4
// 	itemCh <- 5

// 	mock.Add(0)
// 	mu.Lock()
// 	if len(got) != 2 || len(got[1]) != 3 {
// 		t.Fatalf("expected size flush [3,4,5], got %+v", got)
// 	}
// 	mu.Unlock()

// 	// Close input; remaining items (none) flushed and exit
// 	close(itemCh)
// 	mock.Add(10 * time.Second)
// }

func Test_Batcher_validates_maxItems(t *testing.T) {
	clk := mocks.MockClock{C: bjclock.NewMock()}
	itemCh := make(chan int)
	flusher := func([]int) {}

	assert.NotPanics(t, func() {
		close(itemCh) // needed to make Batcher exit
		batcher.Batcher(context.Background(), clk, itemCh, 1, 5*time.Second, flusher)
	}, "Batcher should not panic when maxItems is > 0")

	assert.Panics(t, func() {
		batcher.Batcher(context.Background(), clk, itemCh, 0, 5*time.Second, flusher)
	}, "Batcher should panic when maxItems is <= 0")
}

func Test_Batcher_validates_maxWait(t *testing.T) {
	clk := mocks.MockClock{C: bjclock.NewMock()}
	itemCh := make(chan int)
	flusher := func([]int) {}

	assert.NotPanics(t, func() {
		close(itemCh) // needed to make Batcher exit
		batcher.Batcher(context.Background(), clk, itemCh, 5, 5*time.Second, flusher)
	}, "Batcher should not panic when maxWait is >= 0")

	assert.Panics(t, func() {
		batcher.Batcher(context.Background(), clk, itemCh, 5, -1*time.Second, flusher)
	}, "Batcher should panic when maxItems is <= 0")
}
