package errors

import "fmt"

// RuntainerError represents a custom error with code and message
type RuntainerError struct {
	Code    string
	Message string
}

// Error implements the error interface
func (e *RuntainerError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// New creates a new RuntainerError
func New(code, message string) *RuntainerError {
	return &RuntainerError{
		Code:    code,
		Message: message,
	}
}

// Wrap wraps an existing error with additional context
func Wrap(err error, code, message string) *RuntainerError {
	return &RuntainerError{
		Code:    code,
		Message: fmt.Sprintf("%s: %v", message, err),
	}
}

// IsCode checks if an error has a specific code
func IsCode(err error, code string) bool {
	if rErr, ok := err.(*RuntainerError); ok {
		return rErr.Code == code
	}
	return false
}
