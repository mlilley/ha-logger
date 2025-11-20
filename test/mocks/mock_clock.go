package mocks

import (
	"time"

	bjclock "github.com/benbjohnson/clock"
	"github.com/mlilley/ha-logger/internal/clock"
)

type MockClock struct {
	C *bjclock.Mock
}

func (mock MockClock) Now() time.Time {
	return mock.C.Now()
}

func (mock MockClock) Sleep(duration time.Duration) {
	mock.C.Sleep(duration)
}

func (mock MockClock) After(duration time.Duration) <-chan time.Time {
	return mock.C.After(duration)
}

func (mock MockClock) NewTimer(duration time.Duration) clock.Timer {
	return MockTimer{mock.C.Timer(duration)}
}

func (mock MockClock) NewTicker(duration time.Duration) clock.Ticker {
	return MockTicker{mock.C.Ticker(duration)}
}

type MockTimer struct {
	t *bjclock.Timer
}

func (mock MockTimer) C() <-chan time.Time {
	return mock.t.C
}
func (mock MockTimer) Stop() bool {
	return mock.t.Stop()
}
func (mock MockTimer) Reset(duration time.Duration) bool {
	return mock.t.Reset(duration)
}

type MockTicker struct {
	t *bjclock.Ticker
}

func (mock MockTicker) C() <-chan time.Time {
	return mock.t.C
}

func (mock MockTicker) Stop() {
	mock.t.Stop()
}
