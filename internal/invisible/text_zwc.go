package invisible

import (
	"os"
	"strings"

	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/invisible/payload"
	"github.com/fh/go-watermark/internal/invisible/zwc"
)

func addTextZWC(input, output string, cfg Config) error {
	data, err := os.ReadFile(input)
	if err != nil {
		return common.NewError("read txt", input, err)
	}
	zw, err := payload.BuildPayload(cfg.Text, cfg.Key)
	if err != nil {
		return common.NewError("build payload", input, err)
	}
	zwStr := zwc.Encode(zw)
	original := string(data)

	// 简单策略:在文本中间插入零宽字符(不影响渲染)
	runes := []rune(original)
	mid := len(runes) / 2
	out := strings.Builder{}
	out.WriteString(string(runes[:mid]))
	out.WriteString(zwStr)
	out.WriteString(string(runes[mid:]))
	return os.WriteFile(output, []byte(out.String()), 0644)
}

func extractTextZWC(input string, cfg Config) (string, error) {
	data, err := os.ReadFile(input)
	if err != nil {
		return "", common.NewError("read txt", input, err)
	}
	return decodeFromText(string(data), cfg)
}
