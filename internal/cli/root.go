package cli

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "wmark",
	Short: "多格式水印工具(明水印 + 暗水印)",
	Long: `wmark 是一个 Go 编写的 CLI 工具,支持 8 种文件格式的明水印和暗水印。

支持格式: png, jpg, jpeg, pdf, docx, pptx, xlsx, txt

明水印: 文本(1/4/9/16/25 宫格) + 图片(任意位置)
暗水印: 图片用 DCT 频域,文档用零宽字符(支持中文/英文/数字/特殊符号)
加密: AES-256-GCM,口令派生
批量: 目录递归 + 并发处理`,
	Version: "1.0.0",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(visibleAddCmd)
	invisibleCmd.AddCommand(invisibleAddCmd)
	invisibleCmd.AddCommand(invisibleExtractCmd)
	rootCmd.AddCommand(invisibleCmd)
	rootCmd.AddCommand(batchCmd)
}
