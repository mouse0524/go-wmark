package visible

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fh/go-watermark/internal/common"
)

// DOCX 是 zip 包含 word/document.xml,word/header*.xml 等
// 策略:在主文档体每个段落末尾追加一个浅灰色水印 run,运行时用 [Content_Types] 注入 v:shape 旋转文本
// 简化策略:在每段后追加一个透明 run(文本+颜色与背景相同)
func addDOCXWatermark(input, output string, cfg Config) error {
	r, err := zip.OpenReader(input)
	if err != nil {
		return common.NewError("open DOCX", input, err)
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
			return common.NewError("read entry", f.Name, err)
		}
		data, _ := io.ReadAll(rc)
		rc.Close()

		if f.Name == "word/document.xml" {
			data = injectDOCXWatermark(data, cfg)
		}
		hdr := &zip.FileHeader{
			Name:   f.Name,
			Method: f.Method,
		}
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

// 在 document.xml 末尾(最后一段)追加水印 run
func injectDOCXWatermark(data []byte, cfg Config) []byte {
	// XML 转义
	text := xmlEscape(cfg.Text)
	color := cfg.Color
	if len(color) > 0 && color[0] == '#' {
		color = color[1:]
	}
	if len(color) >= 6 {
		color = color[:6]
	} else {
		color = "FF0000"
	}
	watermarkRun := fmt.Sprintf(
		`<w:p><w:pPr><w:jc w:val="center"/></w:pPr>`+
			`<w:r><w:rPr><w:color w:val="%s"/><w:sz w:val="%d"/><w:szCs w:val="%d"/>`+
			`<w:shd w:val="clear" w:color="auto" w:fill="FFFFFF"/></w:rPr>`+
			`<w:t xml:space="preserve">%s</w:t></w:r></w:p>`,
		color, cfg.FontSize*2, cfg.FontSize*2, text,
	)

	// 找到 </w:body> 之前插入
	bodyEnd := []byte("</w:body>")
	idx := bytes.LastIndex(data, bodyEnd)
	if idx < 0 {
		return data
	}
	return append(data[:idx], append([]byte(watermarkRun), data[idx:]...)...)
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

var _ = io.Copy
