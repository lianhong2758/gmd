package gmd

import (
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/go-fonts/dejavu/dejavumathtexgyre"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

type fontSet struct {
	body, mono, emoji *opentype.Font
	symbols           func() (*opentype.Font, error)
}

func loadFont(data []byte, idx int) (*opentype.Font, error) {
	collection, e := opentype.ParseCollection(data)
	if e != nil {
		return nil, e
	}
	if idx < 0 || idx >= collection.NumFonts() {
		return nil, fmt.Errorf("invalid font index %d", idx)
	}
	return collection.Font(idx)
}

func loadFonts(o Options) (fs fontSet, err error) {
	if len(o.Font) == 0 {
		o.Font = goregular.TTF
	}
	if len(o.MonoFont) == 0 {
		o.MonoFont = gomono.TTF
	}
	if fs.body, err = loadFont(o.Font, o.FontIndex); err != nil {
		return fs, fmt.Errorf("body: %w", err)
	}
	if fs.mono, err = loadFont(o.MonoFont, o.MonoFontIndex); err != nil {
		return fs, fmt.Errorf("mono: %w", err)
	}
	if len(o.EmojiFont) != 0 {
		if fs.emoji, err = loadFont(o.EmojiFont, o.EmojiFontIndex); err != nil {
			return fs, fmt.Errorf("emoji: %w", err)
		}
	}
	// Ordinary text only needs this font when other fonts lack a glyph.
	// 普通文本仅在其他字体缺字时才需要符号字体。
	fs.symbols = sync.OnceValues(func() (*opentype.Font, error) { return loadFont(dejavumathtexgyre.TTF, 0) })
	return
}

type faceKey struct {
	f    *opentype.Font
	size float64
}

func (k faceKey) ppem() fixed.Int26_6 { return fixed.Int26_6(math.Round(k.size * 64)) }

func (k faceKey) get(cache map[faceKey]font.Face) font.Face {
	if f := cache[k]; f != nil {
		return f
	}
	f, _ := opentype.NewFace(k.f, &opentype.FaceOptions{Size: k.size, DPI: 72, Hinting: font.HintingNone})
	face := &scaledFace{Face: f, key: k}
	cache[k] = face
	return face
}

// Match SVG's pixel size for kerning. The embedded opentype.Face uses
// UnitsPerEm instead of the requested ppem for pair adjustments.
//
// 字偶间距与 SVG 一样按实际像素字号计算，避免内嵌的 opentype.Face 用字体设计单位代替目标字号。
type scaledFace struct {
	font.Face
	key faceKey
	buf sfnt.Buffer
}

func (f *scaledFace) Kern(left, right rune) fixed.Int26_6 {
	a, _ := f.key.f.GlyphIndex(&f.buf, left)
	b, _ := f.key.f.GlyphIndex(&f.buf, right)
	k, _ := f.key.f.Kern(&f.buf, a, b, f.key.ppem(), font.HintingNone)
	return k
}

func closeFaces(cache map[faceKey]font.Face) {
	for _, f := range cache {
		f.Close()
	}
}

type style struct {
	mark                                            string
	rise                                            float64
	size                                            float64
	ink                                             string
	bold, italic, mono, code, link, strike, symbols bool
}

func (l *layout) body() style { return style{size: l.theme.BaseFontSize, ink: l.theme.Text} }

func (l *layout) pick(r rune, s style) (*opentype.Font, rune) {
	fs := l.fonts
	primary := fs.body
	if s.mono {
		primary = fs.mono
	} else if s.symbols {
		primary, _ = fs.symbols()
	} else if r >= 0x1f000 && fs.emoji != nil {
		primary = fs.emoji
	}
	for _, f := range []*opentype.Font{primary, fs.body, fs.emoji} {
		if f != nil {
			if id, e := f.GlyphIndex(nil, r); e == nil && id != 0 {
				return f, r
			}
		}
	}
	symbols, err := fs.symbols()
	if err != nil {
		l.fail(fmt.Errorf("symbols: %w", err))
		return fs.body, '?'
	}
	if symbols != primary {
		if id, e := symbols.GlyphIndex(nil, r); e == nil && id != 0 {
			return symbols, r
		}
	}
	if !l.missing[r] {
		l.missing[r] = true
		l.issue(fmt.Errorf("missing glyph %U; specify a font covering the text", r))
	}
	return symbols, '?'
}

// textBox shares the baseline across fallback fonts and measures whole runs
// (not individual bytes), preserving kerning inside words.
//
// 回退字体共用同一基线。按连续文本而非单个字节测量，保留单词内部的字偶间距。
func (l *layout) textBox(text string, s style) box {
	var b box
	var active *opentype.Font
	var run strings.Builder
	var descent float64
	flush := func() {
		if run.Len() == 0 {
			return
		}
		key := faceKey{active, s.size}
		face := key.get(l.faces)
		m := face.Metrics()
		b.base = max(b.base, float64(m.Ascent)/64)
		descent = max(descent, float64(m.Descent)/64)
		str := run.String()
		run.Reset()
		w := float64(font.MeasureString(face, str)) / 64
		if strings.TrimSpace(str) != "" {
			b.ops = append(b.ops, operation{x: b.w, text: str, ink: s.ink, face: key, bold: s.bold, italic: s.italic})
		}
		b.w += w
	}
	for _, ch := range text {
		if ch == '\ufe0f' || ch == '\ufe0e' || ch == '\u200d' {
			continue
		}
		f, r := l.pick(ch, s)
		if active != f {
			flush()
			active = f
		}
		run.WriteRune(r)
	}
	flush()
	b.h = b.base + descent
	for i := range b.ops {
		b.ops[i].y = b.base
	}
	b.decorate(s)
	return b
}

func (b *box) decorate(s style) {
	if s.mark != "" && b.w > 0 {
		b.ops = append([]operation{{w: b.w, h: b.h, ink: s.mark}}, b.ops...)
	}
	if s.rise != 0 {
		b.base += s.rise
		b.h += max(0, s.rise)
	}
	if s.link {
		b.rect(0, b.base+2, b.w, 1, 0, s.ink)
	}
	if s.strike {
		b.rect(0, b.base-.32*s.size, b.w, max(1, .06*s.size), 0, s.ink)
	}
}
