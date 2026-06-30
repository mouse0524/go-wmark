package image_dct

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"os"
)

// Extract 从含水印的图像中盲提取 payload 字节
// 算法:对每轮使用相同块位置序列提取 1 bit,共 R 轮,多数投票纠错
// expectedBitLen 比特长度(0 表示动态扫描 magic 头)
// repeat 投票轮数(0 或负数 → 默认 5,与 Embed 默认一致)
func Extract(src image.Image, key string, expectedBitLen int, repeat int) ([]byte, error) {
	if repeat <= 0 {
		repeat = 5
	}
	bounds := src.Bounds()
	imgW := bounds.Dx()
	imgH := bounds.Dy()
	usableW := (imgW / blockSize) * blockSize
	usableH := (imgH / blockSize) * blockSize
	if usableW == 0 || usableH == 0 {
		return nil, errImageTooSmall
	}

	// 灰度矩阵
	pixels := make([]float64, usableW*usableH)
	for y := 0; y < usableH; y++ {
		for x := 0; x < usableW; x++ {
			r, g, b, _ := src.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			gray := 0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(b>>8)
			pixels[y*usableW+x] = gray
		}
	}

	totalBlocks := (usableW / blockSize) * (usableH / blockSize)

	// 解析 bit 长度:外部指定 or 动态扫描 magic
	bitLen, err := resolveBitLen(pixels, usableW, usableH, totalBlocks, key, expectedBitLen)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(os.Stderr, "[DBG] extract: img=%dx%d usable=%dx%d totalBlocks=%d bitLen=%d\n",
		imgW, imgH, usableW, usableH, totalBlocks, bitLen)

	// 每轮提取 bitLen 个 bit
	roundsBits := make([][]byte, repeat)
	for round := 0; round < repeat; round++ {
		positions := GenerateBlockPositions(usableW, usableH, bitLen, round, key)
		bits := make([]byte, bitLen)
		for i, p := range positions {
			bits[i] = extractBitFromBlock(pixels, usableW, p)
		}
		roundsBits[round] = bits
	}

	// 多数投票 - 严格多数,平局时优先选 0(更保守)
	finalBits := make([]byte, bitLen)
	for i := 0; i < bitLen; i++ {
		sum := 0
		for r := 0; r < repeat; r++ {
			sum += int(roundsBits[r][i])
		}
		threshold := (repeat + 1) / 2
		if sum >= threshold {
			finalBits[i] = 1
		} else {
			finalBits[i] = 0
		}
	}

	return bitsToBytes(finalBits)
}

// resolveBitLen 解析本次提取的 bit 长度
//   - 外部指定 → 直接用
//   - 动态扫描 → 多轮投票 + magic/length/CRC 三重验证,选出最可靠长度
//
// 严格度阶梯:
//  1. Pass1: 1 轮快速筛选 magic=0 + length 一致(仅做诊断打印)
//  2. Pass2: 3 轮投票 + magic 0 错 + length 一致 + CRC 完美匹配 → 立即返回
//  3. Pass3: 5 轮投票 + magic ≤4 错 + length 一致 + CRC 完美匹配 → 返回
//  4. 否则返回 errNoWatermark
//
// CRC 验证是核心防误判: 错误 L 的随机数据几乎不可能同时满足
// magic+length+CRC 三个约束(2^-96 概率),确保选中的 L 是真实水印长度。
func resolveBitLen(pixels []float64, imgW, imgH, totalBlocks int, key string, expected int) (int, error) {
	if expected > 0 {
		if expected > totalBlocks {
			return 0, errImageTooSmall
		}
		return expected, nil
	}

	// 候选 bit 长度:8 bit 步长(payload = 12B 头 + N 字节密文)
	// 覆盖 8B header + 0~1024B 加密数据
	candidates := []int{}
	for L := 384; L <= 4096; L += 8 {
		candidates = append(candidates, L)
	}

	// ========== Pass 1: 1 轮快速筛选 magic/length 一致 ==========
	for _, L := range candidates {
		if L > totalBlocks {
			continue
		}
		bits := extractBitsOneRound(pixels, imgW, imgH, L, key)
		if matched, _ := checkPayloadFields(bits, L, 0); matched {
			fmt.Fprintf(os.Stderr, "[DBG]   L=%d Pass1-quick 1R magic=0 length match\n", L)
		}
	}

	// ========== Pass 2: 3 轮投票 + 严格 magic/length/CRC ==========
	for _, L := range candidates {
		if L > totalBlocks {
			continue
		}
		voted := voteRounds(pixels, imgW, imgH, L, 3, key)
		if ok, _ := checkPayloadFieldsCRC(voted, L); ok {
			fmt.Fprintf(os.Stderr, "[DBG]   L=%d PASS2(3-vote+CRC)\n", L)
			return L, nil
		}
	}

	// ========== Pass 3: 5 轮投票 + 宽松 magic + CRC 验证 ==========
	for _, L := range candidates {
		if L > totalBlocks {
			continue
		}
		voted := voteRounds(pixels, imgW, imgH, L, 5, key)
		if ok, _ := checkPayloadFieldsCRLLenient(voted, L, 4); ok {
			fmt.Fprintf(os.Stderr, "[DBG]   L=%d PASS3(5-vote+CRC lenient magic≤4)\n", L)
			return L, nil
		}
	}

	return 0, errNoWatermark
}

