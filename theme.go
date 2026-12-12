package gmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2/styles"
)

// Theme uses pixels, line-height multipliers and opaque #RRGGBB colors.
// Start from Preset and override individual fields.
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

// Preset returns a copy of a built-in theme. Older CLI spellings remain aliases.
func Preset(name string) (Theme, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "", "default":
		name = ThemeWhite
	case "github-dark":
		name = ThemeGitHub
	case "vscode-dark":
		name = ThemeVSCode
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

// LoadTheme accepts a built-in name or a JSON file overlaying a Base preset.
func LoadTheme(name string) (Theme, error) {
	if !strings.HasSuffix(strings.ToLower(name), ".json") {
		return Preset(name)
	}
	b, e := os.ReadFile(name)
	if e != nil {
		return Theme{}, e
	}
	return ParseTheme(b)
}

func ParseTheme(b []byte) (Theme, error) {
	b = bytes.TrimSpace(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf}))
	var header struct{ Base string }
	if len(b) == 0 || b[0] != '{' {
		return Theme{}, fmt.Errorf("theme must be a JSON object")
	}
	if err := json.Unmarshal(b, &header); err != nil {
		return Theme{}, err
	}
	t, err := Preset(header.Base)
	if err != nil {
		return Theme{}, err
	}
	dst := struct {
		Base string
		*Theme
	}{header.Base, &t}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err = d.Decode(&dst); err != nil {
		return Theme{}, err
	}
	return t, t.validate()
}

func (t Theme) validate() error {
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
