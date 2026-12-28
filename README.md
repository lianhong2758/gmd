# gmd · Markdown → PNG / SVG

**简体中文** | [English](README.en.md)

纯 Go 的 Markdown 渲染库和命令行工具。支持中文排版、图片、GFM 表格、代码高亮和 LaTeX 数学公式。**一次排版即可导出 PNG 和 SVG**，不依赖浏览器或 TeX 环境。

## 快速开始

使用 Go 1.24 或更高版本，在项目根目录运行：

```powershell
go run ./cmd
go run ./cmd -in example/report.md -width 850 -theme github -out output/report.png
go run ./cmd -in example/report.md -width 850 -theme example/ocean.json -out output/report.svg
```

第一条命令把[内置示例](example/sample.md)写入 `output/markdown.png`。后两条用[波形笔记](example/report.md)演示本地图片、表格、Python 高亮和矩阵。输出目录会自动创建。要生成 Windows 可执行文件，运行 `go build -o output/gmd.exe ./cmd`。

**中文字体**：Windows 命令行会尝试微软雅黑和宋体。其他平台请用 `-font` 指定支持中文的字体。Go 库默认使用 Go Regular，不自动查找系统字体，渲染中文请通过 `Options.Font` 传入字体文件的字节。

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-in` | 内置示例 | UTF-8 Markdown 文件；相对图片路径从文档所在目录解析 |
| `-out` | `output/markdown.png` | `.svg` 输出矢量图，`.png` 或无扩展名输出位图 |
| `-width` | `1200` | 页面总宽度（像素），含左右内边距，高度自动计算 |
| `-png-compression` | `default` | PNG 压缩：`default` 默认、`speed` 快速、`best` 最佳压缩、`none` 不压缩 |
| `-image-scaler` | `catmullrom` | 位图中的图片缩放：`catmullrom` 或 `bilinear` |
| `-theme` | `white` | 内置主题名或 `.json` 文件路径，相对路径从工作目录解析 |
| `-font` / `-mono-font` | 自动选择 / Go Mono | 正文 / 代码字体文件，支持 TTF、OTF、TTC、OTC |
| `-font-index` / `-mono-font-index` | `0` / `0` | 正文 / 代码字体在字体集合中的索引，从 0 开始 |

## 主题与 JSON

内置主题只有 `white`（纯白背景、中性灰配色）、`github`（GitHub 深色 Markdown）和 `vscode`（VS Code Dark+ 风格）。自定义主题可用 `Base` 继承预设，只写需要修改的字段。例如，下面的配置摘自 [example/ocean.json](example/ocean.json)：

```json
{
  "Base": "github",
  "Page": {"Background": "#0e2230", "Padding": 40},
  "Typography": {"Link": "#70ecce"},
  "Code": {"Highlight": "github-dark"}
}
```

- 命令行用 `-theme example/ocean.json`；Go 用 `gmd.LoadTheme(path)` 读文件或 `gmd.ParseTheme(data)` 解析 JSON 字节。
- 合并顺序为 `Base`（默认 `white`）→ 旧版扁平字段 → 分组字段，与键的书写顺序无关。支持 [Page、Typography、Quote、Code、Table](theme/sections.go) 五组，未知字段会报错。
- 颜色用 `#RRGGBB`，尺寸用像素，行高和标题字号用倍率。`Code.Highlight` 可选择 Chroma 自带样式或内置的 `vscode-dark-plus`，设为 `none` 可关闭高亮；代码块底色由 `Code.Fill` 控制。

## 在 Go 中复用排版结果

Goldmark 解析 Markdown 后，[排版器](renderer.go)计算文字、图片和公式的位置，保存为只读的 [Document](document.go)。PNG 和 SVG 后端共用这份绘制指令。

将下面的代码保存为 `demo/main.go`，在项目根目录执行 `go run ./demo`。示例使用 Windows 字体路径，运行前可替换为本机中文字体。

