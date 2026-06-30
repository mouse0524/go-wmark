package cli

import (
	"fmt"
	"os"

	"github.com/fh/go-watermark/internal/common"
	"github.com/fh/go-watermark/internal/format"
	"github.com/fh/go-watermark/internal/invisible"
	"github.com/spf13/cobra"
)

var (
	extInput  string
	extRepeat int
)

var invisibleExtractCmd = &cobra.Command{
	Use:   "extract",
	Short: "提取暗水印",
	Long:  "从文件提取不可见水印(盲提取,无需原图)",
	RunE:  runInvisibleExtract,
}

func init() {
	invisibleExtractCmd.Flags().StringVarP(&extInput, "input", "i", "", "输入文件路径(必填)")
	invisibleExtractCmd.Flags().StringVarP(&invKey, "key", "k", "", "加密口令(必填)")
	invisibleExtractCmd.Flags().StringVarP(&invAlgorithm, "algorithm", "a", "auto", "算法 auto/dct/zwc")
	invisibleExtractCmd.Flags().IntVarP(&extRepeat, "repeat", "r", 5, "投票轮数(默认 5,需与嵌入时一致或更高)")
	_ = invisibleExtractCmd.MarkFlagRequired("input")
	_ = invisibleExtractCmd.MarkFlagRequired("key")
}

func runInvisibleExtract(cmd *cobra.Command, args []string) error {
	input, _ := cmd.Flags().GetString("input")

	ft := format.DetectOrUnknown(input)
	if ft == common.FormatUnknown {
		return fmt.Errorf("无法识别输入文件格式: %s", input)
	}

	cfg := invisible.Config{
		Key:       invKey,
		Algorithm: invAlgorithm,
		Repeat:    extRepeat,
	}

	text, err := invisible.ExtractWatermark(input, ft, cfg)
	if err != nil {
		common.Fail("提取暗水印失败: %v", err)
		os.Exit(1)
	}
	fmt.Println(text)
	return nil
}
