package apperr

import "errors"

type Code string

const (
	CodeFileAlreadyExists Code = "FILE_ALREADY_EXISTS"
	CodeTempFileMissing   Code = "TEMP_FILE_MISSING"
	CodeConcurrentLimit   Code = "CONCURRENT_LIMIT_REACHED"
)

type Error struct {
	Code    Code
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

func New(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

func CodeOf(err error) (Code, bool) {
	var appErr *Error
	if !errors.As(err, &appErr) {
		return "", false
	}
	return appErr.Code, true
}
