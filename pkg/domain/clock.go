package domain

import "time"

// Clock provides the current instant. Services depend on this instead of calling time.Now directly.
type Clock interface {
	Now() time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time {
	return time.Now()
}

// FixedClock is a deterministic Clock for tests.
type FixedClock struct {
	Time time.Time
}

func (c FixedClock) Now() time.Time {
	return c.Time
}

// Today returns the calendar date of the clock's instant in the given location.
func Today(clock Clock, loc *time.Location) Date {
	now := clock.Now().In(loc)
	return Date{Year: now.Year(), Month: now.Month(), Day: now.Day()}
}
