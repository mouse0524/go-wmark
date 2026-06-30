package invisible

import (
	"bytes"
	"fmt"
	"regexp"

	"github.com/pdfcpu/pdfcpu/pkg/api"

	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/invisible/payload"
	"github.com/fh/go-watermark/internal/invisible/zwc"
)

var (
	pdfTextPattern = regexp.MustCompile(`\(([^)]*)\)\s*Tj`)
)

func addPDFZWC(input, output string, cfg Config) error {
	zwPayload, err := payload.BuildPayload(cfg.Text, cfg.Key)
	if err != nil {
		return common.NewError("build payload", input, err)
	}
	zwText := zwc.Encode(zwPayload)

	ctx, err := api.ReadContextFile(input)
	if err != nil {
		return common.NewError("read PDF", input, err)
	}

	// 对每一页,把 ZWC 文本作为额外的 text operator 追加到 content stream
	// 用 0.1pt 白色文字放在页面外,既保留可读性又不影响视觉
	for pageNum := 1; pageNum <= ctx.PageCount; pageNum++ {
		pageDict, _, _, err := ctx.PageDict(pageNum, true)
		if err != nil {
			continue
		}
		contents, err := ctx.PageContent(pageDict, pageNum)
		if err != nil {
			continue
		}
		// 追加 BT ... ET 块,在主内容流中嵌入 ZWC
		var buf bytes.Buffer
		buf.Write(contents)
		escaped := escapePDFText(zwText)
		fmt.Fprintf(&buf, "\nBT /F1 0.1 Tf 0.5 0.5 Td (%s) Tj ET", escaped)

		if err := ctx.AppendContent(pageDict, buf.Bytes()); err != nil {
			return common.NewError("append PDF content", input, err)
		}
	}

	return api.WriteContextFile(ctx, output)
}

func extractPDFZWC(input string, cfg Config) (string, error) {
	ctx, err := api.ReadContextFile(input)
	if err != nil {
		return "", common.NewError("read PDF context", input, err)
	}

	var allText string
	for pageNum := 1; pageNum <= ctx.PageCount; pageNum++ {
		pageDict, _, _, err := ctx.PageDict(pageNum, true)
		if err != nil {
			continue
		}
		contents, err := ctx.PageContent(pageDict, pageNum)
		if err != nil {
			continue
		}
		matches := pdfTextPattern.FindAllSubmatch(contents, -1)
		for _, m := range matches {
			allText += string(m[1])
		}
	}

	return decodeFromText(allText, cfg)
}

// escapePDFText 转义 PDF 文本字符串中的特殊字符
// 保留非 ASCII 字节(零宽字符)以便提取时还原
func escapePDFText(s string) string {
	var b bytes.Buffer
	for _, r := range s {
		switch r {
		case '(':
			b.WriteString(`\(`)
		case ')':
			b.WriteString(`\)`)
		case '\\':
			b.WriteString(`\\`)
		default:
			if r < 32 && r != '\n' && r != '\r' && r != '\t' {
				continue
			}
			b.WriteRune(r)
		}
	}
	return b.String()
}