```go
package main

import (
    "image/png"
    "log"
    "os"

    "github.com/lianhong2758/gmd"
    "golang.org/x/image/draw"
)

func check(err error) {
    if err != nil {
        log.Fatal(err)
    }
}

func main() {
    src, err := os.ReadFile("example/report.md")
    check(err)
    font, err := os.ReadFile(`C:\Windows\Fonts\msyh.ttc`)
    check(err)
    theme, err := gmd.LoadTheme("example/ocean.json")
    check(err)
    r, err := gmd.New(gmd.Options{
        Width: 850, Theme: &theme, Font: font,
        PNGCompression: png.BestSpeed, ImageScaler: draw.BiLinear,
        BaseDir: "example", Strict: true,
    })
    check(err)
    doc, err := r.Layout(src)
    check(err)

    check(os.MkdirAll("output", 0755))
    outPNG, err := os.Create("output/wave.png")
    check(err)
    check(doc.WritePNG(outPNG))
    check(outPNG.Close())
    svg, err := os.Create("output/wave.svg")
    check(err)
    check(doc.WriteSVG(svg))
    check(svg.Close())
}
```

- **位图配置**：`Options.PNGCompression` 支持 `png.DefaultCompression`（默认）、`png.BestSpeed`、`png.BestCompression` 和 `png.NoCompression`。`Options.ImageScaler` 支持 `draw.CatmullRom`（默认）和 `draw.BiLinear`。两项均不改变 SVG 输出。
- **画布复用**：写 PNG 时自动复用内部画布，单个像素缓冲区超过 32 MiB 时不缓存。`Render()` 和 `Image()` 返回独立位图。
- **只输出一次**：用 `r.RenderToFile(src, path)` 自动建目录并先写临时文件，或用 `r.Render(src)` 获取位图。
- **多次输出**：`doc.Size()` 返回页面尺寸，`doc.Image()` 每次生成独立位图。重复写出不会重新解析 Markdown 或加载图片，调用方负责关闭文件。
- **自定义画布**：`doc.Draw(c)` 按图元的绘制顺序调用 [Canvas](canvas.go) 的 `DrawRect`、`DrawText` 或 `DrawImage`。原点在左上角，文字的 Y 是基线。复用已有位图时，用 `gmd.NewRasterCanvas(dst)` 包装 `*image.RGBA`，绘制后调用 `Close()` 释放缓存。

## 渲染规则与限制

| 内容 | 行为 |
| --- | --- |
| 图片 | PNG、JPEG、GIF 首帧、WebP；独占段落时居中，超宽等比缩小，不放大小图 |
| GFM 表格 | 支持左、中、右对齐和单元格换行，不支持合并单元格 |
| 代码 | 按围栏语言对整个代码块分词，再按宽度折行；未指定或无法识别语言时显示等宽纯文本 |
| 公式 | 行内用 `$...$` 或 `\(...\)`，独立公式用 `$$...$$`、`\[...\]` 或 `math`、`latex` 围栏。支持分式、根式、上下标、求和、积分、矩阵等，不执行宏包或自定义宏 |
| SVG | 文字转为可复用的字形路径，位图以 PNG 内嵌。查看端无需原字体，文字不能直接选中复制 |

**资源访问**：命令行允许本地文件、Base64 和 HTTP(S) 图片，只用于可信文档。库默认不发起 HTTP 请求，但 `BaseDir` 不是访问边界。处理不可信输入时，应提供受限的 `Options.ImageLoader`。默认单图上限 16 MiB、2400 万像素；页面宽高分别不超过 16384、32767 像素，总面积不超过 4800 万像素。

**错误处理**：默认用替代文本、问号或公式源码表示缺图、缺字或公式解析失败。通过 `Options.Warn` 接收警告，或设置 `Strict: true` 让排版返回错误。

## 验证与示例图

```powershell
go test -count=1 ./...
go vet ./...
go test -count=1 -run TestRenderBuiltinThemes ./example
go test -v -count=1 -run '^TestRenderStress$' ./example
go test -run '^$' -bench . -benchmem .
```

测试素材和 [CLI 集成测试](example/cli_test.go) 集中在 `example/`。第三条命令单独生成 `output/themes/` 下的三张主题样图。第四条命令对 [综合 Markdown 样例](example/stress.md) 重复排版并绘制位图 100 次，报告耗时、Go 堆分配、GC 次数和进程 CPU 占用（Windows、Unix，单核为 100%）。`-short` 可跳过该测试。基准测试默认跳过中文用例，可用 `GMD_BENCH_FONT` 指定字体路径。仅在有意改变排版效果时，才设置 `GMD_UPDATE_GOLDEN=1` 运行 `TestLayoutGolden` 并检查[参考图](example/layout.png)的变化。
