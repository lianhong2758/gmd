package gmd

import "github.com/lianhong2758/gmd/theme"

// Theme is the resolved theme. Existing flat fields and JSON remain supported.
//
// 已合并配置的主题，兼容原有扁平字段和 JSON 格式。
type Theme = theme.Theme

// Built-in theme names accepted by Preset and LoadTheme.
//
// Preset 和 LoadTheme 接受的内置主题名称。
const (
	ThemeWhite  = theme.White
	ThemeGitHub = theme.GitHub
	ThemeVSCode = theme.VSCode
)

// ThemeNames lists the three built-in document themes.
//
// 列出三个内置文档主题的名称。
func ThemeNames() []string { return theme.Names() }

// Preset returns an independent copy of a built-in theme.
//
// 返回指定内置主题的独立副本。
func Preset(name string) (Theme, error) { return theme.Preset(name) }

// LoadTheme accepts a built-in name or a JSON file path.
//
// 按内置主题名称或 JSON 文件路径加载主题。
func LoadTheme(name string) (Theme, error) { return theme.Load(name) }

// ParseTheme overlays flat and grouped JSON fields on a Base preset.
//
// 在 Base 指定的预设上依次应用 JSON 中的扁平字段和分组字段。
func ParseTheme(data []byte) (Theme, error) { return theme.Parse(data) }
