package common

import "fmt"

type FormatType int

const (
	FormatUnknown FormatType = iota
	FormatPNG
	FormatJPG
	FormatJPEG
	FormatPDF
	FormatDOCX
	FormatPPTX
	FormatXLSX
	FormatTXT
)

func (f FormatType) String() string {
	switch f {
	case FormatPNG:
		return "png"
	case FormatJPG, FormatJPEG:
		return "jpg"
	case FormatPDF:
		return "pdf"
	case FormatDOCX:
		return "docx"
	case FormatPPTX:
		return "pptx"
	case FormatXLSX:
		return "xlsx"
	case FormatTXT:
		return "txt"
	default:
		return "unknown"
	}
}

func (f FormatType) IsImage() bool {
	return f == FormatPNG || f == FormatJPG || f == FormatJPEG
}

func (f FormatType) IsDocument() bool {
	return f == FormatPDF || f == FormatDOCX || f == FormatPPTX || f == FormatXLSX
}

func ParseFormat(s string) (FormatType, error) {
	switch s {
	case "png", "PNG":
		return FormatPNG, nil
	case "jpg", "JPG":
		return FormatJPG, nil
	case "jpeg", "JPEG":
		return FormatJPEG, nil
	case "pdf", "PDF":
		return FormatPDF, nil
	case "docx", "DOCX":
		return FormatDOCX, nil
	case "pptx", "PPTX":
		return FormatPPTX, nil
	case "xlsx", "XLSX":
		return FormatXLSX, nil
	case "txt", "TXT":
		return FormatTXT, nil
	default:
		return FormatUnknown, fmt.Errorf("unsupported format: %s", s)
	}
}
