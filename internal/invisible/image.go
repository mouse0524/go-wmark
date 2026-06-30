package invisible

import (
	"image"
	"image/png"
	"os"

	"github.com/disintegration/imaging"

	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/invisible/image_dct"
	"github.com/fh/go-watermark/internal/invisible/payload"
)

// addImageWatermark 在图片中嵌入 DCT 暗水印
// 输入:png/jpg/jpeg;输出:png(必须为无损格式,否则压缩会破坏水印)
func addImageWatermark(input, output string, cfg Config) error {
	src, err := imaging.Open(input, imaging.AutoOrientation(true))
	if err != nil {
		return common.NewError("open image", input, err)
	}
	pl, err := payload.BuildPayload(cfg.Text, cfg.Key)
	if err != nil {
		return common.NewError("build payload", input, err)
	}
	wm, err := image_dct.Embed(src, pl, cfg.Key, cfg.Strength, cfg.Repeat)
	if err != nil {
		return common.NewError("embed DCT", input, err)
	}
	return saveAsPNG(output, wm)
}

// extractImageWatermark 从图片中盲提取 DCT 暗水印
// 传 0 给 image_dct.Extract 让其做 magic 头扫描,自动确定 bit 长度
func extractImageWatermark(input string, cfg Config) (string, error) {
	src, err := imaging.Open(input)
	if err != nil {
		return "", common.NewError("open image", input, err)
	}
	pl, err := image_dct.Extract(src, cfg.Key, 0, cfg.Repeat)
	if err != nil {
		return "", common.NewError("extract DCT", input, err)
	}
	text, err := payload.ParsePayload(pl, cfg.Key)
	if err != nil {
		return "", common.NewError("extract DCT", input, err)
	}
	return text, nil
}

// saveAsPNG 把图像保存为 PNG 格式(必须无损,保留 DCT 系数)
func saveAsPNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
