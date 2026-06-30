package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/format"
	"github.com/fh/go-watermark/internal/visible"
	"github.com/spf13/cobra"
)

var (
	visInput    string
	visOutput   string
	visText     string
	visImage    string
	visColor    string
	visOpacity  float64
	visFontSize int
	visFont     string
	visGrid     int
	visTile     bool
	visRotation int
	visMargin   int
)

var visibleAddCmd = &cobra.Command{
	Use:   "visible add",
	Short: "添加明水印",
	Long:  "为图片或文档添加明水印(文本或图片)",
	RunE:  runVisibleAdd,
}

func init() {
	visibleAddCmd.Flags().StringVarP(&visInput, "input", "i", "", "输入文件路径(必填)")
	visibleAddCmd.Flags().StringVarP(&visOutput, "output", "o", "", "输出文件路径(默认 <name>_wm<ext>)")
	visibleAddCmd.Flags().StringVarP(&visText, "text", "t", "", "文本水印内容")
	visibleAddCmd.Flags().StringVarP(&visImage, "image", "", "", "图片水印路径(png/jpg)")
	visibleAddCmd.Flags().StringVarP(&visColor, "color", "c", "#FF000080", "文本水印颜色(十六进制 RGBA)")
	visibleAddCmd.Flags().Float64VarP(&visOpacity, "opacity", "", 1.0, "图片水印透明度 0-1")
	visibleAddCmd.Flags().IntVarP(&visFontSize, "font-size", "", 36, "文本水印字号(像素)")
	visibleAddCmd.Flags().StringVarP(&visFont, "font", "f", "", "TTF 字体文件路径(支持中文)")
	visibleAddCmd.Flags().IntVarP(&visGrid, "grid", "g", 9, "宫格 1/4/9/16/25")
	visibleAddCmd.Flags().BoolVarP(&visTile, "tile", "", false, "平铺模式")
	visibleAddCmd.Flags().IntVarP(&visRotation, "rotation", "r", -30, "旋转角度")
	visibleAddCmd.Flags().IntVarP(&visMargin, "margin", "m", 20, "边距像素")
	_ = visibleAddCmd.MarkFlagRequired("input")
}

func runVisibleAdd(cmd *cobra.Command, args []string) error {
	input, _ := cmd.Flags().GetString("input")
	output, _ := cmd.Flags().GetString("output")

	if visText == "" && visImage == "" {
		return fmt.Errorf("必须指定 --text 或 --image 之一")
	}

	ft := format.DetectOrUnknown(input)
	if ft == common.FormatUnknown {
		return fmt.Errorf("无法识别输入文件格式: %s", input)
	}

	cfg := visible.Config{
		Text:     visText,
		Image:    visImage,
		Color:    visColor,
		Opacity:  float32(visOpacity),
		FontSize: visFontSize,
		Font:     visFont,
		Grid:     visGrid,
		Tile:     visTile,
		Rotation: visRotation,
		Margin:   visMargin,
	}

	if output == "" {
		ext := filepath.Ext(input)
		base := strings.TrimSuffix(filepath.Base(input), ext)
		output = filepath.Join(filepath.Dir(input), base+"_wm"+ext)
	}

	if err := visible.AddWatermark(input, output, ft, cfg); err != nil {
		common.Fail("添加明水印失败: %v", err)
		os.Exit(1)
	}
	common.Success("明水印已添加: %s -> %s", input, output)
	return nil
}
