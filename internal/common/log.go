package common

import (
	"fmt"
	"os"

	"github.com/fatih/color"
)

var (
	green  = color.New(color.FgGreen).SprintFunc()
	red    = color.New(color.FgRed).SprintFunc()
	yellow = color.New(color.FgYellow).SprintFunc()
	cyan   = color.New(color.FgCyan).SprintFunc()
)

func Info(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, cyan("[INFO] ")+format+"\n", args...)
}

func Success(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, green("[OK] ")+format+"\n", args...)
}

func Warn(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, yellow("[WARN] ")+format+"\n", args...)
}

func Fail(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, red("[ERROR] ")+format+"\n", args...)
}
