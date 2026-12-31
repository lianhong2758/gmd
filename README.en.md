# gmd · Markdown → PNG / SVG

[简体中文](README.md) | **English**

Render Markdown to PNG or SVG in pure Go, without a browser or TeX. Supports Chinese text, images, tables, syntax highlighting, LaTeX math and experimental Mermaid diagrams.

[Reference](docs/guide.en.md) · [Sample report](example/report.md) · [Flowcharts](example/flowchart_cases.md) · [More diagrams](example/mermaid_extended.md) · [Third-party notices](THIRD_PARTY_LICENSES.md)

## Quick start

Run these commands from the repository root with Go 1.27.3 or later.

```sh
go run ./cmd -in example/report.md -out output/report.png
go run ./cmd -in example/report.md -out output/report.svg -theme github -width 850
```

Choose `white` (default), `github`, `vscode` or a [custom theme](example/ocean.json) with `-theme`. The CLI looks for Chinese fonts on Windows. On other systems, supply a font file with `-font`.

## Markdown syntax support

**√ Supported　× Unsupported** in static PNG / SVG output with CLI defaults. ↵ marks a line break and ␠ a space. Mermaid support is experimental and covers a subset of its syntax.

<details open>
<summary><strong>Blocks and text styles</strong></summary>

| Support | Syntax | Example |
| :---: | --- | --- |
| √ | Headings 1–6 | ` # H1 … ###### H6 ` |
| √ | Setext headings | ` Title ↵ === / --- ` |
| √ | Paragraphs | ` A ↵ ↵ B ` |
| √ | Soft break (space) | ` A ↵ B ` |
| √ | Hard break (two trailing spaces or backslash) | ` A␠␠↵ B ` |
| √ | Horizontal rules | ` --- / *** / ___ ` |
| √ | Block quotes and nested quotes | ` > A / >> B ` |
| √ | Bold | ` **bold** / __bold__ ` |
| √ | Italic | ` *text* / _text_ ` |
| √ | Bold italic | ` ***text*** ` |
| √ | Strikethrough | ` ~~text~~ ` |
| √ | Escaped punctuation | ` \*text\* ` |
| √ | Character references | ` &amp; / &#169; ` |
| √ | Unicode emoji (font required) | ` 😀 ` |
| √ | Emoji shortcodes | ` :smile: ` |
| √ | Marked text | ` ==text== ` |
| √ | Underline | ` ++text++ ` |
| × | Underline | ` <u>text</u> ` |
| √ | Superscript and subscript outside math | ` x^2^ / H~2~O ` |
| × | Keyboard keys | ` <kbd>Ctrl</kbd> ` |

[Inline examples](example/inline.md) · Use double tildes for strikethrough. Scripts cannot contain spaces. Emoji require a matching font.

</details>

<details>
<summary><strong>Lists, tables and code</strong></summary>

