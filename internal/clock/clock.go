package clock

import "time"

// Wrappers for time pkg, decoupling time implementation.

type Clock interface {
	Now() time.Time
	Sleep(duration time.Duration)
	After(duration time.Duration) <-chan time.Time
	NewTimer(duration time.Duration) Timer
	NewTicker(duration time.Duration) Ticker
}

type Timer interface {
	C() <-chan time.Time
	Stop() bool
	Reset(duration time.Duration) bool
}

type Ticker interface {
	C() <-chan time.Time
	Stop()
}
