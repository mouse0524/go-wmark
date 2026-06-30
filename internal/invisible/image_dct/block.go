package image_dct

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
)

// Point 块坐标(以 8x8 块为单位)
type Point struct {
	X, Y int
}

// GenerateBlockPositions 根据口令派生伪随机块位置序列
// imgW, imgH 必须是 8 的倍数(调用方需保证)
// count 块数量
// roundIndex 第几轮(0-based)
//
// 关键设计:
//
//	生成一个 [0, total) 的全局洗牌,每轮取其中连续的一段 [round*count, (round+1)*count)。
//	这样保证多轮之间的块位置互不重叠,避免同一块被反复嵌入导致水印被覆盖。
func GenerateBlockPositions(imgW, imgH, count, roundIndex int, key string) []Point {
	cols := imgW / blockSize
	rows := imgH / blockSize
	if cols <= 0 || rows <= 0 || count <= 0 {
		return nil
	}

	// 由 (口令 + 轮次) 派生 64-bit 种子
	h := sha256.New()
	h.Write([]byte(key))
	h.Write([]byte("block-positions"))
	seed := binary.BigEndian.Uint64(h.Sum(nil))

	rng := newRand(seed)
	total := cols * rows
	if count > total {
		count = total
	}

	// 全局洗牌,取 round 段 [round*count, (round+1)*count)
	start := roundIndex * count
	if start >= total {
		return nil
	}
	end := start + count
	if end > total {
		end = total
	}

	perm := rng.permutation(total)
	out := make([]Point, 0, end-start)
	for i := start; i < end; i++ {
		idx := perm[i]
		out = append(out, Point{
			X: (idx % cols) * blockSize,
			Y: (idx / cols) * blockSize,
		})
	}
	return out
}

// bytesToBits 把字节序列展开为比特数组(MSB first)
func bytesToBits(data []byte) []byte {
	bits := make([]byte, len(data)*8)
	for i, b := range data {
		for j := 0; j < 8; j++ {
			bits[i*8+j] = (b >> (7 - j)) & 1
		}
	}
	return bits
}

// bitsToBytes 把比特数组组装为字节(MSB first)
func bitsToBytes(bits []byte) ([]byte, error) {
	if len(bits)%8 != 0 {
		return nil, errBitLength
	}
	out := make([]byte, len(bits)/8)
	for i := 0; i < len(out); i++ {
		var b byte
		for j := 0; j < 8; j++ {
			b = (b << 1) | (bits[i*8+j] & 1)
		}
		out[i] = b
	}
	return out, nil
}

// randPool 简单的伪随机数生成器(线性同余,xoshiro256 简化版)
type randPool struct {
	state uint64
}

func newRand(seed uint64) *randPool {
	if seed == 0 {
		seed = 0x9E3779B97F4A7C15
	}
	return &randPool{state: seed}
}

func (r *randPool) next() uint64 {
	x := r.state
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.state = x
	return x
}

func (r *randPool) intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.next()%uint64(n)) % n
}

// permutation 返回 [0, n) 的 Fisher-Yates 洗牌结果
func (r *randPool) permutation(n int) []int {
	if n <= 0 {
		return nil
	}
	out := make([]int, n)
	for i := 0; i < n; i++ {
		j := r.intn(i + 1)
		if i != j {
			out[i] = out[j]
		}
		out[j] = i
	}
	return out
}

// errBitLength 比特长度不是 8 的倍数
var errBitLength = bitLengthError{}

type bitLengthError struct{}

func (bitLengthError) Error() string { return "bit length must be multiple of 8" }

// 静态引用 math 以便 go vet 不报 unused
var _ = math.Pi