| Support | Syntax | Example |
| :---: | --- | --- |
| √ | Bullet lists | ` - item / * item / + item ` |
| √ | Ordered lists and start numbers | ` 3. item / 3) item ` |
| √ | Nested lists | ` - A ↵ ␠␠- B ` |
| √ | Static task lists | ` - [ ] todo / - [x] done ` |
| × | Interactive checkboxes | ` - [ ] todo ` |
| √ | Definition lists | ` Term ↵ : Description ` |
| √ | GFM tables | ` \| A \| B \| ↵ \| --- \| --- \| ` |
| √ | Column alignment | ` :--- / :---: / ---: ` |
| × | Merged cells | ` colspan / rowspan ` |
| × | HTML line breaks in cells | ` <br> ` |
| √ | Inline code | ```` `code` ```` |
| √ | Indented code | ` ␠␠␠␠code ` |
| √ | Fenced code | ```` ``` / ~~~ ```` |
| √ | Syntax highlighting | ```` ```go / ```python ```` |
| √ | Line numbers and highlighted lines | ` go {2,5-6} showLineNumbers ` |

</details>

<details>
<summary><strong>Links, images and footnotes</strong></summary>

| Support | Syntax | Example |
| :---: | --- | --- |
| √ | Inline links | ` [gmd](https://example.org) ` |
| √ | Reference links | ` [gmd][id] ↵ ↵ [id]: https://example.org ` |
| √ | Autolinks and email | ` https://example.org / <a@example.org> ` |
| × | Clickable links and anchors | ` [Top](#top) ` |
| √ | Inline images | ` ![alt](image.png) ` |
| √ | Reference images | ` ![alt][id] ↵ ↵ [id]: image.png ` |
| √ | Local images | ` PNG / JPEG / GIF (frame 1) / WebP ` |
| √ | SVG code fence | ` svg ` · ` gmd.SVGFence{} ` |
| √ | SVG images | ` ![Build](release.svg =320x) ` |
| √ | Remote images (library requires a loader) | ` ![alt](https://example.org/a.png) ` |
| √ | Data URLs | ` ![alt](data:image/png;base64,...) ` |
| √ | [Image size attributes](example/image_alerts.md) | ` ![alt](a.png =200x100) ` |
| × | Animated images | ` GIF animation ` |
| √ | Footnote references and definitions | ` A[^1] ↵ ↵ [^1]: Note ` |
| × | Footnote backlinks | ` ↩ ` |

</details>

<details>
<summary><strong>GitHub alerts, HTML and other extensions</strong></summary>

| Support | Syntax | Example |
| :---: | --- | --- |
| √ | Top-level alerts | ` > [!NOTE] ↵ > Text ` |
| √ | Top-level tips and important notes | ` > [!TIP] / > [!IMPORTANT] ` |
| √ | Top-level warnings and cautions | ` > [!WARNING] / > [!CAUTION] ` |
| √ | [Nested alert styling](example/image_alerts.md) | ` >> [!NOTE] ` |
| × | Interactive disclosure | ` <details> / <summary> ` |
| × | Raw HTML layout and CSS | ` <div style="..."> ` |
| × | Generated table of contents | ` [TOC] ` |
| × | Custom heading IDs | ` ## Title {#id} ` |
| × | Document front matter | ` --- ↵ title: Demo ↵ --- ` |
| × | Wiki links and embeds | ` [[Page]] / ![[Page]] ` |
| × | Mention and issue resolution | ` @user / #123 ` |
| × | Bibliography citations | ` [@key] ` |
| × | Custom containers | ` ::: warning ` |

</details>

<details>
<summary><strong>Math and diagrams (enabled in the CLI)</strong></summary>

| Support | Syntax | Example |
| :---: | --- | --- |
| √ | Inline math | ` $x^2$ / \(x^2\) ` |
| √ | Display math | ` $$x^2$$ / \[x^2\] ` |
| √ | Math fences | ```` ```math / ```latex ```` |
| √ | Fractions, roots and scripts | ` \frac{a}{b} / \sqrt{x} / x_i^2 ` |
| √ | Sums, integrals and matrices | ` \sum / \int / \begin{matrix} ` |
| × | Packages and custom macros | ` \usepackage / \newcommand ` |
| √ | [Custom containers](docs/guide.container.md) · [Examples](example/container.md) | ` ::: card / grid / row / stat ` |
| √ | [ECharts static charts](docs/guide.echarts.md) · [Examples](example/echarts.md) | ` echarts ` JSON option |
| √ | Mermaid flowcharts | ` flowchart TD / graph LR ` |
| √ | Sequence diagrams | ` sequenceDiagram ` |
| √ | Class diagrams | ` classDiagram ` |
| √ | State diagrams | ` stateDiagram-v2 ` |
| √ | Gantt charts | ` gantt ` |
| √ | Pie charts | ` pie ` |
| √ | XY bar and line charts | ` xychart / xychart-beta ` |
| √ | Entity relationship diagrams | ` erDiagram ` |
| √ | Mind maps | ` mindmap ` |
| √ | [Sankey, timeline and journey diagrams](example/mermaid_gallery.md) | ` sankey / timeline / journey ` |
| √ | [Kanban, packet and Git graphs](example/mermaid_gallery.md) | ` kanban / packet / gitGraph ` |
| √ | [Quadrant, radar and treemap charts](example/mermaid_gallery.md) | ` quadrantChart / radar / treemap ` |
| × | Other diagram engines (no built-in support) | ` plantuml / dot ` |

</details>

[Lists](example/lists.md) · [Alerts and footnotes](example/alerts_footnotes.md) · [Math](example/sample.md) · [Diagrams](example/diagrams.md)

> [!TIP]
> The CLI enables LaTeX, Mermaid, ECharts and containers by default. In Go, [register the extensions](docs/guide.en.md#extensions-and-math) in `Options.Extensions`.

<details>
<summary>Show Markdown source example</summary>

````markdown
## Release checklist

- [x] Generate **PNG**
- [ ] Check SVG[^1]

> [!NOTE]
> Output width is `850` pixels.

```mermaid
flowchart LR
    A[Read Markdown] --> B[Layout]
    B --> C[PNG]
    B --> D[SVG]
```

[^1]: SVG text is converted to paths.
````

</details>

## Batch render Markdown in Go

Reuse one renderer for two files in `example/` and save the images to `output/batch/`. Save this as `demo/main.go`, adjust the Chinese font path for your system and run `go run ./demo` from the repository root.

```go
package main

import (
    "log"
    "os"

    "github.com/lianhong2758/gmd"
)

func main() {
    font, err := os.ReadFile("C:/Windows/Fonts/msyh.ttc")
    if err != nil {
        log.Fatal(err)
    }
    r, err := gmd.New(gmd.Options{Font: font, BaseDir: "example"})
    if err != nil {
        log.Fatal(err)
    }

    for _, name := range []string{"lists", "alerts_footnotes"} {
        src, err := os.ReadFile("example/" + name + ".md")
        if err != nil {
            log.Print(err)
            continue
        }
        if err := r.RenderToFile(src, "output/batch/"+name+".png"); err != nil {
            log.Printf("%s.md: %v", name, err)
        }
    }
}
```

Change `.png` to `.svg` for vector output.

## Rendering performance

This performance test uses an extremely long markdown file for stress testing, with a peak size of over 200 MB. Under normal low-speed usage, the size is only around 30 MB. The test results are for reference only.

![gmd rendering time, CPU and memory with and without extensions](docs/performance.en.svg)

gmd renders this report from [the stress test](example/render_stress_test.go) using a [custom bar chart](example/performance_test.go) and a Markdown table. Each run measures 100 renders of [stress.md](example/stress.md) after warm-up. Output heights differ, so compare time per megapixel as well as time per render.

<details>
<summary>Regenerate the report</summary>

Run from the repository root. Omit `-update-performance` to write only to `output/`.

```sh
go test -v -count=1 -run '^TestRenderStress$' ./example -update-performance
```

</details>
