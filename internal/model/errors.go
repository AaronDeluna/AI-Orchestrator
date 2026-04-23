package model

import "errors"

var (
	ErrNotFound      = errors.New("not found")
	ErrUnauthorized  = errors.New("unauthorized")
	ErrForbidden     = errors.New("forbidden")
	ErrValidation    = errors.New("validation")
	ErrConflict      = errors.New("conflict")
	ErrInvalidStatus = errors.New("invalid status transition")
)
