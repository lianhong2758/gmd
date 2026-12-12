# gmd · Markdown → PNG / SVG

纯 Go 的 Markdown 排版库和命令行工具。Go 1.24+，不调用浏览器、Node.js、TeX 或外部转换程序。内置纯白、GitHub、VS Code 三种主题；

## 1. 运行

```powershell
go run ./cmd
go run ./cmd -in examples/report.md -width 850 -theme examples/ocean.json -out output/report.png
go run ./cmd -in examples/report.md -width 850 -theme examples/ocean.json -out output/report.svg
go build -o gmd.exe ./cmd
```

`examples/report.md` 包含本地波形图、表格、Python 高亮、行间公式与矩阵。`cmd/sample.md` 是编译进二进制的离线示例。输入使用 UTF-8；相对图片路径按输入文档所在目录解析。输出目录自动创建。

| 参数 | 默认值 | 行为 |
| --- | --- | --- |
| `-in` | 空 | 省略则使用内置示例 |
| `-out` | `output/markdown.png` | `.svg` 选择矢量输出，`.png` 或无扩展名输出 PNG |
| `-width` | `1200` | 总宽度（像素），包含左右内边距 |
| `-font` | 空 | 正文字体文件，Windows 优先尝试微软雅黑、宋体 |
| `-font-index` | `0` | 正文字体集合索引，从 0 开始 |
| `-mono-font` | 空 | 代码字体，默认 Go Mono |
| `-mono-font-index` | `0` | 代码字体集合索引 |
| `-theme` | `white` | `white`、`github`、`vscode` 或 `.json` 文件路径 |

支持 OpenType 可解析的 TTF、OTF、TTC、OTC。Windows CLI 还会尝试系统 Emoji 字体。其他平台渲染中文时请用 `-font` 指定中文字体。字形以单色轮廓绘制，不支持彩色 Emoji、完整连字或复杂文字塑形。

## 2. 作为 Go 库调用

```go
package example

import (
    "io"
    "os"
    "path/filepath"

    "github.com/lianhong2758/gmd"
)

func export(input, fontPath string, pngOut, svgOut io.Writer) error {
    src, err := os.ReadFile(input)
    if err != nil { return err }
    data, err := os.ReadFile(fontPath)
    if err != nil { return err }
    theme, err := gmd.LoadTheme("examples/ocean.json")
    if err != nil { return err }
    r, err := gmd.New(gmd.Options{
        Width: 1000, Theme: &theme, Font: data,
        BaseDir: filepath.Dir(input), Strict: true,
    })
    if err != nil { return err }
    doc, err := r.Layout(src)
    if err != nil { return err }
    if err = doc.WritePNG(pngOut); err != nil { return err }
    return doc.WriteSVG(svgOut)
}
```

- `r.Layout(src)` 返回已完成排版的 `*Document`。用 `doc.Size()` 读取尺寸，`doc.Image()` 取得 `image.Image`，或重复调用 `doc.WritePNG`、`doc.WriteSVG`。无需重新解析、下载图片或计算位置。
- 只输出一次时可直接用 `r.Render(src)`、`r.WritePNG(w, src)`、`r.WriteSVG(w, src)` 或 `r.RenderToFile(src, path)`。库不会关闭调用方的 writer。
- 库默认使用 Go Regular、Go Mono 和 DejaVu Math TeX Gyre，不自动读取系统字体。配置 `Font`、`MonoFont`、`EmojiFont` 字节和各自的 `…Index`。字体数据在渲染器和文档存续期应保持不变。每次布局和输出独立维护字体缓存，不需要 `Clear()`。并发使用时，自定义回调和图片也需保证并发安全。

## 3. 设计与实现顺序

```text
UTF-8 Markdown
  → Goldmark + GFM + 数学节点
  → 块级布局 / 行内测宽 / 单元格与数学盒子
  → Document{width, height, []operation}
      ├─ ggCanvas   → image.Image → PNG
      └─ svgCanvas  → rect / path / use / image → SVG
```

