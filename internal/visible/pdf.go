package visible

import (
	"strconv"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"

	"github.com/fh/go-watermark/internal/common"
)

func addPDFWatermark(input, output string, cfg Config) error {
	wm, err := api.TextWatermark(cfg.Text, textDesc(cfg), true, false, types.POINTS)
	if err != nil {
		return common.NewError("create text watermark", input, err)
	}
	if err := api.AddWatermarksFile(input, output, nil, wm, nil); err != nil {
		return common.NewError("add PDF watermark", input, err)
	}
	return nil
}

func textDesc(cfg Config) string {
	desc := "font:Helvetica"
	if cfg.FontSize > 0 {
		desc += ", points:" + strconv.Itoa(cfg.FontSize/2 + 12)
	}
	if cfg.Color != "" {
		c := cfg.Color
		if len(c) > 0 && c[0] == '#' {
			c = c[1:]
		}
		if len(c) >= 6 {
			desc += ", color:#" + c[:6]
		}
	}
	if cfg.Opacity < 1.0 {
		desc += ", op:" + strconv.FormatFloat(float64(cfg.Opacity), 'f', 2, 32)
	}
	if cfg.Rotation != 0 {
		desc += ", rot:" + strconv.Itoa(cfg.Rotation)
	}
	return desc
}
