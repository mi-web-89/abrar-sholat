package domain

import (
	"fmt"
	"time"

	_ "time/tzdata"
)

const (
	TimezoneJakarta  = "Asia/Jakarta"
	TimezoneMakassar = "Asia/Makassar"
	TimezoneJayapura = "Asia/Jayapura"
)

// provinceTimezones maps exact equran.id province names to IANA timezones.
// Unknown provinces are never silently treated as WIB.
var provinceTimezones = map[string]string{
	// WIB (Asia/Jakarta)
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

	// WITA (Asia/Makassar)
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

	// WIT (Asia/Jayapura)
	"Maluku":       TimezoneJayapura,
	"Maluku Utara": TimezoneJayapura,
	"Papua":        TimezoneJayapura,
	"Papua Barat":  TimezoneJayapura,
}

var timezoneLocations = map[string]*time.Location{}

func init() {
	for _, tz := range []string{TimezoneJakarta, TimezoneMakassar, TimezoneJayapura} {
		loc, err := time.LoadLocation(tz)
		if err != nil {
			panic(fmt.Sprintf("load timezone %s: %v", tz, err))
		}
		timezoneLocations[tz] = loc
	}
}

func TimezoneForProvince(province string) (string, bool) {
	tz, ok := provinceTimezones[province]
	return tz, ok
}

func LocationForProvince(province string) (*time.Location, error) {
	tz, ok := TimezoneForProvince(province)
	if !ok {
		return nil, ErrInvalidProvince
	}

	loc, ok := timezoneLocations[tz]
	if !ok {
		return nil, fmt.Errorf("timezone %q is not loaded", tz)
	}

	return loc, nil
}

// EffectiveLocation returns the location timezone for a user.
// Only an unset location (nil) falls back to Asia/Jakarta, as specified by the SRS.
// An unknown non-nil province returns ErrInvalidProvince.
func EffectiveLocation(prayerProvince *string) (*time.Location, error) {
	if prayerProvince == nil {
		return timezoneLocations[TimezoneJakarta], nil
	}
	return LocationForProvince(*prayerProvince)
}
