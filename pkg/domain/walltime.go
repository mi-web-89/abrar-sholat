package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

const WallTimeLayout = "15:04"

// WallTime is a time-of-day without date or timezone (HH:mm).
// It is compared as a wall clock in the location's timezone, never converted to UTC.
type WallTime struct {
	Hour   int
	Minute int
}

func ParseWallTime(value string) (WallTime, error) {
	if len(value) != len(WallTimeLayout) || value[2] != ':' {
		return WallTime{}, fmt.Errorf("invalid wall time %q: expected format HH:mm", value)
	}

	if !isDigits(value[0:2]) || !isDigits(value[3:5]) {
		return WallTime{}, fmt.Errorf("invalid wall time %q: expected format HH:mm", value)
	}

	hour := int(value[0]-'0')*10 + int(value[1]-'0')
	minute := int(value[3]-'0')*10 + int(value[4]-'0')

	if hour > 23 || minute > 59 {
		return WallTime{}, fmt.Errorf("invalid wall time %q: out of range", value)
	}

	return WallTime{Hour: hour, Minute: minute}, nil
}

func isDigits(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return len(value) > 0
}

func (w WallTime) String() string {
	return fmt.Sprintf("%02d:%02d", w.Hour, w.Minute)
}

func (w WallTime) Minutes() int {
	return w.Hour*60 + w.Minute
}

func (w WallTime) Before(other WallTime) bool { return w.Minutes() < other.Minutes() }
func (w WallTime) After(other WallTime) bool  { return w.Minutes() > other.Minutes() }
func (w WallTime) Equal(other WallTime) bool  { return w.Hour == other.Hour && w.Minute == other.Minute }

func (w WallTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(w.String())
}

func (w *WallTime) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("wall time must be a string in HH:mm format: %w", err)
	}

	parsed, err := ParseWallTime(value)
	if err != nil {
		return err
	}

	*w = parsed
	return nil
}

func (w WallTime) Value() (driver.Value, error) {
	return w.String(), nil
}

func (w *WallTime) Scan(src any) error {
	if src == nil {
		*w = WallTime{}
		return nil
	}

	switch v := src.(type) {
	case time.Time:
		if v.Hour() > 23 || v.Minute() > 59 {
			return fmt.Errorf("invalid wall time scanned from database: %s", v)
		}
		*w = WallTime{Hour: v.Hour(), Minute: v.Minute()}
		return nil
	case string:
		parsed, err := parseDatabaseWallTime(v)
		if err != nil {
			return fmt.Errorf("scan wall time: %w", err)
		}
		*w = parsed
		return nil
	case []byte:
		parsed, err := parseDatabaseWallTime(string(v))
		if err != nil {
			return fmt.Errorf("scan wall time: %w", err)
		}
		*w = parsed
		return nil
	default:
		return fmt.Errorf("cannot scan %T into WallTime", src)
	}
}

// parseDatabaseWallTime accepts the formats a PostgreSQL time column may return.
func parseDatabaseWallTime(value string) (WallTime, error) {
	if parsed, err := ParseWallTime(value); err == nil {
		return parsed, nil
	}

	t, err := time.Parse("15:04:05.999999999", value)
	if err != nil {
		return WallTime{}, fmt.Errorf("invalid wall time %q", value)
	}

	return WallTime{Hour: t.Hour(), Minute: t.Minute()}, nil
}
