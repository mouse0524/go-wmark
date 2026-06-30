package batch

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/format"
)

var supportedExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".pdf":  true,
	".docx": true,
	".pptx": true,
	".xlsx": true,
	".txt":  true,
}

func ScanDir(dir string, recursive bool) ([]string, error) {
	var files []string
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		full := filepath.Join(dir, e.Name())
		if e.IsDir() {
			if recursive {
				sub, err := ScanDir(full, recursive)
				if err != nil {
					return nil, err
				}
				files = append(files, sub...)
			}
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if supportedExts[ext] {
			ft := format.DetectOrUnknown(full)
			if ft != common.FormatUnknown {
				files = append(files, full)
			}
		}
	}
	return files, nil
}

func mapPath(in, inDir, outDir string) string {
	rel, err := filepath.Rel(inDir, in)
	if err != nil {
		rel = filepath.Base(in)
	}
	return filepath.Join(outDir, rel)
}
