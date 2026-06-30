package format

import (
	"path/filepath"
	"strings"

	"github.com/fh/go-watermark/internal/common"
)

func Detect(path string) (common.FormatType, error) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	return common.ParseFormat(ext)
}

func DetectOrUnknown(path string) common.FormatType {
	f, _ := Detect(path)
	return f
}
