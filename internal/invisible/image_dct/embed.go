package image_dct

import (
	"image"
	"image/color"
)

// CoefficientPair 系数对定义
type CoefficientPair struct {
	A1, A2, B1, B2 int
}

// 多组中高频系数对,块内投票(3组取2,大幅提高单块可靠性)
// 选用 (3,4)/(3,5)/(4,5) 范围的中高频系数对:
//   - (1,2)/(1,3)/(2,3) 是低中频,在自然图像中能量大,易被原信号淹没
//   - 中高频系数在自然图中能量小,嵌入的微扰更突出,JPEG Q=85 也易存活
var embedPairs = []CoefficientPair{
	{3, 4, 4, 3},
	{3, 5, 5, 3},
	{4, 5, 5, 4},
}

// Embed 在 src 图像中嵌入 payload 字节流(使用 DCT 频域算法)
// 算法:对图像分 8x8 块,在中频系数对上做差分嵌入,bit=1 时 D[a]+=alpha D[b]-=alpha
// repeat 表示重复嵌入轮数(每轮使用不同块序列),提高抗攻击能力
// 图像宽高被裁剪到 8 的倍数;要求输出为灰度或可直接转灰度
func Embed(src image.Image, payload []byte, key string, strength float32, repeat int) (image.Image, error) {
	if strength <= 0 {
		strength = 20.0
	}
	if repeat <= 0 {
		repeat = 3
	}
	alpha := float64(strength)
	bits := bytesToBits(payload)

	bounds := src.Bounds()
	imgW := bounds.Dx()
	imgH := bounds.Dy()
	// 裁剪到 8 的倍数
	usableW := (imgW / blockSize) * blockSize
	usableH := (imgH / blockSize) * blockSize
	if usableW == 0 || usableH == 0 {
		return nil, errImageTooSmall
	}

	// 复制像素到灰度矩阵
	pixels := make([]float64, usableW*usableH)
	for y := 0; y < usableH; y++ {
		for x := 0; x < usableW; x++ {
			r, g, b, _ := src.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			// 灰度加权
			gray := 0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(b>>8)
			pixels[y*usableW+x] = gray
		}
	}

	// 每轮需要 N 个块(N = 比特数),共 R 轮
	blocksPerRound := len(bits)
	totalBlocksNeeded := blocksPerRound * repeat
	totalAvailable := (usableW / blockSize) * (usableH / blockSize)
	if totalBlocksNeeded > totalAvailable {
		return nil, errImageTooSmall
	}

	// 嵌入 - 把每轮的块位置拼接,逐轮处理
	for round := 0; round < repeat; round++ {
		positions := GenerateBlockPositions(usableW, usableH, blocksPerRound, round, key)
		bitIdx := 0
		for _, p := range positions {
			if bitIdx >= len(bits) {
				break
			}
			embedBitInBlock(pixels, usableW, p, bits[bitIdx], alpha)
			bitIdx++
		}
	}

	// 重建图像
	out := image.NewRGBA(image.Rect(0, 0, usableW, usableH))
	for y := 0; y < usableH; y++ {
		for x := 0; x < usableW; x++ {
			v := uint8(clampPixel(pixels[y*usableW+x]))
			out.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
	}

	// 如果原图比裁剪后大,需要把原图剩余像素也复制过去(简化:仅返回灰度图)
	// 这里假设输入为标准格式(8 倍数),否则需补充原图剩余像素
	return out, nil
}

// embedBitInBlock 在指定 (px,py) 位置的 8x8 块中嵌入 1 bit
// 使用 3 组中频系数对,通过块内投票提高单块可靠性
func embedBitInBlock(pixels []float64, stride int, p Point, bit byte, alpha float64) {
	// 取出 8x8 块
	block := make([]float64, blockSize*blockSize)
	for y := 0; y < blockSize; y++ {
		row := (p.Y+y)*stride + p.X
		copy(block[y*blockSize:y*blockSize+blockSize], pixels[row:row+blockSize])
	}

	// DCT
	dct := DCT8x8(block)

	// 在多组系数对上同时嵌入
	for _, pair := range embedPairs {
		idxA := pair.A1*blockSize + pair.A2
		idxB := pair.B1*blockSize + pair.B2
		if bit == 1 {
			dct[idxA] += alpha
			dct[idxB] -= alpha
		} else {
			dct[idxA] -= alpha
			dct[idxB] += alpha
		}
	}

	// IDCT
	out := IDCT8x8(dct)

	// 写回 - 使用更高精度的舍入(加 0.5 后取整,模拟最近舍入)
	for y := 0; y < blockSize; y++ {
		row := (p.Y+y)*stride + p.X
		for x := 0; x < blockSize; x++ {
			v := out[y*blockSize+x]
			// 最近舍入,减少系统性偏差
			if v > 0 {
				pixels[row+x] = v + 0.5
			} else {
				pixels[row+x] = v - 0.5
			}
		}
	}
}
