package example_test

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/container"
	"github.com/lianhong2758/gmd/extension/echarts"
	"github.com/lianhong2758/gmd/extension/latex"
	"github.com/lianhong2758/gmd/extension/mermaid"
)

type testPanel struct{}

func (testPanel) Name() string         { return "testpanel" }
func (testPanel) Containers() []string { return []string{"panel"} }
func (testPanel) LayoutContainer(c *gmd.ContainerContext, n gmd.ContainerNode) (*gmd.Block, error) {
	if n.Title != "Sample title" || n.Attrs["tag"] != "a b" || n.Attrs["id"] != "x" || n.Attrs["enabled"] != "true" {
		return nil, fmt.Errorf("unexpected header: %+v", n)
	}
	child, ok := c.Child(0)
	if !ok || child.Name != "card" || c.ChildCount() != 2 {
		return nil, fmt.Errorf("unexpected children")
	}
	if _, err := c.LayoutChild(-1, 100); err == nil {
		return nil, fmt.Errorf("invalid index accepted")
	}
	c.Theme.Text = "#116699"
	body, err := c.LayoutChildren(c.Width - 32)
	if err != nil {
		return nil, err
	}
	out := c.NewBlock(c.Width, body.Height+32)
	out.DrawRect(gmd.Rect{Width: c.Width, Height: out.Height, Color: "#123abc"})
	out.Place(*body, 16, 16)
	return out, nil
}

func containerSVG(t *testing.T, r *gmd.Renderer, src string) string {
	t.Helper()
	d, e := r.Layout([]byte(src))
	if e != nil {
		t.Fatal(e)
	}
	var b bytes.Buffer
	if e = d.WriteSVG(&b); e != nil {
		t.Fatal(e)
	}
	return b.String()
}

func TestContainerSyntax(t *testing.T) {
	r, err := gmd.New(gmd.Options{Strict: true, Extensions: []gmd.Extension{container.New(), testPanel{}}})
	if err != nil {
		t.Fatal(err)
	}
	src := `::::panel Sample title {tag='a b', id = "x" enabled}
::: card {background="#ffeedd" shadow}
**Bold**

~~~text
::: 
~~~
:::
Paragraph
::::
After
`
	svg := containerSVG(t, r, strings.ReplaceAll(src, "\n", "\r\n"))
	for _, token := range []string{"#123abc", "#ffeedd", "Bold", ":::", "Paragraph", "After", "#116699"} {
		if !strings.Contains(svg, token) {
			t.Errorf("missing %q", token)
		}
	}
	if strings.Contains(svg, "Sample title") || strings.Contains(svg, "::::") {
		t.Error("unparsed marker")
	}
	for _, src := range []string{
		":::card\nNot closed\n\n# After",
		":::unknown\nAfter\n:::",
		":::card\nAfter\n::::",
		"~~~text\n::: card\nAfter\n:::\n~~~",
	} {
		svg := containerSVG(t, r, src)
		if !strings.Contains(svg, ":::") || !strings.Contains(svg, "After") {
			t.Errorf("lost literal %q", src)
		}
	}
	for _, attrs := range []string{"padding=-1", "padding=NaN", "align=bad", "gap=1 gap=2", "width=0%", "fontSize=1", "bad=1", "background='no", "border=#123", "columns=0"} {
		if _, e := r.Layout([]byte("::: card {" + attrs + "}\nBody\n:::")); e == nil {
			t.Errorf("accepted %s", attrs)
		}
	}
	if _, e := gmd.New(gmd.Options{Extensions: []gmd.Extension{container.New(), container.New()}}); e == nil {
		t.Error("duplicate registration accepted")
	}
}

func TestContainerGallery(t *testing.T) {
	src, err := os.ReadFile("container.md")
	if err != nil {
		t.Fatal(err)
	}
	src = bytes.Map(func(r rune) rune {
		if r > 127 {
			return 'X'
		}
		return r
	}, src)
	for _, w := range []int{420, 1100} {
		r, err := gmd.New(gmd.Options{Width: w, Strict: true, Extensions: []gmd.Extension{container.New(), latex.New(), mermaid.New(), echarts.New()}})
		if err != nil {
			t.Fatal(err)
		}
		svg := containerSVG(t, r, string(src))
		if strings.Contains(svg, ":::") || strings.Contains(svg, "<image") {
			t.Fatal("expected vector containers")
		}
		for _, token := range []string{"24.3%", "72.0%", "Collect", "#194981", "#07877e", "API"} {
			if !strings.Contains(svg, token) {
				t.Errorf("missing %s", token)
			}
		}
		d, e := r.Layout(src)
		if e != nil {
			t.Fatal(e)
		}
		checkPNG(t, d, 0)
	}
}

func TestContainerNested(t *testing.T) {
	r, err := gmd.New(gmd.Options{Width: 880, Strict: true, Extensions: []gmd.Extension{container.New()}})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{
		"> ::: card\n> Inside\n> :::",
		"- ::: card\n  Inside\n  :::",
		"::: card\n::: card\nInside\n:::\n:::",
		"::: card\n- Inside\n- Item\n:::",
	} {
		svg := containerSVG(t, r, src)
		if strings.Contains(svg, ":::") || !strings.Contains(svg, "Inside") {
			t.Errorf("bad nesting: %s", src)
		}
	}
	for _, kind := range []string{"masonry", "grid", "row", "flex", "stack", "timeline"} {
		svg := containerSVG(t, r, ":::: "+kind+"\n::: box\nFirst\n:::\n::: card\nSecond\n:::\n::::")
		if strings.Contains(svg, ":::") || !strings.Contains(svg, "First") || !strings.Contains(svg, "Second") {
			t.Errorf("bad layout: %s", kind)
		}
	}
	d, err := r.Layout([]byte("::: card {background=#dceeff}\n" + strings.Repeat("**Text** and more\n\n", 135) + ":::"))
	if err != nil {
		t.Fatal(err)
	}
	checkPNG(t, d, 0)
}

func TestContainerCompact(t *testing.T) {
	r, e := gmd.New(gmd.Options{Strict: true, Extensions: []gmd.Extension{container.New()}})
	if e != nil {
		t.Fatal(e)
	}
	src := ":::: grid {columns=3}\n:::stat\nCPU\n32.6%\n:::\n:::progress Upload {value=50%} :::\n:::badge Ready :::\n::::"
	svg := containerSVG(t, r, src)
	for _, token := range []string{"CPU", "32.6%", "50.0%", "Ready"} {
		if !strings.Contains(svg, token) {
			t.Errorf("missing %q", token)
		}
	}
	if strings.Contains(svg, ":::") {
		t.Fatal("unparsed shorthand")
	}
}

func TestContainerFallback(t *testing.T) {
	var warnings []error
	r, e := gmd.New(gmd.Options{Warn: func(e error) { warnings = append(warnings, e) }, Extensions: []gmd.Extension{container.New()}})
	if e != nil {
		t.Fatal(e)
	}
	svg := containerSVG(t, r, "Before\n\n:::card {padding=-2}\nContent\n:::\nAfter")
	if len(warnings) != 1 || !strings.Contains(warnings[0].Error(), "line 3") || !strings.Contains(svg, "Content") || !strings.Contains(svg, "After") {
		t.Fatalf("unexpected fallback: %v", warnings)
	}
}
