package example_test

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid"
)

func TestMermaidGallery(t *testing.T) {
	src, err := os.ReadFile("mermaid_gallery.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []int{420, 820} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			r, err := gmd.New(gmd.Options{Width: w, Strict: true, Extensions: []gmd.Extension{mermaid.New()}})
			if err != nil {
				t.Fatal(err)
			}
			d, err := r.Layout(src)
			if err != nil {
				t.Fatal(err)
			}
			checkPNG(t, d, 0)
			var svg bytes.Buffer
			if err = d.WriteSVG(&svg); err != nil {
				t.Fatal(err)
			}
			for _, token := range []string{"Previous", "Current", "115", "#0b8475", "data:image/svg+xml;base64,", "v1.1", "Retry"} {
				if !bytes.Contains(svg.Bytes(), []byte(token)) {
					t.Errorf("missing %s", token)
				}
			}
		})
	}
}

func TestChartErrors(t *testing.T) {
	for _, src := range []string{
		"timeline\n: orphan",
		"journey\nCheck: 8: Alice",
		"kanban\nOnly[No cards]",
		"packet\n0-7: a\n7-8: b",
		"radar\naxis a,b,c\ncurve x{1,2}",
		"quadrantChart\nA: [1.1,0]",
		"treemap\nA: -1",
		"treemap\nA: 1\nEmpty",
		"gitGraph\ncheckout unknown",
		"sankey\nA,B,2\nB,A,1",
		"xychart\nbar \"bad [1,2]",
	} {
		if _, err := mermaid.Parse(src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestSVGInput(t *testing.T) {
	data, err := os.ReadFile("release.svg")
	if err != nil {
		t.Fatal(err)
	}
	r, err := gmd.New(gmd.Options{Strict: true, Width: 620})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{"release.svg", "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(data), "data:image/svg+xml," + url.PathEscape(string(data))} {
		d, err := r.Layout([]byte("![badge](" + src + " =240x)"))
		if err != nil {
			t.Fatal(err)
		}
		var svg bytes.Buffer
		if err = d.WriteSVG(&svg); err != nil {
			t.Fatal(err)
		}
		var root struct {
			Images []struct {
				Href   string  `xml:"href,attr"`
				Width  float64 `xml:"width,attr"`
				Height float64 `xml:"height,attr"`
			} `xml:"image"`
		}
		if err = xml.Unmarshal(svg.Bytes(), &root); err != nil {
			t.Fatal(err)
		}
		if len(root.Images) != 1 || root.Images[0].Width != 240 || root.Images[0].Height != 36 {
			t.Fatalf("bad image bounds")
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(root.Images[0].Href, "data:image/svg+xml;base64,"))
		if err != nil || !bytes.Contains(raw, []byte("<path")) {
			t.Fatal("expected nested SVG paths")
		}
		checkPNG(t, d, 0)
	}
	for _, raw := range []string{`<svg`, `<svg xmlns="http://www.w3.org/2000/svg" width="9000" height="9000"/>`} {
		if _, err := gmd.LoadImage("", "data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString([]byte(raw))); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}

func TestSVGIsolation(t *testing.T) {
	raw := `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
 <rect width="32" height="48" fill="red"/>
 <image href="signal.png" x="32" width="32" height="48"/>
 </svg>`
	src := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(raw))
	img, err := gmd.LoadImage("", src)
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, a := img.At(10, 10).RGBA()
	if r != 65535 || g != 0 || b != 0 || a != 65535 {
		t.Error("lost solid fill")
	}
	if _, _, _, alpha := img.At(45, 24).RGBA(); alpha != 0 {
		t.Error("unexpected external image pixels")
	}
}

func TestXYLegend(t *testing.T) {
	r, err := gmd.New(gmd.Options{Strict: true, Extensions: []gmd.Extension{mermaid.New()}})
	if err != nil {
		t.Fatal(err)
	}
	d, err := r.Layout([]byte(`~~~mermaid
---
config:
  xyChart:
    showLegend: false
    showDataLabel: true
---
xychart
  x-axis [a,b,c]
  y-axis -50 --> 50
  bar "hidden" [-31,0,27]
  line "trend" [6,5,4]
~~~`))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err = d.WriteSVG(&b); err != nil {
		t.Fatal(err)
	}
	s := b.String()
	if strings.Contains(s, "hidden") || strings.Contains(s, "trend") || !strings.Contains(s, `aria-label="-31"`) {
		t.Fatal("incorrect legend or data label")
	}
}
