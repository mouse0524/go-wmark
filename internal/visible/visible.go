package visible

import (
	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/visible/layout"
)

type Config struct {
	Text     string
	Image    string
	Color    string
	Opacity  float32
	FontSize int
	Font     string
	Grid     int
	Tile     bool
	Rotation int
	Margin   int
}

func (c Config) GridLayout() layout.GridLayout {
	if c.Tile {
		return layout.GridTile
	}
	switch c.Grid {
	case 1:
		return layout.Grid1
	case 2:
		return layout.Grid2
	case 4:
		return layout.Grid4
	case 9:
		return layout.Grid9
	case 16:
		return layout.Grid16
	case 25:
		return layout.Grid25
	default:
		return layout.Grid9
	}
}

func AddWatermark(input, output string, ft common.FormatType, cfg Config) error {
	switch ft {
	case common.FormatPNG, common.FormatJPG, common.FormatJPEG:
		return addImageWatermark(input, output, cfg)
	case common.FormatPDF:
		return addPDFWatermark(input, output, cfg)
	case common.FormatDOCX:
		return addDOCXWatermark(input, output, cfg)
	case common.FormatPPTX:
		return addPPTXWatermark(input, output, cfg)
	case common.FormatXLSX:
		return addXLSXWatermark(input, output, cfg)
	default:
		return common.NewError("add watermark", input, common.NewError("unsupported format", ft.String(), nil))
	}
}
