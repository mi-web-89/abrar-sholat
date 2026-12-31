package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrayerValid(t *testing.T) {
	valid := []Prayer{PrayerSubuh, PrayerDzuhur, PrayerAshar, PrayerMaghrib, PrayerIsya}
	for _, p := range valid {
		require.True(t, p.Valid(), "expected %q to be valid", p)
	}

	for _, p := range []Prayer{"", "Subuh", "subuh ", "tahajud"} {
		require.False(t, p.Valid(), "expected %q to be invalid", p)
	}
}

func TestPrayerOrder(t *testing.T) {
	require.Equal(t, 1, PrayerSubuh.Order())
	require.Equal(t, 2, PrayerDzuhur.Order())
	require.Equal(t, 3, PrayerAshar.Order())
	require.Equal(t, 4, PrayerMaghrib.Order())
	require.Equal(t, 5, PrayerIsya.Order())
	require.Equal(t, 0, Prayer("invalid").Order())
}

func TestStatusValid(t *testing.T) {
	for _, s := range []Status{StatusTepatWaktu, StatusTerlambat, StatusTidakSholat} {
		require.True(t, s.Valid())
	}
	for _, s := range []Status{"", "tepat waktu", "TEPAT_WAKTU", "lainnya"} {
		require.False(t, s.Valid())
	}
}

func TestReasonValid(t *testing.T) {
	require.True(t, ReasonSakit.Valid())
	require.True(t, ReasonSafar.Valid())
	require.False(t, Reason("").Valid())
	require.False(t, Reason("sakit ").Valid())
	require.False(t, Reason("lainnya").Valid())
}

func TestQadaStatusValid(t *testing.T) {
	require.True(t, QadaStatusBelum.Valid())
	require.True(t, QadaStatusSudah.Valid())
	require.False(t, QadaStatus("").Valid())
	require.False(t, QadaStatus("Sudah").Valid())
	require.False(t, QadaStatus("tidak").Valid())
}

func TestGenderValid(t *testing.T) {
	require.True(t, GenderLakiLaki.Valid())
	require.True(t, GenderPerempuan.Valid())
	for _, g := range []Gender{"", "laki-laki", "Laki_Laki", "lainnya"} {
		require.False(t, g.Valid())
	}
}

func TestBadgeCodeValid(t *testing.T) {
	for _, b := range []BadgeCode{BadgeRajin, BadgeKonsisten, BadgeIstikamah} {
		require.True(t, b.Valid())
	}
	for _, b := range []BadgeCode{"", "Rajin", "hebat"} {
		require.False(t, b.Valid())
	}
}

func TestEnumScanAndValue(t *testing.T) {
	prayer := Prayer("")
	require.NoError(t, prayer.Scan([]byte("subuh")))
	require.Equal(t, PrayerSubuh, prayer)
	value, err := prayer.Value()
	require.NoError(t, err)
	require.Equal(t, "subuh", value)

	status := Status("")
	require.NoError(t, status.Scan("tepat_waktu"))
	require.Equal(t, StatusTepatWaktu, status)

	reason := Reason("")
	require.NoError(t, reason.Scan("sakit"))
	require.Equal(t, ReasonSakit, reason)

	qada := QadaStatus("")
	require.NoError(t, qada.Scan("belum"))
	require.Equal(t, QadaStatusBelum, qada)

	gender := Gender("")
	require.NoError(t, gender.Scan([]byte("perempuan")))
	require.Equal(t, GenderPerempuan, gender)

	badge := BadgeCode("")
	require.NoError(t, badge.Scan("rajin"))
	require.Equal(t, BadgeRajin, badge)

	require.Error(t, prayer.Scan(123))
}