1. **解析与配置**（`renderer.go`、`theme.go`、`fonts.go`）。先验证尺寸、主题与字体索引，再解析 AST。数学分隔符使用独立的 Goldmark 行内解析器，不在源文本上全局替换，因此代码内的 `$`、公式内的下划线不会被错误改写。
2. **基础布局**（`layout.go`、`parse.go`）。`box` 记录宽度、高度、基线和相对坐标指令。父容器通过 `place` 平移合成子盒子。引用、列表递归缩窄内容区，行内按字体实际宽度折行。ASCII 单词尽量不拆开，超长词按字符拆，中文逐字排。每行用最大上伸与下伸计算基线，避免图片和分式压住相邻行。
3. **图片**（`images.go`）。支持相对/绝对文件路径、Base64 图片、可选 HTTP(S)。PNG、JPEG、GIF 首帧、WebP 按原比例缩小，不放大；单独成段的图片居中。资源只在本次布局内缓存，解码前检查文件大小与像素数。
4. **GFM 表格**（`table.go`）。按正文最小宽度和各列偏好宽度分配空间，复用行内排版处理长文本、强调、代码、公式和图片。按每行最高单元格定高，再画表头、交替行底色和边框。支持 `:---`、`:---:`、`---:` 对齐，不支持跨行跨列。
5. **代码高亮**（`code.go`）。按围栏语言用 Chroma 一次性分词，保留多行语境、缩进和空行，再按 token 样式测量。未指定或未知语言用普通等宽字体。制表符展开为四个空格。
6. **数学排版**（`math.go`、`math_boxes.go`、`math_grid.go`）。递归生成有基线的数学盒子。分数、根号、上下标、矩阵的布局在此完成，宽公式等比缩小到当前列。无需外部 TeX 环境。
7. **绘制**（`canvas.go`、`svg.go`）。布局完成后才分配位图。SVG 不把整页包装成 PNG：图形使用矢量矩形，字形按字体和索引去重后用 `path` 与 `use` 复用。这样换机器查看不会因缺字体而重排，代价是文本不能像 `<text>` 那样直接选择。文档中原有的位图嵌入为 PNG 数据，不会引用外部图片地址。

## 4. 数学语法

行内用 `$...$` 或 `\(...\)`，行间用 `$$...$$` 或 `\[...\]`，也接受 `math`、`latex` 围栏。行间公式建议前后各留一空行。含 Markdown 块标记或空行的复杂公式请使用围栏。

```latex
E = mc^2
\frac{-b \pm \sqrt{b^2-4ac}}{2a}
\sum_{i=1}^{n} i = \frac{n(n+1)}{2}
\int_0^1 x^2\,dx = \frac{1}{3}
\begin{pmatrix} a & b \\ c & d \end{pmatrix}
\begin{aligned} x &= a+b \\ y &= a-b \end{aligned}
```

这是 **LaTeX 数学子集**，不是完整 TeX 引擎。支持常用希腊字母、关系符、函数、重音、上下标、分式、根式、积分、求和、伸缩括号，以及 `matrix`、`pmatrix`、`bmatrix`、`vmatrix`、`aligned`、`align`、`cases`。不执行自定义宏、宏包、文件输入或完整 LaTeX 文档。普通模式中无法解析的表达式以代码样式保留原文；严格模式返回错误。

## 5. 主题

仅内置 `white`（默认，背景 `#ffffff`）、`github`（GitHub 深色）、`vscode`（VS Code 深色）。旧参数 `default`、`github-dark`、`vscode-dark` 分别映射到这三种主题，不额外列出。其他旧预设已移除。

```powershell
go run ./cmd -theme white -out output/white.png
go run ./cmd -theme github -out output/github.png
go run ./cmd -theme vscode -out output/vscode.png
go run ./cmd -theme examples/ocean.json -out output/ocean.svg
```

### 从 JSON 文件导入

[`examples/ocean.json`](examples/ocean.json) 是外部配置文件，不是第四个内置主题。`Base` 指定继承的主题，省略时使用 `white`。路径相对于当前工作目录。若已有 JSON 字节，可使用 `gmd.ParseTheme(data)` 代替 `gmd.LoadTheme(path)`。例如：

```json
{
  "Base": "white",
  "Background": "#ffffff",
  "Text": "#223344",
  "Link": "#087e79",
  "Math": "#087e79",
  "BaseFontSize": 20,
  "CellPadding": 10,
  "Highlight": "github"
}
```

完整字段见 `Theme`。颜色采用 `#RRGGBB`；字号、间距、圆角单位为像素；`BaseLineHeight` 和 `CodeLineHeight` 为倍数，`HeadingScale` 为六级标题的倍率数组。`Highlight` 是 Chroma 样式名称，设为 `none` 禁用高亮。代码背景 `CodeFill` 独立设置。未知字段或无效主题返回错误。

## 6. 输入边界与错误处理

- CLI 为兼容旧用法允许读取本地路径和 HTTP(S)，仅建议处理可信文件。库默认不发 HTTP 请求，但允许访问本地文件。服务端处理用户文档时，请提供受限的 `Options.ImageLoader`，不要直接启用 `gmd.LoadImage`；在调用前另行限制源文件大小、总资源数和执行时间。
- `Strict: true` 将缺图、缺字、公式解析错误视为渲染失败。普通模式下分别显示替代文字、问号或公式源码，可通过 `Warn func(error)` 收集诊断。HTML 不按网页解释，不执行脚本；链接只绘制样式。
- 默认加载器单图最大 16 MiB、2400 万像素，HTTP 超时 12 秒。页面宽度最多 16384、高度最多 32767、总面积最多 4800 万像素；SVG 和 PNG 共用这些限制。表格列太多或嵌套过深时请增加宽度、减小内边距或分拆文档。

## 7. 验证

```powershell
go test -cover ./...
go test -race ./...
go vet ./...
go mod verify
```

测试包含 CLI 参数、内置和 JSON 主题、表格对齐与换行、代码高亮、数学布局、相对路径/内嵌/本地 HTTP 测试图片、SVG XML、并发渲染及输出失败保留旧文件。测试不访问公网。
