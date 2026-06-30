package common

import "fmt"

type WatermarkError struct {
	Op      string
	Path    string
	Wrapped error
}

func (e *WatermarkError) Error() string {
	if e.Path != "" {
		return fmt.Sprintf("%s %s: %v", e.Op, e.Path, e.Wrapped)
	}
	return fmt.Sprintf("%s: %v", e.Op, e.Wrapped)
}

func (e *WatermarkError) Unwrap() error {
	return e.Wrapped
}

func NewError(op, path string, err error) *WatermarkError {
	return &WatermarkError{Op: op, Path: path, Wrapped: err}
}
