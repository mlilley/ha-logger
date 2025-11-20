package clock

import "time"

type RealClock struct{}

func (RealClock) Now() time.Time {
	return time.Now()
}

func (RealClock) Sleep(duration time.Duration) {
	time.Sleep(duration)
}

func (RealClock) After(duration time.Duration) <-chan time.Time {
	return time.After(duration)
}

func (RealClock) NewTimer(duration time.Duration) Timer {
	return realTimer{time.NewTimer(duration)}
}

func (RealClock) NewTicker(duration time.Duration) Ticker {
	return realTicker{time.NewTicker(duration)}
}
