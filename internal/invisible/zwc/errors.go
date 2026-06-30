package zwc

import "errors"

var (
	errNoWatermark = errors.New("no zero-width watermark found")
	errCorrupted   = errors.New("zero-width watermark corrupted")
)