// extractBitsOneRound 用 1 轮(第 0 轮)提取 bits
func extractBitsOneRound(pixels []float64, imgW, imgH, L int, key string) []byte {
	positions := GenerateBlockPositions(imgW, imgH, L, 0, key)
	bits := make([]byte, L)
	for i, p := range positions {
		bits[i] = extractBitFromBlock(pixels, imgW, p)
	}
	return bits
}

// voteRounds 用 R 轮投票提取 bits,平局时偏 0
func voteRounds(pixels []float64, imgW, imgH, L, R int, key string) []byte {
	roundsBits := make([][]byte, R)
	for round := 0; round < R; round++ {
		positions := GenerateBlockPositions(imgW, imgH, L, round, key)
		bits := make([]byte, L)
		for i, p := range positions {
			bits[i] = extractBitFromBlock(pixels, imgW, p)
		}
		roundsBits[round] = bits
	}
	out := make([]byte, L)
	for i := 0; i < L; i++ {
		sum := 0
		for r := 0; r < R; r++ {
			sum += int(roundsBits[r][i])
		}
		threshold := (R + 1) / 2
		if sum >= threshold {
			out[i] = 1
		} else {
			out[i] = 0
		}
	}
	return out
}

// checkPayloadFields 快速筛选:仅检查 magic 和 length
// 返回 matched=true 表示通过快速筛选
func checkPayloadFields(bits []byte, L, maxMagicDiffs int) (bool, []byte) {
	data, err := bitsToBytes(bits)
	if err != nil || len(data) < 12 {
		return false, nil
	}
	bitDiffs := countBitDiffs(data[0:4], magicBytes[:])
	if bitDiffs > maxMagicDiffs {
		return false, nil
	}
	dataLen := binary.BigEndian.Uint32(data[4:8])
	expectedLen := uint32(L/8 - 12)
	if int(dataLen) != int(expectedLen) || dataLen < 28 || dataLen > 1000 {
		return false, nil
	}
	return true, data
}

// checkPayloadFieldsCRC 严格验证:magic 0 错 + length 一致 + CRC 完美匹配
func checkPayloadFieldsCRC(bits []byte, L int) (bool, []byte) {
	matched, data := checkPayloadFields(bits, L, 0)
	if !matched {
		return false, nil
	}
	if !verifyCRC(data, L) {
		return false, nil
	}
	return true, data
}

// checkPayloadFieldsCRLLenient 宽松验证:magic ≤maxDiffs 错 + length 一致 + CRC 完美匹配
func checkPayloadFieldsCRLLenient(bits []byte, L, maxDiffs int) (bool, []byte) {
	matched, data := checkPayloadFields(bits, L, maxDiffs)
	if !matched {
		return false, nil
	}
	if !verifyCRC(data, L) {
		return false, nil
	}
	return true, data
}

// verifyCRC 验证 data 中的 CRC 字段是否与密文 CRC32 匹配
func verifyCRC(data []byte, L int) bool {
	if len(data) < 12 {
		return false
	}
	dataLen := binary.BigEndian.Uint32(data[4:8])
	if int(dataLen)+12 > len(data) {
		return false
	}
	wantCRC := binary.BigEndian.Uint32(data[8:12])
	actualCRC := crc32.ChecksumIEEE(data[12 : 12+int(dataLen)])
	return actualCRC == wantCRC
}

// magicBytes 是 payload.HeaderMagic(0x574D524B = "WMRK")的大端字节表示
var magicBytes = [4]byte{0x57, 0x4D, 0x52, 0x4B}

// countBitDiffs 计算两个等长字节数组的逐位汉明距离
func countBitDiffs(a, b []byte) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	diffs := 0
	for i := 0; i < n; i++ {
		x := a[i] ^ b[i]
		for x != 0 {
			x &= x - 1
			diffs++
		}
	}
	return diffs
}

func extractBitFromBlock(pixels []float64, stride int, p Point) byte {
	block := make([]float64, blockSize*blockSize)
	for y := 0; y < blockSize; y++ {
		row := (p.Y+y)*stride + p.X
		copy(block[y*blockSize:y*blockSize+blockSize], pixels[row:row+blockSize])
	}
	dct := DCT8x8(block)
	// 在多组系数对上投票
	sum := 0
	for _, pair := range embedPairs {
		idxA := pair.A1*blockSize + pair.A2
		idxB := pair.B1*blockSize + pair.B2
		if dct[idxA] > dct[idxB] {
			sum++
		} else {
			sum--
		}
	}
	if sum > 0 {
		return 1
	}
	return 0
}

// 错误
var (
	errImageTooSmall = errors.New("image too small for DCT embedding (need at least 8x8)")
	errNoWatermark   = errors.New("no watermark found (magic not detected in any candidate bit length)")
)
