package domain

import (
	"database/sql/driver"
	"fmt"
)

type Prayer string

const (
	PrayerSubuh   Prayer = "subuh"
	PrayerDzuhur  Prayer = "dzuhur"
	PrayerAshar   Prayer = "ashar"
	PrayerMaghrib Prayer = "maghrib"
	PrayerIsya    Prayer = "isya"
)

func (p Prayer) Valid() bool {
	switch p {
	case PrayerSubuh, PrayerDzuhur, PrayerAshar, PrayerMaghrib, PrayerIsya:
		return true
	default:
		return false
	}
}

// Order returns the canonical order of the prayer in a day (subuh first, isya last).
// It returns 0 for an invalid prayer value.
func (p Prayer) Order() int {
	switch p {
	case PrayerSubuh:
		return 1
	case PrayerDzuhur:
		return 2
	case PrayerAshar:
		return 3
	case PrayerMaghrib:
		return 4
	case PrayerIsya:
		return 5
	default:
		return 0
	}
}

func (p *Prayer) Scan(value any) error {
	s, err := scanString(value)
	if err != nil {
		return err
	}
	*p = Prayer(s)
	return nil
}

func (p Prayer) Value() (driver.Value, error) {
	return string(p), nil
}

type Status string

const (
	StatusTepatWaktu  Status = "tepat_waktu"
	StatusTerlambat   Status = "terlambat"
	StatusTidakSholat Status = "tidak_sholat"
)

func (s Status) Valid() bool {
	switch s {
	case StatusTepatWaktu, StatusTerlambat, StatusTidakSholat:
		return true
	default:
		return false
	}
}

func (s *Status) Scan(value any) error {
	str, err := scanString(value)
	if err != nil {
		return err
	}
	*s = Status(str)
	return nil
}

func (s Status) Value() (driver.Value, error) {
	return string(s), nil
}

type Reason string

const (
	ReasonSakit Reason = "sakit"
	ReasonSafar Reason = "safar"
)

func (r Reason) Valid() bool {
	switch r {
	case ReasonSakit, ReasonSafar:
		return true
	default:
		return false
	}
}

func (r *Reason) Scan(value any) error {
	s, err := scanString(value)
	if err != nil {
		return err
	}
	*r = Reason(s)
	return nil
}

func (r Reason) Value() (driver.Value, error) {
	return string(r), nil
}

type QadaStatus string

const (
	QadaStatusBelum QadaStatus = "belum"
	QadaStatusSudah QadaStatus = "sudah"
)

func (q QadaStatus) Valid() bool {
	switch q {
	case QadaStatusBelum, QadaStatusSudah:
		return true
	default:
		return false
	}
}

func (q *QadaStatus) Scan(value any) error {
	s, err := scanString(value)
	if err != nil {
		return err
	}
	*q = QadaStatus(s)
	return nil
}

func (q QadaStatus) Value() (driver.Value, error) {
	return string(q), nil
}

type Gender string

const (
	GenderLakiLaki  Gender = "laki_laki"
	GenderPerempuan Gender = "perempuan"
)

func (g Gender) Valid() bool {
	switch g {
	case GenderLakiLaki, GenderPerempuan:
		return true
	default:
		return false
	}
}

func (g *Gender) Scan(value any) error {
	s, err := scanString(value)
	if err != nil {
		return err
	}
	*g = Gender(s)
	return nil
}

func (g Gender) Value() (driver.Value, error) {
	return string(g), nil
}

type BadgeCode string

const (
	BadgeRajin     BadgeCode = "rajin"
	BadgeKonsisten BadgeCode = "konsisten"
	BadgeIstikamah BadgeCode = "istikamah"
)

func (b BadgeCode) Valid() bool {
	switch b {
	case BadgeRajin, BadgeKonsisten, BadgeIstikamah:
		return true
	default:
		return false
	}
}

func (b *BadgeCode) Scan(value any) error {
	s, err := scanString(value)
	if err != nil {
		return err
	}
	*b = BadgeCode(s)
	return nil
}

func (b BadgeCode) Value() (driver.Value, error) {
	return string(b), nil
}

func scanString(value any) (string, error) {
	switch v := value.(type) {
	case nil:
		return "", nil
	case string:
		return v, nil
	case []byte:
		return string(v), nil
	default:
		return "", fmt.Errorf("cannot scan %T into string enum", value)
	}
}
