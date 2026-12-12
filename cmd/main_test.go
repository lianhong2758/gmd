package main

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
	"golang.org/x/image/font/gofont/goregular"
)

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
		err := run([]string{"-in", input, "-out", output, "-theme", name, "-width", "560", "-font", font, "-font-index", "0", "-mono-font", font, "-mono-font-index", "0"})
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
	if run([]string{"-h"}) != flag.ErrHelp {
		t.Error("help")
	}
	for _, args := range [][]string{{"-theme", "missing"}, {"-in", input + ".missing"}, {"-font", font + ".missing"}, {"-out", filepath.Join(dir, "out.invalid")}} {
		if run(args) == nil {
			t.Fatal("accepted", args)
		}
	}
}

// TestRenderBuiltinThemes 使用同一份内置 Markdown，将所有预设的示例图保留在项目的 output/themes 下。
func TestRenderBuiltinThemes(t *testing.T) {
	for _, name := range gmd.ThemeNames() {
		t.Run(name, func(t *testing.T) {
			output := filepath.Join("..", "output", "themes", name+".png")
			if err := run([]string{"-theme", name, "-out", output}); err != nil {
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
