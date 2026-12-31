# gmd reference

[Home](../README.en.md)

## Command line

Use Go 1.27.3 or later. Run these commands from the repository root:

```powershell
go run ./cmd
go run ./cmd -in example/report.md -width 850 -theme github -out output/report.png
go run ./cmd -in example/report.md -width 850 -theme example/ocean.json -out output/report.svg
```

The first command renders the [embedded sample](../example/sample.md) to `output/markdown.png`. The other two render the [waveform example](../example/report.md), which includes a local image, a table, highlighted Python code, and a matrix. The CLI creates output directories as needed. To build a Windows executable, run `go build -o output/gmd.exe ./cmd`.

**Chinese fonts:** Both samples contain Chinese text. On Windows, the CLI looks for Microsoft YaHei and then SimSun. On other platforms, pass `-font` with the path to a font that covers Chinese characters. The Go library defaults to Go Regular and does not search system fonts. Supply the font file bytes through `Options.Font`.

| Flag | Default | Description |
| --- | --- | --- |
| `-in` | Embedded sample | UTF-8 Markdown file. Relative image paths resolve from the input file's directory. |
| `-out` | `output/markdown.png` | Use `.svg` for vector output, or `.png` or no extension for a bitmap. |
| `-width` | `1200` | Page width in pixels, including left and right padding. Height is automatic. |
| `-png-compression` | `default` | PNG compression: `default`, `speed`, `best`, or `none` |
| `-image-scaler` | `catmullrom` | Image scaling in bitmaps: `catmullrom` or `bilinear` |
| `-theme` | `white` | Built-in name or path to a `.json` file. Relative paths resolve from the working directory. |
| `-font` / `-mono-font` | Automatic / Go Mono | Body and code font files. Supported formats: TTF, OTF, TTC, OTC. |
| `-font-index` / `-mono-font-index` | `0` / `0` | Zero-based indices of the body and code fonts in their respective collections. |

## Themes and JSON

The three built-in themes are `white` (pure white with neutral grays), `github` (GitHub dark Markdown), and `vscode` (VS Code Dark+). To customize a theme, choose a `Base` and specify only the fields you want to change. This excerpt comes from [example/ocean.json](../example/ocean.json):

```json
{
  "Base": "github",
  "Page": {"Background": "#0e2230", "Padding": 40},
  "Typography": {"Link": "#70ecce"},
  "Code": {"Highlight": "github-dark"}
}
```

- Pass `-theme example/ocean.json` on the command line. In Go, use `gmd.LoadTheme(path)` for a file or `gmd.ParseTheme(data)` for JSON bytes.
- Settings apply in this order: `Base` (default `white`), legacy flat fields, then grouped fields. JSON key order does not matter. The five [groups](../theme/sections.go) are `Page`, `Typography`, `Quote`, `Code`, and `Table`. Unknown fields return an error.
- Use `#RRGGBB` for colors, pixels for dimensions, and multipliers for line heights and heading sizes. `Code.Highlight` accepts a Chroma style, the bundled `vscode-dark-plus` palette, or `none` to disable highlighting. `Code.Fill` controls the code block background independently.

## Reuse a layout in Go


- **Bitmap options:** `Options.PNGCompression` accepts `png.DefaultCompression` (default), `png.BestSpeed`, `png.BestCompression`, or `png.NoCompression`. `Options.ImageScaler` selects `draw.CatmullRom` (default) or `draw.BiLinear`. Neither option changes SVG output.
- **PNG memory use**: `WritePNG` and PNG file export reuse canvas and encoder buffers. Regular canvases reserve up to 25% extra capacity when growing, capped at 32 MiB per pooled pixel buffer. Pages requiring more than 32 MiB of RGBA pixels are drawn in strips and encoded as one PNG. Each strip targets 8 MiB and at most 2048 rows, plus 128 guard rows on either side. This excludes layout, source images and scaling scratch space. `Render()` and `Document.Image()` still return independent full bitmaps.
- **One output:** `r.RenderToFile(src, path)` creates parent directories and writes to a temporary file before replacing the destination. Use `r.Render(src)` for an in-memory bitmap.
- **Multiple outputs:** `doc.Size()` returns the page dimensions. Each call to `doc.Image()` creates a fresh bitmap. Writing the document again does not reparse Markdown or reload images. The caller closes the files.
- **Custom canvas:** `doc.Draw(c)` calls `DrawRect`, `DrawText`, or `DrawImage` on a [Canvas](../canvas.go) in paint order. The origin is the top left; the Y coordinate of text is its baseline. To draw into an existing `*image.RGBA`, wrap it with `gmd.NewRasterCanvas(dst)` and call `Close()` after drawing to release the caches.

