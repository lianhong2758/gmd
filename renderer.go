// Package gmd lays out Markdown once and paints it on raster or SVG canvases.
//
// gmd 包只需对 Markdown 排版一次，即可在位图或 SVG 画布上绘制。
package gmd

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"

	"github.com/lianhong2758/gmd/internal/highlight"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
)

// Options configures layout and resource loading. New copies the options,
// but the font bytes must stay immutable while renderers or documents use them.
//
// Options 配置排版和资源加载。New 会复制选项，但渲染器和文档使用的字体字节必须保持只读。
type Options struct {
	// Extensions handle fences, inline spans, display blocks and containers for this renderer only.
	// 仅为当前渲染器注册围栏、行内、独立块及容器扩展。
	Extensions []Extension
	Width      int
	// PNGCompression controls PNG output. Zero uses png.DefaultCompression.
	// PNG 输出压缩级别，零值使用 png.DefaultCompression。
	PNGCompression png.CompressionLevel
	// ImageScaler selects draw.CatmullRom (default) or draw.BiLinear for bitmaps.
	// 位图缩放使用 draw.CatmullRom（默认）或 draw.BiLinear。
	ImageScaler *draw.Kernel
	Theme       *Theme
	// BaseDir resolves relative image paths; it does not restrict file access.
	// BaseDir 用于解析相对图片路径，不限制文件访问范围。
	BaseDir                                  string
	Font, MonoFont, EmojiFont                []byte
	FontIndex, MonoFontIndex, EmojiFontIndex int

	// ImageLoader defaults to local files and Base64 data. Use LoadImage
	// to enable HTTP(S) only for trusted documents.
	// 默认加载本地文件和 Base64 数据。仅对可信文档使用 LoadImage 开启 HTTP(S)。
	ImageLoader func(baseDir, src string) (image.Image, error)

	// Strict turns recoverable errors such as missing images, unsupported
	// math and missing glyphs into layout failures.
	// 启用严格模式后，缺图、公式不支持、缺字等可恢复错误会导致排版失败。
	Strict bool
	// Warn receives recoverable errors when Strict is false.
	// 非严格模式下，Warn 接收可恢复的错误。
	Warn func(error)
}

// Renderer reuses a theme and parsed fonts across independent layouts.
//
// 渲染器在多次独立排版之间复用主题和已解析的字体。
type Renderer struct {
	lexers     *highlight.LexerCache
	parser     parser.Parser
	extensions extensionRegistry
	options    Options
	theme      Theme
	fonts      fontSet
}

// New validates the options and loads fonts. Zero options select a page width
// of 1200 pixels and the white theme.
//
// 校验选项并加载字体。使用零值选项时，页面宽度为 1200 像素，主题为纯白。
func New(o Options) (*Renderer, error) {
	switch o.PNGCompression {
	case png.DefaultCompression, png.NoCompression, png.BestSpeed, png.BestCompression:
	default:
		return nil, fmt.Errorf("invalid PNG compression level %d", o.PNGCompression)
	}
	if o.ImageScaler == nil {
		o.ImageScaler = draw.CatmullRom
	}
	if o.ImageScaler != draw.CatmullRom && o.ImageScaler != draw.BiLinear {
		return nil, fmt.Errorf("image scaler must be draw.CatmullRom or draw.BiLinear")
	}
	if o.Width == 0 {
		o.Width = 1200
	}
	t, _ := Preset(ThemeWhite)
	if o.Theme != nil {
		t = *o.Theme
	}
	if err := t.Validate(); err != nil {
		return nil, err
	}
	if o.Width > 16384 || float64(o.Width) < 2*t.Padding+4*t.BaseFontSize {
		return nil, fmt.Errorf("invalid width %d for font size and padding", o.Width)
	}
	if o.ImageLoader == nil {
		o.ImageLoader = localImage
	}
	exts, err := registerExtensions(o.Extensions)
	if err != nil {
		return nil, err
	}
	fs, err := loadFonts(o)
	if err != nil {
		return nil, err
	}
	opts := []goldmark.Option{
		goldmark.WithExtensions(extension.Linkify, extension.Table, extension.TaskList, extension.Footnote, extension.DefinitionList),
		goldmark.WithParserOptions(parser.WithInlineParsers(
			util.Prioritized(inlineExtras{extension.NewStrikethroughParser()}, 150),
			util.Prioritized(sizedImageParser{}, 160),
			util.Prioritized(hanEmphasis{parser.NewEmphasisParser()}, 499),
		)),
	}
	if len(exts.containers) > 0 {
		cp := containerParser{exts.containers}
		opts = append(opts, goldmark.WithParserOptions(
			parser.WithBlockParsers(util.Prioritized(cp, 145)),
			parser.WithASTTransformers(util.Prioritized(cp, 900)),
		))
	}
	if len(exts.rules) > 0 {
		opts = append(opts, goldmark.WithParserOptions(
			parser.WithInlineParsers(util.Prioritized(exts, 140)),
			parser.WithBlockParsers(util.Prioritized(displayParser{exts}, 140)),
		))
	}
	return &Renderer{
		parser:     goldmark.New(opts...).Parser(),
		lexers:     &highlight.LexerCache{},
		extensions: exts, options: o, theme: t, fonts: fs,
	}, nil
}

// A layout owns its drawing state, including font.Face instances.
//
// 每次排版单独管理绘制状态，包括 font.Face 实例。
type layout struct {
	theme Theme
	align string
	*Renderer
	src      []byte
	faces    map[faceKey]font.Face
	images   map[string]image.Image
	err      error
	missing  map[rune]bool
	measures map[measureKey]metric
}

func (l *layout) issue(err error) {
	if l.options.Strict {
		l.fail(err)
	} else if l.options.Warn != nil {
		l.options.Warn(err)
	}
}

func (l *layout) fail(err error) {
	if l.err == nil {
		l.err = err
	}
}

func (l *layout) checkHeight(h float64) {
	if h > 32767 || h*float64(l.options.Width) > 48e6 {
		l.fail(fmt.Errorf("document too tall; split into smaller documents"))
	}
}

// Layout parses Markdown, resolves resources and computes all positions. No
// output canvas is allocated until the caller selects a backend.
//
// 解析 Markdown、加载资源并计算所有元素的位置。选定绘制后端后才分配输出画布。
func (r *Renderer) Layout(src []byte) (*Document, error) {
	src = bytes.TrimPrefix(src, []byte{0xef, 0xbb, 0xbf})
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	l := &layout{
		Renderer: r, src: src, theme: r.theme,
		faces:    make(map[faceKey]font.Face),
		images:   make(map[string]image.Image),
		missing:  make(map[rune]bool),
		measures: make(map[measureKey]metric),
	}
	defer closeFaces(l.faces)
	root := r.parser.Parse(text.NewReader(src))
	pad := r.theme.Padding
	content := l.blocks(root, float64(r.options.Width)-2*pad, 0)
	h := max(1, math.Ceil(content.h+2*pad))
	l.checkHeight(h)
	if l.err != nil {
		return nil, l.err
	}
	var page box
	page.rect(0, 0, float64(r.options.Width), h, 0, r.theme.Background)
	page.place(content, pad, pad)
	ops := make([]operation, 0, len(page.ops)+page.descendants)
	return &Document{
		width: r.options.Width, height: int(h), ops: page.flatten(ops, 0, 0, 1),
		pngCompression: r.options.PNGCompression, imageScaler: r.options.ImageScaler,
	}, nil
}
