package invisible

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/invisible/payload"
	"github.com/fh/go-watermark/internal/invisible/zwc"
)

var (
	wtPattern = regexp.MustCompile(`<w:t[^>]*>([^<]*)</w:t>`)
	descTag   = regexp.MustCompile(`(<dc:description>)([^<]*)(</dc:description>)`)
)

func addDOCXZWC(input, output string, cfg Config) error {
	zwPayload, err := payload.BuildPayload(cfg.Text, cfg.Key)
	if err != nil {
		return common.NewError("build payload", input, err)
	}
	zwText := zwc.Encode(zwPayload)
	b64 := b64Encode(zwPayload)

	mods := map[string]modifyFunc{
		"word/document.xml": injectTextNodes(wtPattern, zwText),
		"docProps/core.xml": injectDOCXDescription(b64),
		"docProps/app.xml":  injectDOCXAppDesc(b64),
	}
	return modifyZip(input, output, mods)
}

func extractDOCXZWC(input string, cfg Config) (string, error) {
	var allText string
	err := readZipEntries(input, []string{}, func(name string, data []byte) error {
		if name == "word/document.xml" {
			matches := wtPattern.FindAllSubmatch(data, -1)
			for _, m := range matches {
				allText += string(m[1])
			}
		}
		if name == "docProps/core.xml" || name == "docProps/app.xml" {
			if m := descTag.FindSubmatch(data); m != nil {
				allText += string(m[2])
			}
			allText += extractAllZWC(data)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return decodeFromText(allText, cfg)
}

func injectTextNodes(re *regexp.Regexp, zwText string) modifyFunc {
	return func(data []byte) []byte {
		return re.ReplaceAllFunc(data, func(match []byte) []byte {
			// 找开标签的 '>' 位置(第一个 '>')
			closeIdx := bytes.Index(match, []byte(">"))
			if closeIdx < 0 {
				return match
			}
			zwLiteral := encodeZWLiteral(zwText)
			out := make([]byte, 0, len(match)+len(zwLiteral)*4)
			out = append(out, match[:closeIdx+1]...)
			out = append(out, []byte(zwLiteral)...)
			closeTag := []byte("</w:t>")
			closeStart := bytes.Index(match[closeIdx+1:], closeTag)
			if closeStart < 0 {
				// fallback: 找任何闭标签
				return match
			}
			// 保留原文本(match[closeIdx+1:closeIdx+1+closeStart])
			out = append(out, match[closeIdx+1:closeIdx+1+closeStart]...)
			out = append(out, closeTag...)
			return out
		})
	}
}

func injectDOCXDescription(b64 string) modifyFunc {
	return func(data []byte) []byte {
		encoded := encodeZWLiteral(b64)
		if descTag.Match(data) {
			return descTag.ReplaceAll(data, []byte("$1"+encoded+"$3"))
		}
		insert := []byte(`<dc:description>` + encoded + `</dc:description>`)
		endTag := []byte("</cp:coreProperties>")
		idx := bytes.Index(data, endTag)
		if idx < 0 {
			return data
		}
		return append(data[:idx], append(insert, data[idx:]...)...)
	}
}

func injectDOCXAppDesc(b64 string) modifyFunc {
	return func(data []byte) []byte {
		tag := []byte(`<Watermark>` + encodeZWLiteral(b64) + `</Watermark>`)
		endTag := []byte("</Properties>")
		idx := bytes.Index(data, endTag)
		if idx < 0 {
			return data
		}
		return append(data[:idx], append(tag, data[idx:]...)...)
	}
}

// 通用工具
type modifyFunc func(data []byte) []byte

func modifyZip(input, output string, mods map[string]modifyFunc) error {
	r, err := zip.OpenReader(input)
	if err != nil {
		return common.NewError("open zip", input, err)
	}
	defer r.Close()

	out, err := os.Create(output)
	if err != nil {
		return common.NewError("create output", output, err)
	}
	defer out.Close()

	w := zip.NewWriter(out)
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			return err
		}
		data, _ := io.ReadAll(rc)
		rc.Close()

		if mod, ok := mods[f.Name]; ok {
			data = mod(data)
		}
		hdr := &zip.FileHeader{Name: f.Name, Method: f.Method}
		hdr.SetMode(f.Mode())
		hdr.Modified = f.Modified
		wr, err := w.CreateHeader(hdr)
		if err != nil {
			return err
		}
		if _, err := wr.Write(data); err != nil {
			return err
		}
	}
	return w.Close()
}

func readZipEntries(input string, names []string, fn func(name string, data []byte) error) error {
	r, err := zip.OpenReader(input)
	if err != nil {
		return common.NewError("open zip", input, err)
	}
	defer r.Close()
	wanted := make(map[string]bool, len(names))
	for _, n := range names {
		wanted[n] = true
	}
	for _, f := range r.File {
		if len(wanted) > 0 && !wanted[f.Name] {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		data, _ := io.ReadAll(rc)
		rc.Close()
		if err := fn(f.Name, data); err != nil {
			return err
		}
	}
	return nil
}

func extractAllZWC(data []byte) string {
	var runes []rune
	for _, r := range string(data) {
		if r == '\uFEFF' || r == '\u200B' || r == '\u200C' {
			runes = append(runes, r)
		}
	}
	return string(runes)
}

func encodeZWLiteral(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func b64Encode(data []byte) string {
	return base64Std(data)
}

func base64Std(data []byte) string {
	// 使用标准库
	return base64StdImpl(data)
}

// 间接引用避免 import 冲突
func base64StdImpl(data []byte) string {
	const tbl = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	out := make([]byte, 0, ((len(data)+2)/3)*4)
	for i := 0; i < len(data); i += 3 {
		var b0, b1, b2 byte
		b0 = data[i]
		if i+1 < len(data) {
			b1 = data[i+1]
		}
		if i+2 < len(data) {
			b2 = data[i+2]
		}
		out = append(out, tbl[b0>>2])
		out = append(out, tbl[((b0&0x3)<<4)|(b1>>4)])
		if i+1 < len(data) {
			out = append(out, tbl[((b1&0xf)<<2)|(b2>>6)])
		} else {
			out = append(out, '=')
		}
		if i+2 < len(data) {
			out = append(out, tbl[b2&0x3f])
		} else {
			out = append(out, '=')
		}
	}
	return string(out)
}

var _ = fmt.Sprintf