## Extensions and math

**Go migration** — Register `latex.New()` in `Options.Extensions` to enable [math](../extension/latex/). Without it, delimiters follow ordinary Markdown rules and `math` and `latex` fences remain code blocks. The CLI enables LaTeX, Mermaid, ECharts and containers. Each extension can be used independently.

| Optional interface | Syntax | Rendering method |
| --- | --- | --- |
| [FenceExtension](../extension.go) | `Languages()` lists fence names | `Render` |
| [InlineExtension](../extension_syntax.go) | `Delimiters()` lists single-line pairs | `RenderInline` |
| [BlockExtension](../extension_syntax.go) | `BlockDelimiters()` lists display pairs | `RenderBlock` |

Custom extensions now need a non-empty `Name() string`, for example `func (Chart) Name() string { return "chart" }`, and at least one interface from the table. Fence names are case-insensitive. Use `DirectedExtension` to share a fence by opening keyword. Delimiters start with ASCII punctuation. Longer openers take priority. Inline guards `CanOpen` and `CanClose` borrow read-only byte slices and abandon the opener on false. Rejecting a candidate with `Accept` continues the search. Duplicate openers, exclusive fence names or shared keywords cause `gmd.New` to fail. Rendering errors trigger `Warn` and source fallback unless `Strict` requests a layout error.

`ctx.FontSize` follows heading and table sizing. Use `ctx.TextBox` for measured text, `ctx.NewBlock` for local drawings, and `Place` and `Scale` for composition. The inline `Baseline` is measured from the top. Descent equals `Height - Baseline`. Tables reuse measured results. Support concurrent calls and use each context only during its own render. See the [LaTeX implementation](../extension/latex/latex.go).

### SVG images

`![Status](release.svg =320x)` uses the core image loader without extensions. Local files, Base64 and percent-encoded SVG data URLs work by default. HTTP(S) requires `gmd.LoadImage`. PNG rasterizes at the target size and SVG embeds a reserialized vector image. Use static SVG. Text depends on installed fonts. External and nested images inside SVG are disabled. The input limit is 16 MiB, with a 24 megapixel limit for intrinsic and raster dimensions.

### Custom containers

The CLI supports `:::` blocks for cards, grids, columns, badges and more. Import `github.com/lianhong2758/gmd/extension/container` and register `container.New()` in `Options.Extensions` for Go. Nested Markdown uses the same renderer. See the [examples](../example/container.md) and [syntax and extension API in Chinese](guide.container.md).

### ECharts

Use an `echarts` fence with a JSON option object. The CLI includes this extension. In Go, import `github.com/lianhong2758/gmd/extension/echarts` and add `echarts.New()` to `Options.Extensions`. Static bar, line, scatter, pie, radar, gauge and heatmap charts are supported with a subset of options. See the [examples](../example/echarts.md) and [compatibility table in Chinese](guide.echarts.md).

### Mermaid diagrams (experimental)

The CLI enables the [Mermaid extension](../extension/mermaid/) by default. See the [six basic diagrams](../example/diagrams.md) and [extended examples](../example/mermaid_extended.md) for all nine types. Replace the three previous extension imports and registrations with a single `mermaid.New()`. In Go, register extensions per renderer. Unregistered fences remain code blocks. Extension packages do not guarantee syntax compatibility or rendering accuracy.

```go
import (
    "github.com/lianhong2758/gmd"
    "github.com/lianhong2758/gmd/extension/latex"
    "github.com/lianhong2758/gmd/extension/mermaid"
)

func newRenderer() (*gmd.Renderer, error) {
    return gmd.New(gmd.Options{
        Extensions: []gmd.Extension{latex.New(), mermaid.New()},
    })
}
```

````markdown
```mermaid
flowchart TD
    A([Start]) --> B{Ready?}
    B -->|Yes| C[Run]
    B -.->|No| A
```
````

```sh
go run ./cmd -in example/diagrams.md -out output/diagrams.svg
```

