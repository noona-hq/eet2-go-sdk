package caeet

import (
	"errors"
	"fmt"
)

var (
	ErrRejected        = errors.New("caeet: certificate request rejected")
	ErrUnexpectedState = errors.New("caeet: unexpected request state")
)

type RejectedError struct {
	RequestID string
	Reason    string
}

func (e *RejectedError) Error() string {
	return fmt.Sprintf("%s: %s", ErrRejected, e.Reason)
}

func (e *RejectedError) Is(target error) bool {
	return target == ErrRejected
}

type APIError struct {
	StatusCode     int
	Code           int
	Message        string
	AdditionalInfo string
}

func (e *APIError) Error() string {
	if e.AdditionalInfo != "" {
		return fmt.Sprintf("caeet: HTTP %d: error %d: %s (%s)", e.StatusCode, e.Code, e.Message, e.AdditionalInfo)
	}
	return fmt.Sprintf("caeet: HTTP %d: error %d: %s", e.StatusCode, e.Code, e.Message)
}
