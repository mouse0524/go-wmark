package visible

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"

	"github.com/xuri/excelize/v2"

	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/visible/layout"
	"github.com/fh/go-watermark/internal/visible/render"
)

func addXLSXWatermark(input, output string, cfg Config) error {
	wmImg, err := buildXLSXWatermarkImage(cfg)
	if err != nil {
		return common.NewError("build watermark image", input, err)
	}
	wmPath := output + ".watermark.png"
	tmpFile, err := os.Create(wmPath)
	if err != nil {
		return common.NewError("create temp image", wmPath, err)
	}
	if err := png.Encode(tmpFile, wmImg); err != nil {
		tmpFile.Close()
		os.Remove(wmPath)
		return common.NewError("encode temp image", wmPath, err)
	}
	tmpFile.Close()
	defer os.Remove(wmPath)

	f, err := excelize.OpenFile(input)
	if err != nil {
		return common.NewError("open XLSX", input, err)
	}
	defer f.Close()

	for _, sheet := range f.GetSheetList() {
		if err := f.AddPicture(sheet, "A1", wmPath, &excelize.GraphicOptions{
			OffsetX:         50,
			OffsetY:         50,
			ScaleX:          1.0,
			ScaleY:          1.0,
			LockAspectRatio: false,
		}); err != nil {
			return common.NewError("add picture", sheet, err)
		}
	}
	return f.SaveAs(output)
}

func buildXLSXWatermarkImage(cfg Config) (image.Image, error) {
	const w, h = 800, 300
	canvas := image.NewRGBA(image.Rect(0, 0, w, h))

	var wmImg image.Image
	if cfg.Image != "" {
		src, err := loadImage(cfg.Image)
		if err != nil {
			return nil, err
		}
		wmImg = render.RenderImage(src, 1.0, cfg.Rotation, float64(cfg.Opacity))
	} else {
		textColor := render.ParseColor(cfg.Color)
		loader, _ := loadFontLoader(cfg.Font)
		t, err := render.RenderText(cfg.Text, textColor, float64(cfg.FontSize), loader)
		if err != nil {
			return nil, err
		}
		var wm image.Image = t
		if cfg.Rotation != 0 {
			wm = toNRGBA(t)
		}
		wmImg = wm
	}

	bounds := canvas.Bounds()
	wmW := wmImg.Bounds().Dx()
	wmH := wmImg.Bounds().Dy()
	pts := layout.Positions(bounds.Dx(), bounds.Dy(), wmW, wmH, 20, layout.Grid1)
	for _, p := range pts {
		offset := image.Pt(p.X-wmW/2, p.Y-wmH/2)
		drawWatermark(canvas, wmImg, offset)
	}
	return canvas, nil
}

func drawWatermark(dst *image.RGBA, src image.Image, offset image.Point) {
	bounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := src.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			dx := x - bounds.Min.X + offset.X
			dy := y - bounds.Min.Y + offset.Y
			if dx < 0 || dy < 0 || dx >= dst.Bounds().Dx() || dy >= dst.Bounds().Dy() {
				continue
			}
			dr, dg, db, da := dst.At(dx, dy).RGBA()
			af := float32(a>>8) / 255.0
			or := uint8(float32(r>>8)*af + float32(dr>>8)*(1-af))
			og := uint8(float32(g>>8)*af + float32(dg>>8)*(1-af))
			ob := uint8(float32(b>>8)*af + float32(db>>8)*(1-af))
			oa := uint8(float32(a>>8) + float32(da>>8)*(1-af))
			if oa > 255 {
				oa = 255
			}
			dst.Set(dx, dy, color.RGBA{or, og, ob, oa})
		}
	}
}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

func toNRGBA(src image.Image) image.Image {
	bounds := src.Bounds()
	out := image.NewNRGBA(bounds)
	cols := bounds.Dx()
	rows := bounds.Dy()
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			r, g, b, a := src.At(x+bounds.Min.X, y+bounds.Min.Y).RGBA()
			_ = b
			out.SetNRGBA(x+bounds.Min.X, y+bounds.Min.Y, color.NRGBA{
				uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8),
			})
		}
	}
	return out
}

var _ = bytes.NewBuffer
