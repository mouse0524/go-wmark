package render

import (
	"image"
	"image/color"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// ParseColor 解析 #RRGGBB 或 #RRGGBBAA 颜色字符串
func ParseColor(s string) color.RGBA {
	if len(s) == 0 {
		return color.RGBA{255, 0, 0, 128}
	}
	if s[0] == '#' {
		s = s[1:]
	}
	c := color.RGBA{A: 255}
	switch len(s) {
	case 6:
		c.R = hexByte(s[0:2])
		c.G = hexByte(s[2:4])
		c.B = hexByte(s[4:6])
	case 8:
		c.R = hexByte(s[0:2])
		c.G = hexByte(s[2:4])
		c.B = hexByte(s[4:6])
		c.A = hexByte(s[6:8])
	}
	return c
}

func hexByte(s string) uint8 {
	var b uint8
	for _, c := range s {
		b *= 16
		switch {
		case c >= '0' && c <= '9':
			b += uint8(c - '0')
		case c >= 'a' && c <= 'f':
			b += uint8(c-'a') + 10
		case c >= 'A' && c <= 'F':
			b += uint8(c-'A') + 10
		}
	}
	return b
}

// DrawText 简单文本绘制到 dst(使用 basicfont,仅 ASCII)
// 返回绘制后的区域 bounds
func DrawText(dst *image.RGBA, text string, x, y int, c color.RGBA) image.Rectangle {
	face := basicfont.Face7x13
	point := fixed.P(x, y)
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(c),
		Face: face,
		Dot:  point,
	}
	d.DrawString(text)
	width := 7 * len(text) // 7px per char
	return image.Rect(x, y-13, x+width, y)
}