- Start a `mermaid` or `flowchart` fence with `flowchart` or `graph` and a direction (`TD`, `TB`, `BT`, `LR`, `RL`). Use `A[x]`, `A(x)`, `A([x])`, `A{x}`, or `A((x))` for nodes. Edges support `-->`, `---`, `-.->`, labels and chains. Put `%%` comments on their own lines.
- Customize spacing, font size and line width with `mermaid.New(mermaid.Options{NodeGap: 36, RankGap: 56, FontSize: 18, LineWidth: 2})`. Diagrams inherit fonts and colors, center automatically and shrink to fit. Each diagram allows up to 64 KiB, 256 nodes and 512 edges. Complex loops may overlap. Nested `subgraph` blocks support local `direction` settings. Flowchart directions are case insensitive. Use `A & B --> C`, `==>`, `<-->`, `-- yes -->`, quoted labels containing semicolons, and `<br/>` for line breaks.
- Custom extensions can call `diagram, err := mermaid.Parse(src)` on unfenced source. After checking the error, use `diagram.Render(ctx, mermaid.Options{})` inside an active extension context. Parsed diagrams support concurrent reuse with independent contexts. Use `errors.As` to extract `*mermaid.SyntaxError` for one-based source lines and statement columns counted in Unicode code points.
- Shapes include `A[(Database)]`, `B[[Procedure]]`, `C{{Hexagon}}`, `D[/Input/]`, `E>Flag]` and `F@{shape: cyl, label: "Store"}`. Five built-in symbols accept the `fa:fa-` prefix followed by `user`, `database`, `server`, `check` or `times` at the start of a label.
- `style`, `classDef`, `class` and `:::` support fill, stroke, color and stroke-width. Use `linkStyle` after declaring edges. Colors accept short or full hex and selected names.
- `xychart` and `xychart-beta` support horizontal orientation, titles, categorical or numeric X axes, numeric Y axes and mixed bar and line series. Use up to 16 equal-length series with up to 256 points each.
- `erDiagram` supports aliases, attributes, PK/FK/UK, comments and relationships such as `USER ||--o{ ORDER : places`. `mindmap` draws an indented single-root tree.
- The [gallery](../example/mermaid_gallery.md) demonstrates timeline, journey, kanban, packet, quadrant, radar, treemap, Git and Sankey diagrams. See the [support matrix](guide.mermaid.md) for limits.
- Name a series with `bar "Name" [1, 2]` or `line "Name" [1, 2]` for a legend. Indented YAML supports `showLegend`, `showDataLabel` and `showDataLabelOutsideBar` under `config.xyChart`, plus `config.themeVariables.xyChart.plotColorPalette`.
- Other front matter settings and init directives are skipped. Unsupported style properties and unknown shape names trigger `Options.Warn` and allow drawing to continue. Structural errors fall back to code. `Options.Strict` treats warnings as errors. Line-specific diagnostics include the Markdown source position.
- Start a `mermaid` or `sequence` fence with `sequenceDiagram`. Use `participant A as Client`, `autonumber`, `A->>+B: request`, `B-->>-A: reply`, self calls and `Note over A,B: text`. Nest `alt/else`, `loop`, `opt`, `par/and`, `critical/option` and `break` up to 12 levels deep. Close each with `end`. Fragment markers count as events. Limits are 24 participants and 256 events.
- Start a `mermaid` or `gantt` fence with `gantt`. Use `title`, `section`, `YYYY-MM-DD` dates, day or week durations, `done`, `active`, `crit` and milestones of zero or positive duration. The diamond marks the midpoint. Dependent tasks start at the end of the milestone. For example, use `Build :active, dev, 2026-12-01, 1w` followed by `Ship :milestone, after dev, 0d`. Each task needs a start date or an `after` dependency. End dates are exclusive and weekends count. Limit of 256 tasks.
- Start class diagrams with `classDiagram`. Class blocks, inline members such as `Order : +submit()`, inheritance, realization, composition, aggregation, association, dependency and relation labels are supported. Multiplicities share the relationship label. Namespaces are unsupported.
- Start state diagrams with `stateDiagram-v2` or `stateDiagram`. Use `[*]` for initial and final states, `state "Waiting" as Pending` for aliases, `Pending --> Paid : success` for transitions and `direction LR` for orientation. Composite states are unsupported.
- Start a pie chart with `pie showData title Orders` and add up to 64 positive values such as `"Completed" : 42` on separate lines. The title and `showData` are optional. Percentages below 10% appear only in the legend.
- Run `go test -count=1 -run '^TestRenderDiagrams$' ./example` to generate PNG and SVG files in `output/diagrams/` for all three themes.
- PNG and SVG draw polygons natively. Custom canvases can implement [PolygonCanvas](../polygon.go) or receive polygon bitmaps through `DrawImage`.

