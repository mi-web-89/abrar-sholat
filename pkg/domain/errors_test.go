package domain

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAppErrorSentinelsMatchSRS(t *testing.T) {
	tests := []struct {
		err     *AppError
		status  int
		message string
	}{
		{ErrInvalidRequestBody, http.StatusBadRequest, "invalid request body"},
		{ErrChildNotFound, http.StatusNotFound, "child not found"},
		{ErrPrayerRecordNotFound, http.StatusNotFound, "prayer record not found"},
		{ErrPrayerRecordExists, http.StatusConflict, "prayer record already exists"},
		{ErrDateOutsideWindow, http.StatusUnprocessableEntity, "date is outside the allowed correction window"},
		{ErrPrayerTimeNotStarted, http.StatusUnprocessableEntity, "prayer time has not started"},
		{ErrReasonRequired, http.StatusUnprocessableEntity, "reason is required when status is tidak_sholat"},
		{ErrInvalidQadaDate, http.StatusUnprocessableEntity, "invalid qada date"},
		{ErrPrayerLocationNotSet, http.StatusUnprocessableEntity, "prayer location is not set"},
		{ErrInvalidProvince, http.StatusUnprocessableEntity, "invalid province"},
		{ErrInvalidCity, http.StatusUnprocessableEntity, "invalid city"},
		{ErrPrayerScheduleUnavailable, http.StatusServiceUnavailable, "prayer schedule unavailable"},
		{ErrTooManyRequests, http.StatusTooManyRequests, "too many requests, please try again later"},
	}

	for _, tt := range tests {
		t.Run(tt.message, func(t *testing.T) {
			require.Equal(t, tt.status, tt.err.Status)
			require.Equal(t, tt.message, tt.err.Message)
			require.Equal(t, tt.message, tt.err.Error())
		})
	}
}

func TestAppErrorWithCause(t *testing.T) {
	cause := errors.New("constraint violated")
	wrapped := ErrPrayerRecordExists.WithCause(cause)

	require.Equal(t, ErrPrayerRecordExists.Status, wrapped.Status)
	require.Equal(t, ErrPrayerRecordExists.Message, wrapped.Message)
	require.ErrorIs(t, wrapped, cause)
	require.Contains(t, wrapped.Error(), "prayer record already exists")
	require.Contains(t, wrapped.Error(), "constraint violated")

	// The sentinel must not be mutated by WithCause.
	require.Nil(t, ErrPrayerRecordExists.Err)
	require.Equal(t, "prayer record already exists", ErrPrayerRecordExists.Error())

	var appErr *AppError
	require.True(t, errors.As(wrapped, &appErr))
	require.Equal(t, http.StatusConflict, appErr.Status)
}
