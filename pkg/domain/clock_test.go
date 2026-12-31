package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFixedClock(t *testing.T) {
	instant := time.Date(2026, time.December, 31, 10, 0, 0, 0, time.UTC)
	clock := FixedClock{Time: instant}

	require.True(t, instant.Equal(clock.Now()))
}

func TestSystemClock(t *testing.T) {
	before := time.Now()
	now := SystemClock{}.Now()
	after := time.Now()

	require.False(t, now.Before(before))
	require.False(t, now.After(after))
}

func TestTodayDependsOnLocationTimezone(t *testing.T) {
	jakarta, err := time.LoadLocation(TimezoneJakarta)
	require.NoError(t, err)
	makassar, err := time.LoadLocation(TimezoneMakassar)
	require.NoError(t, err)
	jayapura, err := time.LoadLocation(TimezoneJayapura)
	require.NoError(t, err)

	// 15:00 UTC = 22:00 WIB (Dec 31), 23:00 WITA (Dec 31), 00:00 WIT (Jan 1).
	clock := FixedClock{Time: time.Date(2026, time.December, 31, 15, 0, 0, 0, time.UTC)}
	require.Equal(t, Date{Year: 2026, Month: time.December, Day: 31}, Today(clock, jakarta))
	require.Equal(t, Date{Year: 2026, Month: time.December, Day: 31}, Today(clock, makassar))
	require.Equal(t, Date{Year: 2027, Month: time.January, Day: 1}, Today(clock, jayapura))

	// 17:00 UTC = 00:00 WIB next day, 01:00 WITA next day, 02:00 WIT next day.
	clock = FixedClock{Time: time.Date(2026, time.December, 31, 17, 0, 0, 0, time.UTC)}
	require.Equal(t, Date{Year: 2027, Month: time.January, Day: 1}, Today(clock, jakarta))
	require.Equal(t, Date{Year: 2027, Month: time.January, Day: 1}, Today(clock, makassar))
	require.Equal(t, Date{Year: 2027, Month: time.January, Day: 1}, Today(clock, jayapura))

	// 16:59 UTC = 23:59 WIB (Dec 31), 00:59 WITA (Jan 1), 01:59 WIT (Jan 1).
	clock = FixedClock{Time: time.Date(2026, time.December, 31, 16, 59, 59, 0, time.UTC)}
	require.Equal(t, Date{Year: 2026, Month: time.December, Day: 31}, Today(clock, jakarta))
	require.Equal(t, Date{Year: 2027, Month: time.January, Day: 1}, Today(clock, makassar))
	require.Equal(t, Date{Year: 2027, Month: time.January, Day: 1}, Today(clock, jayapura))
}
