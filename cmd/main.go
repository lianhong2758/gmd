package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lianhong2758/gmd"
	markfont "github.com/lianhong2758/gmd/font"
)

func main() {
	if err := run(os.Args[1:]); err != nil && err != flag.ErrHelp {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("gmd", flag.ContinueOnError)
	in := flags.String("in", "", "Markdown 文件路径，留空则使用内置示例")
	out := flags.String("out", "output/markdown.png", "输出文件，后缀选择 .png 或 .svg")
	width := flags.Int("width", 1200, "图片宽度")
	font := flags.String("font", "", "外部正文字体路径 TTF/OTF/TTC/OTC")
	fi := flags.Int("font-index", 0, "正文字体集合索引")
	mono := flags.String("mono-font", "", "外部代码等宽字体路径 TTF/OTF/TTC/OTC")
	mi := flags.Int("mono-font-index", 0, "代码字体集合索引")
	theme := flags.String("theme", gmd.ThemeWhite, "JSON 文件或内置主题: "+strings.Join(gmd.ThemeNames(), "，"))
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("请使用 -in 指定 Markdown 文件")
	}
	t, err := gmd.LoadTheme(*theme)
	if err != nil {
		return fmt.Errorf("主题配置无效: %w", err)
	}
	o := gmd.Options{
		Width: *width, Theme: &t, FontIndex: *fi, MonoFontIndex: *mi,
		ImageLoader: gmd.LoadImage,
		Warn:        func(err error) { fmt.Fprintln(os.Stderr, "警告:", err) },
	}
	src := []byte(sampleMarkdown)
	if *in != "" {
		src, err = os.ReadFile(*in)
		if err != nil {
			return err
		}
		o.BaseDir = filepath.Dir(*in)
	}
	if *font != "" {
		o.Font, err = os.ReadFile(*font)
		if err != nil {
			return err
		}
	} else {
		o.Font, _ = markfont.LoadFirstWindowsFont("msyh.ttc", "simsun.ttc")
	}
	if *mono != "" {
		o.MonoFont, err = os.ReadFile(*mono)
		if err != nil {
			return err
		}
	}
	o.EmojiFont, _ = markfont.LoadFirstWindowsFont("seguiemj.ttf", "seguisym.ttf")
	r, err := gmd.New(o)
	if err != nil {
		return err
	}
	if err = r.RenderToFile(src, *out); err != nil {
		return err
	}
	fmt.Printf("已生成图片: %s\n", *out)
	return nil
}
