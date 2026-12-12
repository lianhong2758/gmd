package theme

// Sections groups theme settings for editing. Conversion in either direction
// copies all fields; there is no shared mutable state or implicit merging.
//
// 按用途对主题配置分组，便于编辑。双向转换都会复制全部字段，不共享可变状态，也不隐式合并配置。
type Sections struct {
	Page       Page
	Typography Typography
	Quote      Quote
	Code       Code
	Table      Table
}

// Page controls the background, spacing, list indentation and corner radius.
//
// 设置页面背景、间距、列表缩进和圆角半径。
type Page struct {
	Background, Rule                                                 string
	Padding, BlockGap, ParagraphGap, ListItemGap, ListIndent, Radius float64
}

// Typography sets text colors, base font size, line height and the size ratios
// for heading levels one through six.
//
// 设置文字颜色、基础字号、行高和一至六级标题的字号倍率。
type Typography struct {
	Text, MutedText, Link, Math  string
	BaseFontSize, BaseLineHeight float64
	HeadingScale                 [6]float64
}

// Quote styles the bar, background and padding of block quotes.
//
// 设置块引用的竖线、背景和内边距。
type Quote struct {
	Bar, Fill                    string
	PaddingX, PaddingY, BarWidth float64
}

// Code styles inline and fenced code. Highlight names a Chroma style or uses
// "none" to disable syntax highlighting.
//
// 设置行内代码和代码块的样式。Highlight 指定 Chroma 样式名，设为 "none" 可关闭语法高亮。
type Code struct {
	Fill, Text, Label, InlineFill, InlineText, Highlight           string
	PaddingX, PaddingY, InlinePaddingX, InlinePaddingY, LineHeight float64
}

// Table controls header, alternating row and border colors, plus cell padding.
//
// 设置表头、交替行和边框的颜色，以及单元格内边距。
type Table struct {
	Header, Stripe, Border string
	CellPadding            float64
}

// Sections returns a grouped copy of a resolved theme.
//
// 返回已合并主题的分组副本。
func (t Theme) Sections() Sections {
	return Sections{
		Page:       Page{t.Background, t.Rule, t.Padding, t.BlockGap, t.ParagraphGap, t.ListItemGap, t.ListIndent, t.Radius},
		Typography: Typography{t.Text, t.MutedText, t.Link, t.Math, t.BaseFontSize, t.BaseLineHeight, t.HeadingScale},
		Quote:      Quote{t.QuoteBar, t.QuoteFill, t.QuotePaddingX, t.QuotePaddingY, t.QuoteBarWidth},
		Code: Code{
			t.CodeFill, t.CodeText, t.CodeLabel, t.InlineCode, t.InlineText, t.Highlight,
			t.CodePaddingX, t.CodePaddingY, t.InlineCodePaddingX, t.InlineCodePaddingY, t.CodeLineHeight,
		},
		Table: Table{t.TableHeader, t.TableStripe, t.TableBorder, t.CellPadding},
	}
}

// Theme returns the flat value accepted by the renderer.
//
// 将分组配置转换为渲染器使用的扁平主题。
func (s Sections) Theme() Theme {
	p, f, q, c, t := s.Page, s.Typography, s.Quote, s.Code, s.Table
	return Theme{
		Background: p.Background, Rule: p.Rule, Padding: p.Padding,
		BlockGap: p.BlockGap, ParagraphGap: p.ParagraphGap, ListItemGap: p.ListItemGap, ListIndent: p.ListIndent, Radius: p.Radius,
		Text: f.Text, MutedText: f.MutedText, Link: f.Link, Math: f.Math,
		BaseFontSize: f.BaseFontSize, BaseLineHeight: f.BaseLineHeight, HeadingScale: f.HeadingScale,
		QuoteBar: q.Bar, QuoteFill: q.Fill, QuotePaddingX: q.PaddingX, QuotePaddingY: q.PaddingY, QuoteBarWidth: q.BarWidth,
		CodeFill: c.Fill, CodeText: c.Text, CodeLabel: c.Label,
		InlineCode: c.InlineFill, InlineText: c.InlineText, Highlight: c.Highlight,
		CodePaddingX: c.PaddingX, CodePaddingY: c.PaddingY,
		InlineCodePaddingX: c.InlinePaddingX, InlineCodePaddingY: c.InlinePaddingY, CodeLineHeight: c.LineHeight,
		TableHeader: t.Header, TableStripe: t.Stripe, TableBorder: t.Border, CellPadding: t.CellPadding,
	}
}