## Rendering behavior and limits

| Content | Behavior |
| --- | --- |
| Images | PNG, JPEG, the first frame of a GIF, WebP and SVG. Standalone images are centered. Oversized images scale down proportionally; smaller images keep their original size by default. |
| [Image sizing](../example/image_alerts.md) | `![alt](a.png =200x100)` sets both dimensions in pixels and may stretch the image. Use `=200x`, `=x100` or `=50%` for proportional sizing by width, height or percentage of available width. Use positive integers. Oversized images scale down to fit. |
| GFM tables | Left, center, and right alignment with wrapping inside cells. No merged cells. |
| [Definition lists](../example/lists.md) | Put the term on its own line and start each definition with `: ` on the following lines. Terms are bold. Indented definitions can contain multiple paragraphs. |
| [Task lists](../example/lists.md) | `- [ ]`, `- [x]` and `- [X]` render as static vector checkboxes. Nested tasks are supported and ordered tasks retain their numbers. |
| [GitHub Alerts](../example/alerts_footnotes.md) | Put `> [!NOTE]` alone on the first line of a quote and follow it with quoted content. Supports NOTE, TIP, IMPORTANT, WARNING and CAUTION. Alerts can nest inside quotes and lists, e.g. `>> [!NOTE]`. |
| [Footnotes](../example/alerts_footnotes.md) | Reference `[^id]` and define `[^id]: text`. Notes appear at the end in order of first use. Repeated references share a number. PNG and SVG omit backlinks. |
| Code | The fence language selects the lexer. The renderer tokenizes the whole block before wrapping lines. Missing or unknown languages fall back to plain monospace text. |
| Math | Use `$...$` or `\(...\)` inline and `$$...$$`, `\[...\]`, or `math` or `latex` fences for display math. untie uses the bundled DejaVu Math TeX Gyre font for fractions, roots, conditional probability, matrices and more. Formulas are limited to 4096 characters. External TeX packages are not loaded. |
| SVG | Glyphs become reusable paths and bitmaps are embedded as PNGs. Viewers do not need the original fonts, but the text cannot be selected or copied directly. |

**Resource access:** Use the CLI only with trusted documents. It accepts local files, Base64 data, and HTTP(S) images. The library makes no HTTP requests by default, but `BaseDir` does not restrict file access. Provide a restricted `Options.ImageLoader` for untrusted input. The default loaders limit each image to 16 MiB and 24 million pixels. Pages are limited to 16,384 pixels wide, 32,767 pixels high, and 48 million pixels in total.

**Errors:** By default, missing images show their alt text, missing glyphs become question marks, and invalid formulas show their source. Set `Options.Warn` to collect warnings or `Strict: true` to fail layout on these errors.

Run `go test -count=1 -run '^TestRenderFlowcharts$' ./example` to export [six flowchart cases](../example/flowchart_cases.md) to `output/flowcharts/` as PNG and SVG for all three themes and a 420-pixel narrow page.

## Tests and sample images

```powershell
go test -count=1 ./...
go vet ./...
go test -count=1 -run TestRenderBuiltinThemes ./example
go test -v -count=1 -run '^TestRenderStress$' ./example
```

[Rendering tests](../example/render_test.go) call the Go library directly and draw PNG and SVG from the same layout. The third command writes previews of all three themes to `output/themes/`. The CLI lives in [cmd/main.go](../cmd/main.go).

The [stress test](../example/render_stress_test.go) renders the same [Markdown](../example/stress.md) with extensions disabled and with both LaTeX and Mermaid enabled. It covers math and six diagram types. Each configuration uses the default theme at 1200 pixels, warms up once, then times 100 layouts and bitmap draws, excluding encoding and file output. Logs compare elapsed time, time per megapixel, allocations, GC cycles and process CPU usage (Windows and Unix, 100% per core). Each case samples Go heap usage and, on Windows, the process working set after warm-up. Logs report per-case peaks and relative changes. Sampling every 2 ms may miss brief spikes. With extensions disabled, fences render as code, changing the page height and drawing workload. Use `-short` to skip this test.

The [report renderer](../example/performance_test.go) writes `output/performance.svg` and `output/performance.en.svg` after timing ends. Append `-update-performance` to the stress test command to copy the reports to `docs/`. Set `GMD_REPORT_FONT` to a Chinese font file if needed. Without a Chinese font, both output files use English and the Chinese copy in `docs/` stays unchanged.
