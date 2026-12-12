// Package theme defines document presets, typed sections and JSON overlays.
//
// theme 包提供内置文档主题、分组配置和 JSON 覆盖机制。
package theme

import (
	"fmt"
	"math"
	"strconv"

	"github.com/alecthomas/chroma/v2/styles"
)

// Theme uses pixels, line-height multipliers and opaque #RRGGBB colors.
// Start from Preset and override individual fields.
//
// 尺寸以像素为单位，行高用倍数表示，颜色采用不透明的 #RRGGBB 格式。
// 建议先通过 Preset 取得预设，再修改所需字段。
type Theme struct {
	Background, Text, MutedText, Link, Rule                                    string
	QuoteBar, QuoteFill, CodeFill, CodeText, CodeLabel, InlineCode, InlineText string
	TableHeader, TableStripe, TableBorder, Math                                string
	Highlight                                                                  string
	Padding, BlockGap, ParagraphGap, ListItemGap, ListIndent                   float64
	QuotePaddingX, QuotePaddingY, QuoteBarWidth                                float64
	CodePaddingX, CodePaddingY, InlineCodePaddingX, InlineCodePaddingY         float64
	CellPadding, BaseFontSize, BaseLineHeight, CodeLineHeight, Radius          float64
	HeadingScale                                                               [6]float64
}

// Validate checks the fully resolved settings before layout.
//
// 排版前检查合并后的完整主题配置。
func (t Theme) Validate() error {
	for _, c := range []string{t.Background, t.Text, t.MutedText, t.Link, t.Rule, t.QuoteBar, t.QuoteFill, t.CodeFill, t.CodeText, t.CodeLabel, t.InlineCode, t.InlineText, t.TableHeader, t.TableStripe, t.TableBorder, t.Math} {
		if len(c) != 7 || c[0] != '#' {
			return fmt.Errorf("expected #RRGGBB color, got %q", c)
		}
		if _, err := strconv.ParseUint(c[1:], 16, 24); err != nil {
			return fmt.Errorf("invalid color %q", c)
		}
	}
	for _, n := range []float64{t.Padding, t.BlockGap, t.ParagraphGap, t.ListItemGap, t.ListIndent, t.QuotePaddingX, t.QuotePaddingY, t.QuoteBarWidth, t.CodePaddingX, t.CodePaddingY, t.InlineCodePaddingX, t.InlineCodePaddingY, t.CellPadding, t.Radius} {
		if math.IsNaN(n) || n < 0 || n > 1024 {
			return fmt.Errorf("invalid spacing %v", n)
		}
	}
	if !(t.BaseFontSize >= 8 && t.BaseFontSize <= 128 && t.BaseLineHeight >= 1 && t.BaseLineHeight <= 4 && t.CodeLineHeight >= 1 && t.CodeLineHeight <= 4) {
		return fmt.Errorf("invalid font size or line height")
	}
	for _, n := range t.HeadingScale {
		if !(n >= .5 && n <= 4) {
			return fmt.Errorf("invalid heading scale")
		}
	}
	if t.Highlight != "none" && (styles.Get(t.Highlight) == nil || styles.Get(t.Highlight).Name != t.Highlight) {
		return fmt.Errorf("unknown highlight style %q", t.Highlight)
	}
	return nil
}
