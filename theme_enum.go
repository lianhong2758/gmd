package gmd

const (
	ThemeWhite  = "white"
	ThemeGitHub = "github"
	ThemeVSCode = "vscode"
)

// ThemeNames lists only built-in document themes, not Chroma token styles.
func ThemeNames() []string { return []string{ThemeWhite, ThemeGitHub, ThemeVSCode} }

var builtinThemeConfigs = map[string]Theme{
	ThemeWhite: {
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
	ThemeGitHub: {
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
	ThemeVSCode: {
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
