package gmd

import (
	"strings"
	"testing"
)

func newMarkdownRenderer(t *testing.T) *Renderer {
	t.Helper()
	r, err := New(Options{Width: 420, Strict: true})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func renderMarkdownText(t *testing.T, r *Renderer, src string) (string, []operation) {
	t.Helper()
	d, err := r.Layout([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	for _, op := range d.ops {
		text.WriteString(op.text)
	}
	return strings.Join(strings.Fields(text.String()), ""), d.ops
}

func TestAlertBlocks(t *testing.T) {
	r := newMarkdownRenderer(t)
	for _, title := range []string{"Note", "Tip", "Important", "Warning", "Caution"} {
		src := "> [!" + title + "]\r\n> **bold** and `code`\r\n>\r\n> - item"
		got, _ := renderMarkdownText(t, r, src)
		if got != title+"boldandcode•item" {
			t.Errorf("%s: %q", title, got)
		}
	}
	for src, want := range map[string]string{
		"> plain":                           "plain",
		"> [!OTHER]\n> body":                "[!OTHER]body",
		"> [!NOTE] inline":                  "[!NOTE]inline",
		"> \\[!NOTE]\n> body":               "[!NOTE]body",
		"> > [!NOTE]\n> > body":             "[!NOTE]body",
		"> [!TIP]\n>\n> first\n>\n> second": "Tipfirstsecond",
		"> [!NOTE]":                         "Note",
	} {
		if got, _ := renderMarkdownText(t, r, src); got != want {
			t.Errorf("%q: got %q, want %q", src, got, want)
		}
	}
}

func TestFootnoteLayout(t *testing.T) {
	r := newMarkdownRenderer(t)
	src := "A[^b] again[^b]\n\n> [!TIP]\n> B[^a]\n\n| H |\n|---|\n| C[^a] |\n\n[^a]: second\n[^unused]: hidden\n[^b]: first\n\n    extra"
	got, ops := renderMarkdownText(t, r, src)
	if want := "A[1]again[1]TipB[2]HC[2][1]firstextra[2]second"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	var body operation
	for _, op := range ops {
		switch op.text {
		case "A":
			body = op
		case "[1]":
			if op.y >= body.y || op.face.size >= body.face.size {
				t.Error("reference must be raised and smaller")
			}
			return
		}
	}
	t.Fatal("missing reference")
}

func TestFootnoteLiterals(t *testing.T) {
	r := newMarkdownRenderer(t)
	got, _ := renderMarkdownText(t, r, "missing[^unknown] and `[^code]`\n\n[^code]: hidden")
	if got != "missing[^unknown]and[^code]" {
		t.Fatal(got)
	}
}

func TestDefinitionList(t *testing.T) {
	r := newMarkdownRenderer(t)
	src := "Alpha\nAlias\n: first\n: second\n\nBeta\n: third\n\n    extra\n\n    - nested"
	got, ops := renderMarkdownText(t, r, src)
	if got != "AlphaAliasfirstsecondBetathirdextra•nested" {
		t.Fatal(got)
	}
	for _, op := range ops {
		switch op.text {
		case "Alpha", "Alias", "Beta":
			if !op.bold || op.x != r.theme.Padding {
				t.Errorf("term %q at %v, bold %v", op.text, op.x, op.bold)
			}
		case "first", "second", "third", "extra":
			if op.x != r.theme.Padding+r.theme.ListIndent {
				t.Errorf("definition %q at %v", op.text, op.x)
			}
		}
	}
}

func TestVectorTasks(t *testing.T) {
	r := newMarkdownRenderer(t)
	src := "- [x] done\n- [ ] pending\n  - [X] nested\n- plain\n\n3. [ ] ordered\n\n4. [x] complete\n\n`[x]`"
	got, ops := renderMarkdownText(t, r, src)
	if got != "donependingnested•plain3.ordered4.complete[x]" {
		t.Fatal(got)
	}
	var checks, empty int
	for _, op := range ops {
		if len(op.points) > 0 {
			checks++
		}
		if op.radius > 0 && op.ink == r.theme.MutedText {
			empty++
		}
		if (op.text == "done" || op.text == "pending" || op.text == "plain") && op.x != r.theme.Padding+r.theme.ListIndent {
			t.Errorf("misaligned label %q at %v", op.text, op.x)
		}
	}
	if checks != 3 || empty != 2 {
		t.Errorf("got %d checks and %d empty boxes", checks, empty)
	}
}
