// Package image_dct 提供基于 DCT(离散余弦变换)的图片盲水印算法。
//
// 算法核心:8x8 块的二维 DCT-II + IDCT-II,使用 JPEG 标准的预计算 cos 表。
// 嵌入策略:在中频系数对 (2,3)/(3,2) 上做差分嵌入,bit=1 时 D[a]+=alpha, D[b]-=alpha;
// bit=0 时反向。通过重复嵌入 R 轮 + 多数投票实现抗攻击鲁棒性。
package image_dct

import "math"

const blockSize = 8

// cosTable 是 8x8 DCT-II 的预计算 cos 系数表
// cosTable[k][n] = cos(pi/8 * (n + 0.5) * k)
var cosTable [blockSize][blockSize]float64

func init() {
	for k := 0; k < blockSize; k++ {
		for n := 0; n < blockSize; n++ {
			cosTable[k][n] = math.Cos(math.Pi / float64(blockSize) * (float64(n) + 0.5) * float64(k))
		}
	}
}

// DCT8x8 对 64 个 float64(8x8 矩阵,行优先)做二维 DCT-II
// 输出 64 个 DCT 系数,DC 分量在 [0]
func DCT8x8(block []float64) []float64 {
	if len(block) != 64 {
		return block
	}
	tmp := make([]float64, 64)
	out := make([]float64, 64)

	// 行变换
	for r := 0; r < blockSize; r++ {
		dct1D(block[r*blockSize : r*blockSize+blockSize], tmp[r*blockSize : r*blockSize+blockSize])
	}
	// 列变换
	for c := 0; c < blockSize; c++ {
		col := make([]float64, blockSize)
		for r := 0; r < blockSize; r++ {
			col[r] = tmp[r*blockSize+c]
		}
		trans := make([]float64, blockSize)
		dct1D(col, trans)
		for r := 0; r < blockSize; r++ {
			out[r*blockSize+c] = trans[r]
		}
	}
	return out
}

// IDCT8x8 对 64 个 DCT 系数做逆变换
func IDCT8x8(block []float64) []float64 {
	if len(block) != 64 {
		return block
	}
	tmp := make([]float64, 64)
	out := make([]float64, 64)

	// 行逆变换
	for r := 0; r < blockSize; r++ {
		idct1D(block[r*blockSize : r*blockSize+blockSize], tmp[r*blockSize : r*blockSize+blockSize])
	}
	// 列逆变换
	for c := 0; c < blockSize; c++ {
		col := make([]float64, blockSize)
		for r := 0; r < blockSize; r++ {
			col[r] = tmp[r*blockSize+c]
		}
		trans := make([]float64, blockSize)
		idct1D(col, trans)
		for r := 0; r < blockSize; r++ {
			out[r*blockSize+c] = trans[r]
		}
	}
	return out
}

// dct1D 一维 DCT-II
// in: 长度 8,out: 长度 8
func dct1D(in, out []float64) {
	if len(in) != blockSize || len(out) != blockSize {
		return
	}
	for k := 0; k < blockSize; k++ {
		var sum float64
		for n := 0; n < blockSize; n++ {
			sum += in[n] * cosTable[k][n]
		}
		// 正交归一化系数
		if k == 0 {
			sum *= math.Sqrt(1.0 / float64(blockSize))
		} else {
			sum *= math.Sqrt(2.0 / float64(blockSize))
		}
		out[k] = sum
	}
}

// idct1D 一维 IDCT-II(DCT-III)
func idct1D(in, out []float64) {
	if len(in) != blockSize || len(out) != blockSize {
		return
	}
	for n := 0; n < blockSize; n++ {
		var sum float64
		for k := 0; k < blockSize; k++ {
			coef := math.Sqrt(1.0 / float64(blockSize))
			if k != 0 {
				coef = math.Sqrt(2.0 / float64(blockSize))
			}
			sum += coef * in[k] * cosTable[k][n]
		}
		out[n] = sum
	}
}

// clampPixel 把 float64 像素值约束到 [0, 255]
func clampPixel(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}
