package invisible

import "github.com/fh/go-watermark/internal/common"

type Config struct {
	Text      string
	Key       string
	Algorithm string // auto / dct / zwc
	Strength  float32
	Repeat    int
}

func AddWatermark(input, output string, ft common.FormatType, cfg Config) error {
	if cfg.Algorithm == "auto" || cfg.Algorithm == "" {
		if ft.IsImage() {
			cfg.Algorithm = "dct"
		} else {
			cfg.Algorithm = "zwc"
		}
	}
	switch cfg.Algorithm {
	case "dct":
		if !ft.IsImage() {
			return common.NewError("add", input, common.NewError("DCT 算法仅支持图片(png/jpg/jpeg)", "", nil))
		}
		return addImageWatermark(input, output, cfg)
	case "zwc":
		switch ft {
		case common.FormatTXT:
			return addTextZWC(input, output, cfg)
		case common.FormatDOCX:
			return addDOCXZWC(input, output, cfg)
		case common.FormatPPTX:
			return addPPTXZWC(input, output, cfg)
		case common.FormatXLSX:
			return addXLSXZWC(input, output, cfg)
		case common.FormatPDF:
			return addPDFZWC(input, output, cfg)
		default:
			return common.NewError("add watermark", input, common.NewError("unsupported", ft.String(), nil))
		}
	default:
		return common.NewError("add watermark", input, common.NewError("unsupported algorithm", cfg.Algorithm, nil))
	}
}

func ExtractWatermark(input string, ft common.FormatType, cfg Config) (string, error) {
	if cfg.Algorithm == "auto" || cfg.Algorithm == "" {
		if ft.IsImage() {
			cfg.Algorithm = "dct"
		} else {
			cfg.Algorithm = "zwc"
		}
	}
	switch cfg.Algorithm {
	case "dct":
		if !ft.IsImage() {
			return "", common.NewError("extract", input, common.NewError("DCT 算法仅支持图片(png/jpg/jpeg)", "", nil))
		}
		return extractImageWatermark(input, cfg)
	case "zwc":
		switch ft {
		case common.FormatTXT:
			return extractTextZWC(input, cfg)
		case common.FormatDOCX:
			return extractDOCXZWC(input, cfg)
		case common.FormatPPTX:
			return extractPPTXZWC(input, cfg)
		case common.FormatXLSX:
			return extractXLSXZWC(input, cfg)
		case common.FormatPDF:
			return extractPDFZWC(input, cfg)
		default:
			return "", common.NewError("extract", input, common.NewError("unsupported", ft.String(), nil))
		}
	default:
		return "", common.NewError("extract", input, common.NewError("unsupported algorithm", cfg.Algorithm, nil))
	}
}
