// Package highlight resolves code palettes without changing Chroma's global registry.
//
// highlight 包在不修改 Chroma 全局注册表的情况下解析代码配色。
package highlight

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/styles"
)

var darkPlus = chroma.MustNewStyle("vscode-dark-plus", chroma.StyleEntries{
	chroma.Background:          "#d4d4d4 bg:#1e1e1e",
	chroma.Keyword:             "#569cd6",
	chroma.KeywordType:         "#4ec9b0",
	chroma.KeywordNamespace:    "#c586c0",
	chroma.NameClass:           "#4ec9b0",
	chroma.NameBuiltin:         "#4ec9b0",
	chroma.NameFunction:        "#dcdcaa",
	chroma.NameVariable:        "#9cdcfe",
	chroma.NameAttribute:       "#9cdcfe",
	chroma.NameTag:             "#569cd6",
	chroma.LiteralString:       "#ce9178",
	chroma.LiteralStringEscape: "#d7ba7d",
	chroma.LiteralNumber:       "#b5cea8",
	chroma.Comment:             "#6a9955",
	chroma.Error:               "#f44747",
})

// Get returns nil for unknown names instead of Chroma's fallback.
//
// 样式名未知时返回 nil，避免使用 Chroma 的默认回退样式。
func Get(name string) *chroma.Style {
	if name == darkPlus.Name {
		return darkPlus
	}
	if s := styles.Get(name); s != nil && s.Name == name {
		return s
	}
	return nil
}
