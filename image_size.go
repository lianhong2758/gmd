package gmd

import (
	"regexp"
	"strconv"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

type imageSize struct{ width, height, percent float64 }

// Only consume images with a size suffix. Leave standard Markdown images,
// titles, reference links and invalid sizes to the regular link parser.
type sizedImageParser struct{}

func (sizedImageParser) Trigger() []byte { return []byte{'!'} }

var sizedImagePattern = regexp.MustCompile(`^!\[((?:\\.|[^\[\]\\\n])*)\]\([ \t]*(<[^<>\n]+>|(?:\\.|[^()\s\\]|\([^()\s]*\))+)[ \t]+=(?:([0-9]*)[xX]([0-9]*)|([0-9]+)%)[ \t]*\)`)

func (sizedImageParser) Parse(_ ast.Node, r text.Reader, _ parser.Context) ast.Node {
	line, _ := r.PeekLine()
	if len(line) < 2 || line[1] != '[' {
		return nil
	}
	m := sizedImagePattern.FindSubmatch(line)
	if m == nil {
		return nil
	}
	value := func(b []byte) float64 {
		if len(b) == 0 {
			return 0
		}
		n, err := strconv.ParseUint(string(b), 10, 32)
		if err != nil || n == 0 {
			return -1
		}
		return float64(n)
	}
	size := imageSize{value(m[3]), value(m[4]), value(m[5])}
	if size.width < 0 || size.height < 0 || size.percent < 0 || size.width+size.height+size.percent == 0 {
		return nil
	}
	dest := m[2]
	if dest[0] == '<' && dest[len(dest)-1] == '>' {
		dest = dest[1 : len(dest)-1]
	}
	link := ast.NewLink()
	link.Destination = dest
	img := ast.NewImage(link)
	img.SetAttributeString("gmd-size", size)
	img.AppendChild(img, ast.NewString(m[1]))
	r.Advance(len(m[0]))
	return img
}

func (s imageSize) fit(width, height, available float64) (float64, float64) {
	switch {
	case s.percent > 0:
		s.width = available * s.percent / 100
	case s.width == 0 && s.height == 0:
		s.width = width
	case s.width == 0:
		s.width = s.height * width / height
	}
	if s.height == 0 {
		s.height = s.width * height / width
	}
	if s.width > available {
		s.height *= available / s.width
		s.width = available
	}
	return s.width, s.height
}
