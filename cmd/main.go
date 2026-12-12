// Command gmd renders a Markdown file or the embedded sample as PNG or SVG.
//
// gmd 命令将 Markdown 文件或内置示例渲染为 PNG 或 SVG。
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/lianhong2758/gmd/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:]); err != nil && err != flag.ErrHelp {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
