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
		Radius:         14,
		Background:     "#ffffff",
		Text:           "#0f172a",
		MutedText:      "#475569",
		Link:           "#2563eb",
		Rule:           "#cbd5e1",
		QuoteBar:       "#94a3b8",
		QuoteFill:      "#f1f5f9",
		CodeFill:       "#f6f8fa",
		CodeText:       "#24292f",
		CodeLabel:      "#57606a",
		InlineCode:     "#e2e8f0",
		InlineText:     "#0f172a",
	},
	GitHub: {
		Highlight:      "github-dark",
		BaseLineHeight: 1.55,
		Radius:         12,
		Background:     "#0d1117",
		Text:           "#e6edf3",
		MutedText:      "#8b949e",
		Link:           "#58a6ff",
		Rule:           "#30363d",
		QuoteBar:       "#3fb950",
		QuoteFill:      "#161b22",
		CodeFill:       "#161b22",
		CodeText:       "#e6edf3",
		CodeLabel:      "#8b949e",
		InlineCode:     "#2d333b",
		InlineText:     "#e6edf3",
	},
	VSCode: {
		Highlight:      "github-dark",
		BaseLineHeight: 1.55,
		Radius:         12,
		Background:     "#23272e",
		Text:           "#abb2bf",
		MutedText:      "#abb2bf",
		Link:           "#61afef",
		Rule:           "#3e4452",
		QuoteBar:       "#4b5362",
		QuoteFill:      "#2e3440",
		CodeFill:       "#31363f",
		CodeText:       "#abb2bf",
		CodeLabel:      "#d19a66",
		InlineCode:     "#3a3f4b",
		InlineText:     "#ffffff",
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
	t.QuotePaddingY = 14
	t.QuoteBarWidth = 5
	t.CodePaddingX = 20
	t.CodePaddingY = 18
	t.InlineCodePaddingX = 5
	t.InlineCodePaddingY = 2
	t.CellPadding = 11
	t.BaseFontSize = 22
	t.CodeLineHeight = 1.48
	t.HeadingScale = [6]float64{1.8, 1.55, 1.35, 1.2, 1.1, 1}
	t.TableHeader = t.InlineCode
	t.TableStripe = t.QuoteFill
	t.TableBorder = t.Rule
	t.Math = t.Text
	return t, nil
}
