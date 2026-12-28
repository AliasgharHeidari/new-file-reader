package errors

import "errors"

var (
	ErrInvalidColumnCount = errors.New("invalid number of column")
)
