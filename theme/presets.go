package theme

import (
	"fmt"
	"strings"
)

// Built-in document theme names.
//
// 内置文档主题的名称。
const (
	White  = "white"
	GitHub = "github"
	VSCode = "vscode"
)

// Names lists only built-in document themes, not Chroma token styles.
//
// 只列出内置文档主题，不包含 Chroma 代码高亮样式。
func Names() []string { return []string{White, GitHub, VSCode} }

var builtinThemeConfigs = map[string]Theme{
	White: {
		Highlight:      "github",
		BaseLineHeight: 1.55,
		Radius:         6,
		QuoteBarWidth:  4,
		QuotePaddingY:  12,
		HeadingScale:   [6]float64{1.8, 1.55, 1.35, 1.2, 1.1, 1},
		Background:     "#ffffff",
		Text:           "#202020",
		MutedText:      "#606060",
		Link:           "#1565c0",
		Rule:           "#d8d8d8",
		QuoteBar:       "#a8a8a8",
		QuoteFill:      "#f8f8f8",
		CodeFill:       "#f6f6f6",
		CodeText:       "#242424",
		CodeLabel:      "#606060",
		InlineCode:     "#efefef",
		InlineText:     "#242424",
		TableHeader:    "#f1f1f1",
		TableStripe:    "#fafafa",
	},
	GitHub: {
		Highlight:      "github-dark",
		BaseLineHeight: 1.5,
		Radius:         6,
		QuoteBarWidth:  5,
		QuotePaddingY:  0,
		HeadingScale:   [6]float64{2, 1.5, 1.25, 1, .875, .85},
		Background:     "#0d1117",
		Text:           "#f0f6fc",
		MutedText:      "#9198a1",
		Link:           "#4493f8",
		Rule:           "#3d444d",
		QuoteBar:       "#3d444d",
		QuoteFill:      "#0d1117",
		CodeFill:       "#151b23",
		CodeText:       "#f0f6fc",
		CodeLabel:      "#9198a1",
		InlineCode:     "#262c36",
		InlineText:     "#f0f6fc",
		TableHeader:    "#0d1117",
		TableStripe:    "#151b23",
	},
	VSCode: {
		Highlight:      "vscode-dark-plus",
		BaseLineHeight: 1.6,
		Radius:         3,
		QuoteBarWidth:  5,
		QuotePaddingY:  8,
		HeadingScale:   [6]float64{2, 1.5, 1.17, 1, .83, .75},
		Background:     "#1e1e1e",
		Text:           "#cccccc",
		MutedText:      "#9d9d9d",
		Link:           "#3794ff",
		Rule:           "#454545",
		QuoteBar:       "#007acc",
		QuoteFill:      "#222222",
		CodeFill:       "#252526",
		CodeText:       "#d4d4d4",
		CodeLabel:      "#aaaaaa",
		InlineCode:     "#303030",
		InlineText:     "#ce9178",
		TableHeader:    "#2d2d2d",
		TableStripe:    "#232323",
	},
}

// Preset returns a copy of a built-in theme. Older CLI spellings remain aliases.
//
// 返回内置主题的副本，兼容旧版命令行使用的主题别名。
func Preset(name string) (Theme, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "", "default":
		name = White
	case "github-dark":
		name = GitHub
	case "vscode-dark":
		name = VSCode
	}
	t, ok := builtinThemeConfigs[name]
	if !ok {
		return Theme{}, fmt.Errorf("unknown theme %q", name)
	}
	t.Padding = 48
	t.BlockGap = 24
	t.ParagraphGap = 18
	t.ListItemGap = 8
	t.ListIndent = 34
	t.QuotePaddingX = 18
	t.CodePaddingX = 20
	t.CodePaddingY = 18
	t.InlineCodePaddingX = 5
	t.InlineCodePaddingY = 2
	t.CellPadding = 11
	t.BaseFontSize = 22
	t.CodeLineHeight = 1.48
	t.TableBorder = t.Rule
	t.Math = t.Text
	return t, nil
}
