package example_test

import (
	"bytes"
	"encoding/xml"
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/internal/cli"
	"golang.org/x/image/font/gofont/goregular"
)

func TestCLIFlowchart(t *testing.T) {
	out := filepath.Join(t.TempDir(), "flow.svg")
	if err := cli.Run([]string{"-in", "flowchart.md", "-out", out}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("<polygon")) || bytes.Contains(data, []byte("MERMAID")) {
		t.Fatal("expected rendered flowcharts")
	}
}

func TestCLI(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "demo.md")
	font := filepath.Join(dir, "font.ttf")
	theme := filepath.Join(dir, "palette.json")
	for path, content := range map[string][]byte{input: []byte("# CLI\n\n```go\nreturn 42\n```"), font: goregular.TTF, theme: []byte(`{"Base":"default","Background":"#abc123"}`)} {
		if err := os.WriteFile(path, content, 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, ext := range []string{".png", ".SVG"} {
		output := filepath.Join(dir, "new", "output"+ext)
		name := "vscode"
		if ext == ".SVG" {
			name = theme
		}
		err := cli.Run([]string{"-in", input, "-out", output, "-theme", name, "-width", "560", "-png-compression", "speed", "-image-scaler", "bilinear", "-font", font, "-font-index", "0", "-mono-font", font, "-mono-font-index", "0"})
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		if ext == ".png" {
			cfg, err := png.DecodeConfig(bytes.NewReader(data))
			if err != nil || cfg.Width != 560 {
				t.Fatal("invalid PNG", err)
			}
		} else {
			var root struct {
				Width int `xml:"width,attr"`
			}
			if xml.Unmarshal(data, &root) != nil || root.Width != 560 || !bytes.Contains(data, []byte("#abc123")) {
				t.Fatal("invalid SVG")
			}
		}
	}
	if cli.Run([]string{"-h"}) != flag.ErrHelp {
		t.Error("help")
	}
	for _, args := range [][]string{{"-png-compression", "bad"}, {"-image-scaler", "bad"}, {"-theme", "missing"}, {"-in", input + ".missing"}, {"-font", font + ".missing"}, {"-out", filepath.Join(dir, "out.invalid")}} {
		if cli.Run(args) == nil {
			t.Fatal("accepted", args)
		}
	}
}

func TestReport(t *testing.T) {
	dir, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	// Run outside the fixture directory so relative images must resolve from report.md.
	// 在示例目录外运行，确保相对图片路径按 report.md 所在目录解析。
	t.Chdir(t.TempDir())
	err = cli.Run([]string{
		"-in", filepath.Join(dir, "report.md"),
		"-theme", filepath.Join(dir, "ocean.json"),
		"-out", "report.svg",
	})
	if err != nil {
		t.Fatal(err)
	}
	svg, err := os.ReadFile("report.svg")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(svg, []byte(`fill="#0e2230"`)) {
		t.Error("missing ocean theme background")
	}
	if !bytes.Contains(svg, []byte("data:image/png;base64,")) {
		t.Error("signal.png was not embedded")
	}
}

// TestRenderBuiltinThemes saves a PNG of the same sample for each preset in output/themes.
//
// 用同一份内置 Markdown 为每个预设生成 PNG，保存到项目的 output/themes 目录。
func TestRenderBuiltinThemes(t *testing.T) {
	for _, name := range gmd.ThemeNames() {
		t.Run(name, func(t *testing.T) {
			output := filepath.Join("..", "output", "themes", name+".png")
			if err := cli.Run([]string{"-theme", name, "-out", output}); err != nil {
				t.Fatal(err)
			}

			file, err := os.Open(output)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			img, err := png.Decode(file)
			if err != nil {
				t.Fatal(err)
			}
			theme, err := gmd.Preset(name)
			if err != nil {
				t.Fatal(err)
			}
			r, g, b, _ := img.At(0, 0).RGBA()
			if got := fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8); got != theme.Background {
				t.Errorf("background = %s, want %s", got, theme.Background)
			}
		})
	}
}
