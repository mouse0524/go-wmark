package zwc

// 零宽字符编码
// 比特 0 → U+200B (零宽空格 ZWSP)
// 比特 1 → U+200C (零宽非连字符 ZWNJ)
// 起始/结束哨兵 → U+FEFF (零宽不换行空格 BOM)
// 长度前缀(16 bit) → 哨兵后 16 个字符,表示后续内容比特数

const (
	ZeroBit    = '\u200B' // 0
	OneBit     = '\u200C' // 1
	Sentinel   = '\uFEFF' // 帧定界符
)

var (
	ZWCSentinels = []rune{Sentinel}
	ZWCBits      = map[rune]byte{
		'\u200B': 0,
		'\u200C': 1,
	}
)

// Encode 把字节序列编码为零宽字符序列(含长度前缀和起止哨兵)
func Encode(data []byte) string {
	// 计算总比特数 = data 长度 * 8
	totalBits := uint32(len(data) * 8)

	// 起始哨兵
	out := make([]rune, 0, 2+16+int(totalBits))
	out = append(out, Sentinel)

	// 16 bit 长度前缀
	for i := 15; i >= 0; i-- {
		if (totalBits>>uint(i))&1 == 1 {
			out = append(out, OneBit)
		} else {
			out = append(out, ZeroBit)
		}
	}

	// 内容位
	for _, b := range data {
		for i := 7; i >= 0; i-- {
			if (b>>uint(i))&1 == 1 {
				out = append(out, OneBit)
			} else {
				out = append(out, ZeroBit)
			}
		}
	}

	// 结束哨兵
	out = append(out, Sentinel)
	return string(out)
}

// Decode 从零宽字符序列解码字节(含长度前缀)
func Decode(s string) ([]byte, error) {
	runes := []rune(s)
	if len(runes) < 18 {
		return nil, errNoWatermark
	}
	// 跳过起始哨兵
	if runes[0] != Sentinel {
		return nil, errNoWatermark
	}
	// 读取 16 bit 长度
	var totalBits uint32
	for i := 1; i <= 16; i++ {
		b, ok := ZWCBits[runes[i]]
		if !ok {
			return nil, errNoWatermark
		}
		totalBits = (totalBits << 1) | uint32(b)
	}
	if totalBits%8 != 0 {
		return nil, errCorrupted
	}
	totalBytes := int(totalBits / 8)
	if 17+int(totalBits) > len(runes) {
		return nil, errCorrupted
	}
	out := make([]byte, 0, totalBytes)
	for i := 0; i < totalBytes; i++ {
		var b byte
		for j := 0; j < 8; j++ {
			bit, ok := ZWCBits[runes[17+i*8+j]]
			if !ok {
				return nil, errCorrupted
			}
			b = (b << 1) | bit
		}
		out = append(out, b)
	}
	return out, nil
}

// ExtractBits 提取字符串中所有的零宽字符位(用于从任意文本中扫描)
// 返回 bit 数组(0/1) 和位置索引
func ExtractBits(s string) []byte {
	var bits []byte
	for _, r := range s {
		if b, ok := ZWCBits[r]; ok {
			bits = append(bits, b)
		}
	}
	return bits
}
