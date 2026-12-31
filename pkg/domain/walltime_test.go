package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestParseWallTimeValid(t *testing.T) {
	tests := []struct {
		input string
		want  WallTime
	}{
		{"00:00", WallTime{Hour: 0, Minute: 0}},
		{"04:19", WallTime{Hour: 4, Minute: 19}},
		{"12:00", WallTime{Hour: 12, Minute: 0}},
		{"23:59", WallTime{Hour: 23, Minute: 59}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseWallTime(tt.input)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.input, got.String())
		})
	}
}

func TestParseWallTimeInvalid(t *testing.T) {
	invalid := []string{
		"",
		"4:19",
		"04:9",
		"24:00",
		"04:60",
		"04:19:00",
		"04.19",
		" 4:19",
		"ab:cd",
		"04:19 ",
	}

	for _, input := range invalid {
		t.Run(input, func(t *testing.T) {
			_, err := ParseWallTime(input)
			require.Error(t, err)
		})
	}
}

func TestWallTimeCompare(t *testing.T) {
	subuh := WallTime{Hour: 4, Minute: 19}
	subuhLater := WallTime{Hour: 4, Minute: 20}
	dzuhur := WallTime{Hour: 12, Minute: 0}

	require.Equal(t, 259, subuh.Minutes())
	require.True(t, subuh.Before(subuhLater))
	require.True(t, dzuhur.After(subuh))
	require.True(t, subuh.Equal(WallTime{Hour: 4, Minute: 19}))
	require.False(t, subuh.After(subuh))
}

func TestWallTimeJSON(t *testing.T) {
	w := WallTime{Hour: 4, Minute: 19}

	data, err := json.Marshal(w)
	require.NoError(t, err)
	require.Equal(t, `"04:19"`, string(data))

	var decoded WallTime
	require.NoError(t, json.Unmarshal(data, &decoded))
	require.Equal(t, w, decoded)

	require.Error(t, json.Unmarshal([]byte(`"24:00"`), &decoded))
	require.Error(t, json.Unmarshal([]byte(`419`), &decoded))
}

func TestWallTimeValueAndScan(t *testing.T) {
	w := WallTime{Hour: 4, Minute: 19}

	value, err := w.Value()
	require.NoError(t, err)
	require.Equal(t, "04:19", value)

	var scanned WallTime
	require.NoError(t, scanned.Scan("04:19"))
	require.Equal(t, w, scanned)

	require.NoError(t, scanned.Scan([]byte("04:19:00")))
	require.Equal(t, w, scanned)

	require.NoError(t, scanned.Scan(time.Date(2000, time.January, 1, 4, 19, 30, 0, time.UTC)))
	require.Equal(t, w, scanned)

	require.NoError(t, scanned.Scan(nil))
	require.Equal(t, WallTime{}, scanned)

	require.Error(t, scanned.Scan("25:00"))
	require.Error(t, scanned.Scan(123))
}
