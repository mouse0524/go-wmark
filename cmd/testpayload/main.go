package main

import (
	"fmt"
	"github.com/fh/go-watermark/internal/invisible/payload"
)

func main() {
	for _, text := range []string{"水印测试"} {
		pl, err := payload.BuildPayload(text, "123456")
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("text=%q len(text)=%d bytes=%d bits=%d\n",
			text, len(text), len(pl), len(pl)*8)
		fmt.Printf("first 16 bytes: % X\n", pl[:16])
	}
}
