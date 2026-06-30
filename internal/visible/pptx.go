package visible

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/fh/go-watermark/internal/common"
)

// PPTX 是 zip 包含 ppt/slides/slide*.xml
// 策略:在每张 slide 末尾追加一个文本框 shape(包含水印)
func addPPTXWatermark(input, output string, cfg Config) error {
	r, err := zip.OpenReader(input)
	if err != nil {
		return common.NewError("open PPTX", input, err)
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

		if isSlideXML(f.Name) {
			data = injectPPTXWatermark(data, cfg)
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

func isSlideXML(name string) bool {
	return regexp.MustCompile(`^ppt/slides/slide\d+\.xml$`).MatchString(name)
}

// 在 slide 末尾的 spTree 内注入文本框
func injectPPTXWatermark(data []byte, cfg Config) []byte {
	color := cfg.Color
	if len(color) > 0 && color[0] == '#' {
		color = color[1:]
	}
	if len(color) >= 6 {
		color = color[:6]
	} else {
		color = "FF0000"
	}
	rot := -cfg.Rotation * 60000 // PPTX rotation 单位 60000 = 1°
	shape := fmt.Sprintf(
		`<p:sp><p:nvSpPr><p:cNvPr id="999" name="Watermark"/>`+
			`<p:cNvSpPr/><p:nvPr/></p:nvSpPr>`+
			`<p:spPr><a:xfrm rot="%d">`+
			`<a:off x="1000000" y="3000000"/><a:ext cx="6000000" cy="1200000"/></a:xfrm>`+
			`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom>`+
			`<a:noFill/></p:spPr>`+
			`<p:txBody><a:bodyPr wrap="square" rtlCol="0" anchor="ctr"/>`+
			`<a:lstStyle/><a:p><a:pPr algn="ctr"/>`+
			`<a:r><a:rPr lang="zh-CN" sz="%d" b="0" `+
			`<a:solidFill><a:srgbClr val="%s"/></a:solidFill>`+
			`<a:latin typeface="+mn-lt"/></a:rPr>`+
			`<a:t>%s</a:t></a:r></a:p></p:txBody></p:sp>`,
		rot, cfg.FontSize*100, color, xmlEscape(cfg.Text),
	)

	// 找到 </p:spTree> 之前插入
	end := []byte("</p:spTree>")
	idx := bytes.LastIndex(data, end)
	if idx < 0 {
		return data
	}
	return append(data[:idx], append([]byte(shape), data[idx:]...)...)
}

var _ = io.Copy
