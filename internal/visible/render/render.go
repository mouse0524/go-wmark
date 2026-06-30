package render

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	"os"
	"runtime"

	"github.com/disintegration/imaging"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/fh/go-watermark/internal/visible/layout"
)

var errFontParse = errors.New("font parse failed (not TTF/OTF/TTC)")

// FontLoader 字体加载器接口
type FontLoader interface {
	Face(size float64) (font.Face, error)
}

type otfLoader struct {
	font *opentype.Font
}

func NewFontLoader(fontData []byte) (FontLoader, error) {
	// TTF/OTF(opentype.Parse)
	if f, err := opentype.Parse(fontData); err == nil {
		return &otfLoader{font: f}, nil
	}
	return nil, errFontParse
}

func (l *otfLoader) Face(size float64) (font.Face, error) {
	return opentype.NewFace(l.font, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

// 系统字体候选路径(按优先级,首个存在即使用)
var systemFontCandidates = func() []string {
	switch runtime.GOOS {
	case "windows":
		return []string{
			`C:\Windows\Fonts\msyh.ttc`,   // 微软雅黑
			`C:\Windows\Fonts\msyhbd.ttc`, // 微软雅黑 Bold
			`C:\Windows\Fonts\simhei.ttf`, // 黑体
			`C:\Windows\Fonts\simsun.ttc`, // 宋体
			`C:\Windows\Fonts\Deng.ttf`,   // DengXian
		}
	case "darwin":
		return []string{
			`/System/Library/Fonts/PingFang.ttc`,
			`/System/Library/Fonts/STHeiti Medium.ttc`,
			`/Library/Fonts/Songti.ttc`,
		}
	default: // linux / unix
		return []string{
			`/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc`,
			`/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc`,
			`/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc`,
			`/usr/share/fonts/wqy-zenhei/wqy-zenhei.ttc`,
			`/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc`,
		}
	}
}()

// LoadSystemFont 尝试加载系统已安装的 CJK 字体,失败返回 nil
func LoadSystemFont() FontLoader {
	for _, p := range systemFontCandidates {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if l, err := NewFontLoader(data); err == nil {
			return l
		}
	}
	return nil
}

// ContainsCJK 判断文本是否包含 CJK 字符
func ContainsCJK(s string) bool {
	for _, r := range s {
		if r >= 0x3400 && r <= 0x9FFF { // CJK Unified Ideographs + Ext A
			return true
		}
		if r >= 0xF900 && r <= 0xFAFF { // CJK Compatibility Ideographs
			return true
		}
		if r >= 0xFF00 && r <= 0xFFEF { // Halfwidth/Fullwidth
			return true
		}
	}
	return false
}

// RenderText 渲染文本水印为 RGBA 图像(支持中文)
func RenderText(text string, c color.RGBA, fontSize float64, loader FontLoader) (*image.RGBA, error) {
	if loader == nil {
		return renderASCII(text, c, fontSize)
	}
	face, err := loader.Face(fontSize)
	if err != nil {
		return nil, err
	}

	// 计算文本尺寸
	d := &font.Drawer{
		Face: face,
	}
	advance := d.MeasureString(text)
	textW := advance.Ceil()
	metrics := face.Metrics()
	textH := (metrics.Ascent + metrics.Descent).Ceil()

	bounds := image.Rect(0, 0, textW+4, textH+4)
	img := image.NewRGBA(bounds)
	draw.Draw(img, bounds, image.Transparent, image.Point{}, draw.Src)

	d.Dst = img
	d.Src = image.NewUniform(c)
	d.Dot = fixed.P(2, 2+metrics.Ascent.Ceil())
	d.DrawString(text)

	return img, nil
}

func renderASCII(text string, c color.RGBA, fontSize float64) (*image.RGBA, error) {
	bounds := image.Rect(0, 0, len(text)*8+8, 20)
	img := image.NewRGBA(bounds)
	_ = DrawText(img, text, 2, 14, c)
	return img, nil
}

// RenderImage 渲染图片水印: 缩放 + 旋转 + 透明度
func RenderImage(src image.Image, scale float64, rotation int, opacity float64) *image.NRGBA {
	w := src.Bounds().Dx()
	h := src.Bounds().Dy()
	if scale != 1.0 && scale > 0 {
		w = int(float64(w) * scale)
		h = int(float64(h) * scale)
	}
	scaled := imaging.Resize(src, w, h, imaging.Lanczos)
	rotated := imaging.Rotate(scaled, float64(rotation), color.Transparent)
	if opacity < 1.0 && opacity > 0 {
		rotated = applyOpacity(rotated, opacity)
	}
	return rotated
}

func applyOpacity(src *image.NRGBA, opacity float64) *image.NRGBA {
	dst := imaging.Clone(src)
	for i := 0; i < len(dst.Pix); i += 4 {
		dst.Pix[i+3] = uint8(float64(dst.Pix[i+3]) * opacity)
	}
	return dst
}

// ComposeToGrid 在画布上按宫格位置叠加水印(支持图像或文本)
func ComposeToGrid(canvas image.Image, wmImg image.Image, grid layout.GridLayout, margin int) *image.NRGBA {
	bounds := canvas.Bounds()
	dst := imaging.Clone(canvas)

	wmW := wmImg.Bounds().Dx()
	wmH := wmImg.Bounds().Dy()
	if wmW <= 0 || wmH <= 0 {
		return dst
	}

	pts := layout.Positions(bounds.Dx(), bounds.Dy(), wmW, wmH, margin, grid)
	for _, p := range pts {
		offset := image.Pt(p.X-wmW/2, p.Y-wmH/2)
		dst = imaging.Overlay(dst, wmImg, offset, 1.0)
	}
	return dst
}
