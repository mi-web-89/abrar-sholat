package domain

import (
	"fmt"
	"net/http"
)

// AppError carries the HTTP status and client-facing message defined by the SRS error matrix.
// Err holds an internal cause for logging only and must never be sent to clients.
type AppError struct {
	Status  int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// WithCause returns a copy with an internal cause attached. It never mutates the receiver,
// so package-level sentinel errors stay safe for concurrent use.
func (e *AppError) WithCause(err error) *AppError {
	if e == nil {
		return nil
	}
	return &AppError{Status: e.Status, Message: e.Message, Err: err}
}

var (
	ErrInvalidRequestBody = &AppError{Status: http.StatusBadRequest, Message: "invalid request body"}

	ErrChildNotFound        = &AppError{Status: http.StatusNotFound, Message: "child not found"}
	ErrPrayerRecordNotFound = &AppError{Status: http.StatusNotFound, Message: "prayer record not found"}

	ErrPrayerRecordExists = &AppError{Status: http.StatusConflict, Message: "prayer record already exists"}

	ErrDateOutsideWindow    = &AppError{Status: http.StatusUnprocessableEntity, Message: "date is outside the allowed correction window"}
	ErrPrayerTimeNotStarted = &AppError{Status: http.StatusUnprocessableEntity, Message: "prayer time has not started"}
	ErrReasonRequired       = &AppError{Status: http.StatusUnprocessableEntity, Message: "reason is required when status is tidak_sholat"}
	ErrInvalidQadaDate      = &AppError{Status: http.StatusUnprocessableEntity, Message: "invalid qada date"}
	ErrPrayerLocationNotSet = &AppError{Status: http.StatusUnprocessableEntity, Message: "prayer location is not set"}
	ErrInvalidProvince      = &AppError{Status: http.StatusUnprocessableEntity, Message: "invalid province"}
	ErrInvalidCity          = &AppError{Status: http.StatusUnprocessableEntity, Message: "invalid city"}

	ErrPrayerScheduleUnavailable = &AppError{Status: http.StatusServiceUnavailable, Message: "prayer schedule unavailable"}

	ErrTooManyRequests = &AppError{Status: http.StatusTooManyRequests, Message: "too many requests, please try again later"}
)
