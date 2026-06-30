package invisible

// 通用文本扫描:从任意字符串中找到零宽水印
import (
	"fmt"

	"github.com/fh/go-watermark/internal/invisible/payload"
	"github.com/fh/go-watermark/internal/invisible/zwc"
)

// decodeFromText 尝试从包含零宽水印的文本中提取原文
// 流程:扫描哨兵 -> 提取两哨兵间的零宽位 -> 解码 -> 尝试解析为 payload
func decodeFromText(text string, cfg Config) (string, error) {
	runes := []rune(text)
	sentinels := []int{}
	for i, r := range runes {
		if r == '\uFEFF' {
			sentinels = append(sentinels, i)
		}
	}
	if len(sentinels) < 2 {
		return "", fmt.Errorf("no watermark found")
	}

	if cfg.Key != "" {
		// 有密钥:必须在所有哨兵对中找到一个能成功解密的 payload 才返回
		for i := 0; i+1 < len(sentinels); i++ {
			text, err := tryDecodePair(runes, sentinels, i)
			if err != nil {
				continue
			}
			if plain, err := payload.ParsePayload(text, cfg.Key); err == nil {
				return plain, nil
			}
		}
		return "", fmt.Errorf("no valid watermark found (key mismatch or corrupted)")
	}

	// 无密钥(调试/降级模式):返回第一个有效解码
	for i := 0; i+1 < len(sentinels); i++ {
		data, err := tryDecodePair(runes, sentinels, i)
		if err != nil {
			continue
		}
		return string(data), nil
	}
	return "", fmt.Errorf("no valid watermark found")
}

// tryDecodePair 取第 i 对哨兵之间的零宽位,尝试解码为字节
func tryDecodePair(runes []rune, sentinels []int, i int) ([]byte, error) {
	seg := string(runes[sentinels[i]+1 : sentinels[i+1]])
	if len(seg) < 16 {
		return nil, fmt.Errorf("segment too short")
	}
	encoded := "\uFEFF" + seg + "\uFEFF"
	return zwc.Decode(encoded)
}
