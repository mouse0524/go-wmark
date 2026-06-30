package visible

import (
	"fmt"
	"image"
	"image/color"
	"os"

	"github.com/disintegration/imaging"

	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/visible/render"
)

func addImageWatermark(input, output string, cfg Config) error {
	src, err := imaging.Open(input, imaging.AutoOrientation(true))
	if err != nil {
		return common.NewError("open image", input, err)
	}

	bounds := src.Bounds()
	imgW, imgH := bounds.Dx(), bounds.Dy()

	var wmImg image.Image
	if cfg.Image != "" {
		wmImgSrc, err := imaging.Open(cfg.Image, imaging.AutoOrientation(true))
		if err != nil {
			return common.NewError("open watermark image", cfg.Image, err)
		}
		wmImg = render.RenderImage(wmImgSrc, 1.0, cfg.Rotation, float64(cfg.Opacity))
	} else if cfg.Text != "" {
		// CJK 文本 + 未指定字体 → 自动加载系统 CJK 字体,避免中文方块
		loader, _ := loadFontLoader(cfg.Font)
		if loader == nil && render.ContainsCJK(cfg.Text) {
			loader = render.LoadSystemFont()
		}
		if loader == nil && render.ContainsCJK(cfg.Text) {
			return fmt.Errorf("文本含中文字符但未找到系统 CJK 字体,可用 -f 指定 TTF/OTF/TTC 字体路径")
		}
		// 字号自适应:千像素当量,clamp [0.5x, 3x]
		effective := autoFontSize(cfg.FontSize, imgW, imgH)
		textColor := render.ParseColor(cfg.Color)
		textImg, err := render.RenderText(cfg.Text, textColor, float64(effective), loader)
		if err != nil {
			return common.NewError("render text", input, err)
		}
		var wmFromText image.Image = textImg
		if cfg.Rotation != 0 {
			wmFromText = imaging.Rotate(textImg, float64(cfg.Rotation), color.Transparent)
		}
		wmImg = wmFromText
	} else {
		return fmt.Errorf("必须指定 text 或 image")
	}

	dst := render.ComposeToGrid(src, wmImg, cfg.GridLayout(), cfg.Margin)

	if err := saveImage(output, dst, input); err != nil {
		return common.NewError("save image", output, err)
	}
	return nil
}

// autoFontSize 根据图像最大边长把 FontSize 等比缩放
// 把 base 视为「千像素边长下的等效字号」,clamp [0.5x, 3x]
func autoFontSize(base int, w, h int) int {
	if base <= 0 {
		base = 36
	}
	if w <= 0 || h <= 0 {
		return base
	}
	longSide := w
	if h > longSide {
		longSide = h
	}
	scale := float64(longSide) / 1000.0
	if scale < 0.5 {
		scale = 0.5
	} else if scale > 3.0 {
		scale = 3.0
	}
	return int(float64(base) * scale)
}

func saveImage(output string, img image.Image, originalPath string) error {
	ext := extLower(originalPath)
	if ext == ".jpg" || ext == ".jpeg" {
		return imaging.Save(img, output, imaging.JPEGQuality(92))
	}
	return imaging.Save(img, output)
}

func extLower(path string) string {
	for i := len(path) - 1; i >= 0 && i > len(path)-6; i-- {
		if path[i] == '.' {
			return toLower(path[i:])
		}
	}
	return ""
}

func toLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func loadFontLoader(path string) (render.FontLoader, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return render.NewFontLoader(data)
}
