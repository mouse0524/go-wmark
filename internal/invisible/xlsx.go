package invisible

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"regexp"

	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/invisible/payload"
	"github.com/fh/go-watermark/internal/invisible/zwc"
)

var (
	xlsxInlineStr = regexp.MustCompile(`<t[^>]*>([^<]*)</t>`)
)

func addXLSXZWC(input, output string, cfg Config) error {
	zwPayload, err := payload.BuildPayload(cfg.Text, cfg.Key)
	if err != nil {
		return common.NewError("build payload", input, err)
	}
	zwText := zwc.Encode(zwPayload)
	b64 := base64.StdEncoding.EncodeToString(zwPayload)

	mods := map[string]modifyFunc{
		"xl/sharedStrings.xml": injectXLSXSharedStrings(zwText),
		"xl/workbook.xml":      injectXLSXWorkbookMeta(b64),
	}

	r, err := ZipOpen(input)
	if err != nil {
		return common.NewError("open XLSX", input, err)
	}
	defer r.Close()
	for _, f := range r.File {
		if isXLSXSheet(f.Name) {
			mods[f.Name] = injectXLSXSheetText(zwText)
		}
	}
	return modifyZip(input, output, mods)
}

func extractXLSXZWC(input string, cfg Config) (string, error) {
	var allText string
	err := readZipEntries(input, []string{}, func(name string, data []byte) error {
		if isXLSXSheet(name) || name == "xl/sharedStrings.xml" {
			matches := xlsxInlineStr.FindAllSubmatch(data, -1)
			for _, m := range matches {
				allText += string(m[1])
			}
		}
		if name == "xl/workbook.xml" {
			allText += extractAllZWC(data)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return decodeFromText(allText, cfg)
}

func isXLSXSheet(name string) bool {
	return regexp.MustCompile(`^xl/worksheets/sheet\d+\.xml$`).MatchString(name)
}

func injectXLSXSharedStrings(zwText string) modifyFunc {
	return func(data []byte) []byte {
		newSI := []byte(`<si><t xml:space="preserve">` + encodeZWLiteral(zwText) + `</t></si>`)
		endTag := []byte("</sst>")
		idx := bytes.LastIndex(data, endTag)
		if idx < 0 {
			return data
		}
		return append(data[:idx], append(newSI, data[idx:]...)...)
	}
}

func injectXLSXSheetText(zwText string) modifyFunc {
	return func(data []byte) []byte {
		newCell := []byte(`<c r="Z1" t="inlineStr"><is><t xml:space="preserve">` + encodeZWLiteral(zwText) + `</t></is></c>`)
		endTag := []byte("</sheetData>")
		idx := bytes.LastIndex(data, endTag)
		if idx < 0 {
			return data
		}
		return append(data[:idx], append(newCell, data[idx:]...)...)
	}
}

func injectXLSXWorkbookMeta(b64 string) modifyFunc {
	return func(data []byte) []byte {
		tag := []byte(`<wmk:watermark xmlns:wmk="urn:wmk">` + b64 + `</wmk:watermark>`)
		endTag := []byte("</workbook>")
		idx := bytes.Index(data, endTag)
		if idx < 0 {
			return data
		}
		return append(data[:idx], append(tag, data[idx:]...)...)
	}
}

var _ = fmt.Sprintf
