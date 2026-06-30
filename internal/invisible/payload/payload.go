package payload

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"

	"github.com/fh/go-watermark/internal/invisible/crypto"
)

const HeaderMagic = uint32(0x574D524B) // "WMRK"

// BuildPayload 把明文加密并包装为带魔数+长度+CRC 的二进制载荷
// 格式: [4B magic][4B length][4B crc32(ciphertext)][N bytes encrypted data]
// 增加 CRC32 用来在解析时校验密文是否正确(对抗位错误)
func BuildPayload(text string, password string) ([]byte, error) {
	ct, err := crypto.Encrypt([]byte(text), password)
	if err != nil {
		return nil, err
	}
	crc := crc32.ChecksumIEEE(ct)
	out := make([]byte, 12+len(ct))
	binary.BigEndian.PutUint32(out[0:4], HeaderMagic)
	binary.BigEndian.PutUint32(out[4:8], uint32(len(ct)))
	binary.BigEndian.PutUint32(out[8:12], crc)
	copy(out[12:], ct)
	return out, nil
}

// ParsePayload 解析二进制载荷并解密返回明文
// 流程:
//  1. 校验 magic(4B),失败则尝试单 bit 纠错
//  2. 优先按 length 字段 + CRC32 直接校验
//  3. CRC 不匹配则尝试 length ± 几个常见偏移
//  4. 兜底:遍历 28~min(2000, len(data)-12) 所有可能长度,靠 AES-GCM auth tag 找出正确值
func ParsePayload(data []byte, password string) (string, error) {
	if len(data) < 12 {
		return "", fmt.Errorf("payload too short")
	}

	// 1) 校验 magic(允许单 bit 错误)
	magic := binary.BigEndian.Uint32(data[0:4])
	if magic != HeaderMagic {
		if !tryFixMagic(data[0:4], HeaderMagic) {
			return "", fmt.Errorf("invalid payload magic")
		}
	}

	length := binary.BigEndian.Uint32(data[4:8])
	wantCRC := binary.BigEndian.Uint32(data[8:12])

	// 2) 直接按 length + CRC 校验
	if int(length)+12 <= len(data) {
		ct := data[12 : 12+int(length)]
		if crc32.ChecksumIEEE(ct) == wantCRC {
			if pt, err := crypto.Decrypt(ct, password); err == nil {
				return string(pt), nil
			}
		}
	}

	// 3) 尝试 length ± 1, 2, 3, 4, 8, 16, 32, 64(常见 bit 对齐误差)
	deltas := []int{-1, 1, -2, 2, -3, 3, -4, 4, -8, 8, -16, 16, -32, 32, -64, 64, -128, 128}
	for _, dl := range deltas {
		newLen := int(length) + dl
		if newLen < 28 || newLen+12 > len(data) {
			continue
		}
		ct := data[12 : 12+newLen]
		if crc32.ChecksumIEEE(ct) == wantCRC {
			if pt, err := crypto.Decrypt(ct, password); err == nil {
				return string(pt), nil
			}
		}
	}

	// 4) 兜底:遍历所有可能长度,靠 AES-GCM auth tag 验证
	// 限制最大 2000 字节(覆盖典型用例),GCM 验证 ~10μs/次,2000 次 ≈ 20ms
	maxLen := len(data) - 12
	if maxLen > 2000 {
		maxLen = 2000
	}
	for newLen := 28; newLen <= maxLen; newLen++ {
		ct := data[12 : 12+newLen]
		if pt, err := crypto.Decrypt(ct, password); err == nil {
			return string(pt), nil
		}
	}

	return "", fmt.Errorf("payload decode failed (corrupted or wrong key)")
}

// tryFixMagic 尝试通过翻转单个 bit 来修复 magic
// data 是 4 字节大端序列;成功修复返回 true
func tryFixMagic(data []byte, expected uint32) bool {
	for byteIdx := 0; byteIdx < 4; byteIdx++ {
		for bitIdx := 0; bitIdx < 8; bitIdx++ {
			// 翻转第 byteIdx 字节的第 bitIdx 位(MSB first)
			flipped := data[byteIdx] ^ (1 << uint(7-bitIdx))
			// 重组为 uint32
			var v uint32
			v = uint32(data[0])<<24 | uint32(data[1])<<16 | uint32(data[2])<<8 | uint32(data[3])
			v &^= 1 << uint(31-byteIdx*8-bitIdx)
			v |= uint32(flipped) << uint(24-byteIdx*8)
			if v == expected {
				data[byteIdx] = flipped
				return true
			}
		}
	}
	return false
}
