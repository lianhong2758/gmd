package example_test

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/internal/cli"
)

// TestRenderFlowcharts writes matching PNG and SVG previews for visual inspection.
// 将同一组流程图导出为 PNG 和 SVG，方便对照检查。
func TestRenderFlowcharts(t *testing.T) {
	for _, tc := range []struct {
		name, theme string
		width       int
	}{
		{"white", gmd.ThemeWhite, 800},
		{"github", gmd.ThemeGitHub, 800},
		{"vscode", gmd.ThemeVSCode, 800},
		{"narrow", gmd.ThemeWhite, 420},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := filepath.Join("..", "output", "flowcharts", tc.name)
			for _, suffix := range []string{".png", ".svg"} {
				if err := cli.Run([]string{"-in", "flowchart_cases.md", "-theme", tc.theme, "-width", strconv.Itoa(tc.width), "-out", base + suffix}); err != nil {
					t.Fatal(err)
				}
			}
			f, err := os.Open(base + ".png")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			img, err := png.Decode(f)
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(base + ".svg")
			if err != nil {
				t.Fatal(err)
			}
			var svg struct {
				Width    int `xml:"width,attr"`
				Height   int `xml:"height,attr"`
				Polygons []struct {
					Points string `xml:"points,attr"`
				} `xml:"polygon"`
			}
			if err := xml.Unmarshal(data, &svg); err != nil {
				t.Fatal(err)
			}
			if svg.Width != tc.width || img.Bounds().Dx() != svg.Width || img.Bounds().Dy() != svg.Height {
				t.Fatalf("PNG %v, SVG %dx%d", img.Bounds(), svg.Width, svg.Height)
			}
			if bytes.Contains(data, []byte("<image")) || bytes.Contains(data, []byte("MERMAID")) || bytes.Contains(data, []byte("FLOWCHART")) {
				t.Fatal("expected vector diagrams without code fallback")
			}
			// Each directed edge has one triangular head. The first link is undirected.
			// 每条有向边对应一个三角箭头，首图的第一条连线无方向。
			heads := 0
			for _, p := range svg.Polygons {
				points := strings.Fields(p.Points)
				if len(points) == 3 {
					heads++
				}
				for _, pair := range points {
					var x, y float64
					if _, err := fmt.Sscanf(pair, "%f,%f", &x, &y); err != nil {
						t.Fatal(err)
					}
					if !(x >= 0 && x <= float64(svg.Width) && y >= 0 && y <= float64(svg.Height)) {
						t.Fatalf("point %s outside %dx%d", pair, svg.Width, svg.Height)
					}
				}
			}
			if want := 2 + 7 + 4 + 2 + 4 + 5; heads != want {
				t.Errorf("got %d arrowheads, want %d", heads, want)
			}
		})
	}
}
