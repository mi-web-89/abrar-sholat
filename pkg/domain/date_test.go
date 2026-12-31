package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestParseDateValid(t *testing.T) {
	tests := []struct {
		input string
		want  Date
	}{
		{"2018-05-10", Date{Year: 2018, Month: time.May, Day: 10}},
		{"2024-02-29", Date{Year: 2024, Month: time.February, Day: 29}},
		{"2026-12-31", Date{Year: 2026, Month: time.December, Day: 31}},
		{"0001-01-01", Date{Year: 1, Month: time.January, Day: 1}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseDate(tt.input)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestParseDateInvalid(t *testing.T) {
	invalid := []string{
		"",
		"2018-5-10",
		"2018-05-1",
		"2018/05/10",
		"10-05-2018",
		"2018-05-10T00:00:00Z",
		"2023-02-29",
		"2024-02-30",
		"2024-13-01",
		"2024-00-10",
		"2024-01-00",
		"0000-01-01",
		"abcd-ef-gh",
		" 2024-01-01",
	}

	for _, input := range invalid {
		t.Run(input, func(t *testing.T) {
			_, err := ParseDate(input)
			require.Error(t, err)
		})
	}
}

func TestDateStringAndJSON(t *testing.T) {
	d, err := ParseDate("2026-12-31")
	require.NoError(t, err)
	require.Equal(t, "2026-12-31", d.String())

	data, err := json.Marshal(d)
	require.NoError(t, err)
	require.Equal(t, `"2026-12-31"`, string(data))

	var decoded Date
	require.NoError(t, json.Unmarshal(data, &decoded))
	require.Equal(t, d, decoded)

	var nullDecoded Date
	require.NoError(t, json.Unmarshal([]byte("null"), &nullDecoded))
	require.True(t, nullDecoded.IsZero())

	zeroData, err := json.Marshal(Date{})
	require.NoError(t, err)
	require.Equal(t, "null", string(zeroData))

	require.Error(t, json.Unmarshal([]byte(`"2026-02-30"`), &decoded))
	require.Error(t, json.Unmarshal([]byte(`20261231`), &decoded))
}

func TestDateValueAndScan(t *testing.T) {
	d := Date{Year: 2026, Month: time.December, Day: 31}

	value, err := d.Value()
	require.NoError(t, err)
	require.Equal(t, "2026-12-31", value)

	zeroValue, err := (Date{}).Value()
	require.NoError(t, err)
	require.Nil(t, zeroValue)

	var scanned Date
	require.NoError(t, scanned.Scan("2026-12-31"))
	require.Equal(t, d, scanned)

	require.NoError(t, scanned.Scan([]byte("2026-12-31")))
	require.Equal(t, d, scanned)

	// Components must be taken as-is, without converting timezone.
	instant := time.Date(2026, time.December, 31, 23, 0, 0, 0, time.FixedZone("UTC+9", 9*3600))
	require.NoError(t, scanned.Scan(instant))
	require.Equal(t, d, scanned)

	require.NoError(t, scanned.Scan(nil))
	require.True(t, scanned.IsZero())

	require.Error(t, scanned.Scan("2026-02-30"))
	require.Error(t, scanned.Scan(123))
}

func TestDateAddDaysAndCompare(t *testing.T) {
	d := Date{Year: 2024, Month: time.February, Day: 28}

	require.Equal(t, Date{Year: 2024, Month: time.February, Day: 29}, d.AddDays(1))
	require.Equal(t, Date{Year: 2024, Month: time.March, Day: 1}, d.AddDays(2))
	require.Equal(t, Date{Year: 2023, Month: time.December, Day: 31}, (Date{Year: 2024, Month: time.January, Day: 1}).AddDays(-1))

	before := Date{Year: 2026, Month: time.December, Day: 30}
	after := Date{Year: 2026, Month: time.December, Day: 31}
	require.True(t, before.Before(after))
	require.False(t, after.Before(before))
	require.True(t, after.After(before))
	require.True(t, after.Equal(after))
	require.Equal(t, 0, after.Compare(after))
	require.Equal(t, -1, before.Compare(after))
	require.Equal(t, 1, after.Compare(before))
}

func TestDateWithinCorrectionWindow(t *testing.T) {
	today := Date{Year: 2026, Month: time.December, Day: 31}

	require.True(t, today.WithinCorrectionWindow(today))
	require.True(t, today.AddDays(-7).WithinCorrectionWindow(today))
	require.False(t, today.AddDays(-8).WithinCorrectionWindow(today))
	require.False(t, today.AddDays(1).WithinCorrectionWindow(today))
	require.False(t, (Date{}).WithinCorrectionWindow(today))
	require.False(t, today.WithinCorrectionWindow(Date{}))
}

func TestDateWindowAcrossMonthAndYear(t *testing.T) {
	today := Date{Year: 2027, Month: time.January, Day: 3}

	require.True(t, Date{Year: 2026, Month: time.December, Day: 27}.WithinCorrectionWindow(today))
	require.False(t, Date{Year: 2026, Month: time.December, Day: 26}.WithinCorrectionWindow(today))
}
