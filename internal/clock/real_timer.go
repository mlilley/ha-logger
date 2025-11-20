package clock

import "time"

type realTimer struct {
	t *time.Timer
}

func (rt realTimer) C() <-chan time.Time {
	return rt.t.C
}

func (rt realTimer) Stop() bool {
	return rt.t.Stop()
}

func (rt realTimer) Reset(duration time.Duration) bool {
	return rt.t.Reset(duration)
}
