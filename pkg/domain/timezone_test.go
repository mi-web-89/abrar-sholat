package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProvinceTimezoneMapping(t *testing.T) {
	expected := map[string]string{
		// WIB
		"Aceh":                      TimezoneJakarta,
		"Sumatera Utara":            TimezoneJakarta,
		"Sumatera Barat":            TimezoneJakarta,
		"Riau":                      TimezoneJakarta,
		"Kepulauan Riau":            TimezoneJakarta,
		"Jambi":                     TimezoneJakarta,
		"Bengkulu":                  TimezoneJakarta,
		"Sumatera Selatan":          TimezoneJakarta,
		"Kepulauan Bangka Belitung": TimezoneJakarta,
		"Lampung":                   TimezoneJakarta,
		"DKI Jakarta":               TimezoneJakarta,
		"Jawa Barat":                TimezoneJakarta,
		"Banten":                    TimezoneJakarta,
		"Jawa Tengah":               TimezoneJakarta,
		"D.I. Yogyakarta":           TimezoneJakarta,
		"Jawa Timur":                TimezoneJakarta,
		"Kalimantan Barat":          TimezoneJakarta,
		"Kalimantan Tengah":         TimezoneJakarta,
		// WITA
		"Bali":                TimezoneMakassar,
		"Nusa Tenggara Barat": TimezoneMakassar,
		"Nusa Tenggara Timur": TimezoneMakassar,
		"Kalimantan Selatan":  TimezoneMakassar,
		"Kalimantan Timur":    TimezoneMakassar,
		"Kalimantan Utara":    TimezoneMakassar,
		"Sulawesi Utara":      TimezoneMakassar,
		"Gorontalo":           TimezoneMakassar,
		"Sulawesi Tengah":     TimezoneMakassar,
		"Sulawesi Barat":      TimezoneMakassar,
		"Sulawesi Selatan":    TimezoneMakassar,
		"Sulawesi Tenggara":   TimezoneMakassar,
		// WIT
		"Maluku":       TimezoneJayapura,
		"Maluku Utara": TimezoneJayapura,
		"Papua":        TimezoneJayapura,
		"Papua Barat":  TimezoneJayapura,
	}

	require.Len(t, provinceTimezones, 34)
	require.Equal(t, expected, provinceTimezones)

	for province, want := range expected {
		got, ok := TimezoneForProvince(province)
		require.True(t, ok, "province %q should be mapped", province)
		require.Equal(t, want, got, "province %q", province)

		loc, err := LocationForProvince(province)
		require.NoError(t, err, "province %q", province)
		require.Equal(t, want, loc.String(), "province %q", province)
	}
}

func TestTimezoneForUnknownProvince(t *testing.T) {
	for _, province := range []string{"", "jawa barat", "Jawa Barat ", "Daerah Istimewa Yogyakarta", "Papua Barat Daya", "Unknown"} {
		_, ok := TimezoneForProvince(province)
		require.False(t, ok, "province %q must not be recognized", province)

		_, err := LocationForProvince(province)
		require.ErrorIs(t, err, ErrInvalidProvince)
	}
}

func TestEffectiveLocation(t *testing.T) {
	loc, err := EffectiveLocation(nil)
	require.NoError(t, err)
	require.Equal(t, TimezoneJakarta, loc.String())

	province := "Bali"
	loc, err = EffectiveLocation(&province)
	require.NoError(t, err)
	require.Equal(t, TimezoneMakassar, loc.String())

	unknown := "Unknown"
	_, err = EffectiveLocation(&unknown)
	require.ErrorIs(t, err, ErrInvalidProvince)

	empty := ""
	_, err = EffectiveLocation(&empty)
	require.ErrorIs(t, err, ErrInvalidProvince)
}
