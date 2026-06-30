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
	invInput     string
	invOutput    string
	invText      string
	invKey       string
	invAlgorithm string
	invStrength  float64
	invRepeat    int
)

var invisibleAddCmd = &cobra.Command{
	Use:   "add",
	Short: "添加暗水印",
	Long:  "为文件添加不可见水印(支持中文/英文/数字/特殊符号)",
	RunE:  runInvisibleAdd,
}

var invisibleCmd = &cobra.Command{
	Use:   "invisible",
	Short: "暗水印操作(添加/提取)",
	Long:  "暗水印:图片用 DCT 频域,文档用零宽字符(支持中文/英文/数字/特殊符号)。加密:AES-256-GCM,口令派生",
}

func init() {
	invisibleAddCmd.Flags().StringVarP(&invInput, "input", "i", "", "输入文件路径(必填)")
	invisibleAddCmd.Flags().StringVarP(&invOutput, "output", "o", "", "输出文件路径(默认 <name>_iwm<ext>)")
	invisibleAddCmd.Flags().StringVarP(&invText, "text", "t", "", "暗水印内容")
	invisibleAddCmd.Flags().StringVarP(&invKey, "key", "k", "", "加密口令")
	invisibleAddCmd.Flags().StringVarP(&invAlgorithm, "algorithm", "a", "auto", "算法 auto/dct/zwc")
	invisibleAddCmd.Flags().Float64VarP(&invStrength, "strength", "s", 20, "DCT 嵌入强度(图片,默认 20,范围 0-30,值越大越鲁棒但越易察觉)")
	invisibleAddCmd.Flags().IntVarP(&invRepeat, "repeat", "r", 5, "重复次数(默认 5,1-10,值越大越鲁棒但 payload 容量相应减少)")
	_ = invisibleAddCmd.MarkFlagRequired("input")
	_ = invisibleAddCmd.MarkFlagRequired("text")
	_ = invisibleAddCmd.MarkFlagRequired("key")
}

func runInvisibleAdd(cmd *cobra.Command, args []string) error {
	input, _ := cmd.Flags().GetString("input")
	output, _ := cmd.Flags().GetString("output")

	ft := format.DetectOrUnknown(input)
	if ft == common.FormatUnknown {
		return fmt.Errorf("无法识别输入文件格式: %s", input)
	}

	cfg := invisible.Config{
		Text:      invText,
		Key:       invKey,
		Algorithm: invAlgorithm,
		Strength:  float32(invStrength),
		Repeat:    invRepeat,
	}

	if output == "" {
		ext := getExt(input)
		output = addSuffix(input, "_iwm"+ext)
	}

	if err := invisible.AddWatermark(input, output, ft, cfg); err != nil {
		common.Fail("添加暗水印失败: %v", err)
		os.Exit(1)
	}
	common.Success("暗水印已添加: %s -> %s", input, output)
	return nil
}
