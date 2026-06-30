package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fh/go-watermark/internal/batch"
	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/format"
	"github.com/fh/go-watermark/internal/invisible"
	"github.com/fh/go-watermark/internal/visible"
	"github.com/spf13/cobra"
)

var (
	batchOp          string
	batchInput       string
	batchOutput      string
	batchText        string
	batchKey         string
	batchImage       string
	batchColor       string
	batchFont        string
	batchConcurrency int
	batchRecursive   bool
	batchGrid        int
)

var batchCmd = &cobra.Command{
	Use:   "batch",
	Short: "批量处理目录",
	Long:  "对目录中的所有支持格式文件应用相同的水印操作,支持并发",
	RunE:  runBatch,
}

func init() {
	batchCmd.Flags().StringVarP(&batchOp, "operation", "p", "", "操作: visible-add / invisible-add / invisible-extract")
	batchCmd.Flags().StringVarP(&batchInput, "input", "i", "", "输入目录(必需)")
	batchCmd.Flags().StringVarP(&batchOutput, "output", "o", "", "输出目录(默认 <input>_out)")
	batchCmd.Flags().StringVarP(&batchText, "text", "t", "", "水印文本")
	batchCmd.Flags().StringVarP(&batchKey, "key", "k", "", "加密口令(暗水印必填)")
	batchCmd.Flags().StringVarP(&batchImage, "image", "", "", "图片水印路径")
	batchCmd.Flags().StringVarP(&batchColor, "color", "c", "#FF000080", "文本水印颜色")
	batchCmd.Flags().StringVarP(&batchFont, "font", "f", "", "字体文件")
	batchCmd.Flags().IntVarP(&batchConcurrency, "concurrency", "", 4, "并发数")
	batchCmd.Flags().BoolVarP(&batchRecursive, "recursive", "", false, "递归子目录")
	batchCmd.Flags().IntVarP(&batchGrid, "grid", "g", 9, "宫格数")
	_ = batchCmd.MarkFlagRequired("input")
	_ = batchCmd.MarkFlagRequired("operation")
}

func runBatch(cmd *cobra.Command, args []string) error {
	input := batchInput
	output := batchOutput

	if output == "" {
		output = input + "_out"
	}
	if err := os.MkdirAll(output, 0755); err != nil {
		return err
	}

	files, err := batch.ScanDir(input, batchRecursive)
	if err != nil {
		return fmt.Errorf("扫描目录失败: %w", err)
	}
	if len(files) == 0 {
		common.Warn("未找到支持的文件")
		return nil
	}
	common.Info("找到 %d 个文件,开始处理...", len(files))

	processor := buildBatchProcessor(input, output, batchOp)

	return batch.RunBatch(files, input, output, batchConcurrency, processor)
}

func buildBatchProcessor(inDir, outDir, op string) batch.Processor {
	switch op {
	case "visible-add":
		cfg := visible.Config{
			Text:     batchText,
			Image:    batchImage,
			Color:    batchColor,
			Opacity:  1.0,
			FontSize: 36,
			Font:     batchFont,
			Grid:     batchGrid,
			Rotation: -30,
			Margin:   20,
		}
		return func(in, out string) error {
			ft := format.DetectOrUnknown(in)
			if ft == common.FormatUnknown {
				return fmt.Errorf("unsupported format")
			}
			return visible.AddWatermark(in, out, ft, cfg)
		}
	case "invisible-add":
		cfg := invisible.Config{
			Text:      batchText,
			Key:       batchKey,
			Algorithm: "auto",
			Strength:  30,
			Repeat:    3,
		}
		return func(in, out string) error {
			ft := format.DetectOrUnknown(in)
			if ft == common.FormatUnknown {
				return fmt.Errorf("unsupported format")
			}
			return invisible.AddWatermark(in, out, ft, cfg)
		}
	case "invisible-extract":
		cfg := invisible.Config{
			Key:       batchKey,
			Algorithm: "auto",
			Strength:  30,
			Repeat:    3,
		}
		return func(in, out string) error {
			ft := format.DetectOrUnknown(in)
			if ft == common.FormatUnknown {
				return fmt.Errorf("unsupported format")
			}
			text, err := invisible.ExtractWatermark(in, ft, cfg)
			if err != nil {
				return err
			}
			// 提取结果写到 <out>.txt(避免与原文件冲突)
			return os.WriteFile(out+".txt", []byte(text), 0644)
		}
	default:
		return nil
	}
}

func getExt(path string) string {
	return filepath.Ext(path)
}

func addSuffix(path, suffix string) string {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(filepath.Base(path), ext)
	dir := filepath.Dir(path)
	return filepath.Join(dir, base+suffix+ext)
}
