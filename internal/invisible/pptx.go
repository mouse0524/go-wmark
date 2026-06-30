package invisible

import (
	"bytes"
	"encoding/base64"
	"regexp"

	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/invisible/payload"
	"github.com/fh/go-watermark/internal/invisible/zwc"
)

var (
	pptxTextPattern = regexp.MustCompile(`<a:t[^>]*>([^<]*)</a:t>`)
	pptxMetaPattern = regexp.MustCompile(`<Watermark[^>]*>([^<]+)</Watermark>`)
)

type metaResult struct{ text string }

func (m *metaResult) Error() string { return "META:" + m.text }

func addPPTXZWC(input, output string, cfg Config) error {
	zwPayload, err := payload.BuildPayload(cfg.Text, cfg.Key)
	if err != nil {
		return common.NewError("build payload", input, err)
	}
	zwText := zwc.Encode(zwPayload)
	b64 := base64.StdEncoding.EncodeToString(zwPayload)

	mods := map[string]modifyFunc{
		"docProps/app.xml": func(data []byte) []byte {
			tag := []byte(`<Watermark>` + b64 + `</Watermark>`)
			endTag := []byte("</Properties>")
			idx := bytes.Index(data, endTag)
			if idx < 0 {
				return data
			}
			return append(data[:idx], append(tag, data[idx:]...)...)
		},
	}

	r, err := ZipOpen(input)
	if err != nil {
		return common.NewError("open PPTX", input, err)
	}
	defer r.Close()
	for _, f := range r.File {
		if isPPTXSlide(f.Name) {
			mods[f.Name] = injectTextNodes(pptxTextPattern, zwText)
		}
	}
	return modifyZip(input, output, mods)
}

func extractPPTXZWC(input string, cfg Config) (string, error) {
	// 优先从 docProps/app.xml 提取
	err := readZipEntries(input, []string{"docProps/app.xml"}, func(name string, data []byte) error {
		m := pptxMetaPattern.FindSubmatch(data)
		if m == nil {
			return nil
		}
		decoded, err := base64.StdEncoding.DecodeString(string(m[1]))
		if err != nil {
			return nil
		}
		text, err := payload.ParsePayload(decoded, cfg.Key)
		if err != nil {
			return nil
		}
		return &metaResult{text: text}
	})
	if err != nil {
		if mr, ok := err.(*metaResult); ok {
			return mr.text, nil
		}
	}

	var allText string
	err = readZipEntries(input, []string{}, func(name string, data []byte) error {
		if isPPTXSlide(name) {
			matches := pptxTextPattern.FindAllSubmatch(data, -1)
			for _, m := range matches {
				allText += string(m[1])
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return decodeFromText(allText, cfg)
}

func isPPTXSlide(name string) bool {
	return regexp.MustCompile(`^ppt/slides/slide\d+\.xml$`).MatchString(name)
}
