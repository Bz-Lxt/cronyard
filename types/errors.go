package types

import "errors"

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid")
	ErrCanceled = errors.New("canceled")
	ErrConflict = errors.New("conflict")
	ErrPaused   = errors.New("paused")
	ErrNotDue   = errors.New("not due")
	ErrExhaust  = errors.New("exhausted")
)

// IsCanceled reports whether an error is the cancellation sentinel.
func IsCanceled(err error) bool { return errors.Is(err, ErrCanceled) }

// IsNotFound reports whether an error is the not-found sentinel.
func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

// IsInvalid reports whether an error is the invalid sentinel.
func IsInvalid(err error) bool { return errors.Is(err, ErrInvalid) }
