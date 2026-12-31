# gmd 使用指南

[返回首页](../README.md)

## 命令行

使用 Go 1.27.3 或更高版本，在项目根目录运行：

```powershell
go run ./cmd
go run ./cmd -in example/report.md -width 850 -theme github -out output/report.png
go run ./cmd -in example/report.md -width 850 -theme example/ocean.json -out output/report.svg
```

第一条命令把[内置示例](../example/sample.md)写入 `output/markdown.png`。后两条用[波形笔记](../example/report.md)演示本地图片、表格、Python 高亮和矩阵。输出目录会自动创建。要生成 Windows 可执行文件，运行 `go build -o output/gmd.exe ./cmd`。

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

内置主题只有 `white`（纯白背景、中性灰配色）、`github`（GitHub 深色 Markdown）和 `vscode`（VS Code Dark+ 风格）。自定义主题可用 `Base` 继承预设，只写需要修改的字段。例如，下面的配置摘自 [example/ocean.json](../example/ocean.json)：

```json
{
  "Base": "github",
  "Page": {"Background": "#0e2230", "Padding": 40},
  "Typography": {"Link": "#70ecce"},
  "Code": {"Highlight": "github-dark"}
}
```

- 命令行用 `-theme example/ocean.json`；Go 用 `gmd.LoadTheme(path)` 读文件或 `gmd.ParseTheme(data)` 解析 JSON 字节。
- 合并顺序为 `Base`（默认 `white`）→ 旧版扁平字段 → 分组字段，与键的书写顺序无关。支持 [Page、Typography、Quote、Code、Table](../theme/sections.go) 五组，未知字段会报错。
- 颜色用 `#RRGGBB`，尺寸用像素，行高和标题字号用倍率。`Code.Highlight` 可选择 Chroma 自带样式或内置的 `vscode-dark-plus`，设为 `none` 可关闭高亮；代码块底色由 `Code.Fill` 控制。

## 在 Go 中复用排版结果


- **位图配置**：`Options.PNGCompression` 支持 `png.DefaultCompression`（默认）、`png.BestSpeed`、`png.BestCompression` 和 `png.NoCompression`。`Options.ImageScaler` 支持 `draw.CatmullRom`（默认）和 `draw.BiLinear`。两项均不改变 SVG 输出。
- **PNG 内存管理**：`WritePNG` 和 PNG 文件导出会复用画布和编码缓冲区。普通画布扩容时最多预留 25%，单个像素缓冲区最多缓存 32 MiB。预计完整 RGBA 画布超过 32 MiB 时，按条带绘制并输出一张 PNG。每条带最多 2048 行，目标像素预算为 8 MiB，另有上下各 128 行的边缘空间。排版指令、源图和缩放临时内存不计入该预算。`Render()` 和 `Document.Image()` 仍返回独立的完整位图。
- **只输出一次**：用 `r.RenderToFile(src, path)` 自动建目录并先写临时文件，或用 `r.Render(src)` 获取位图。
- **多次输出**：`doc.Size()` 返回页面尺寸，`doc.Image()` 每次生成独立位图。重复写出不会重新解析 Markdown 或加载图片，调用方负责关闭文件。
- **自定义画布**：`doc.Draw(c)` 按图元的绘制顺序调用 [Canvas](../canvas.go) 的 `DrawRect`、`DrawText` 或 `DrawImage`。原点在左上角，文字的 Y 是基线。复用已有位图时，用 `gmd.NewRasterCanvas(dst)` 包装 `*image.RGBA`，绘制后调用 `Close()` 释放缓存。

## 扩展与数学公式

**Go 库迁移提示**　公式解析已移到 [extension/latex](../extension/latex/)。原先的调用方需要在 `Options.Extensions` 注册 `latex.New()`。不注册时，公式分隔符按普通 Markdown 解析，`math` 和 `latex` 围栏按普通代码块绘制。CLI 默认注册 LaTeX、Mermaid、ECharts 和容器扩展。四者都可以单独使用。

| 可选接口 | 注册语法 | 绘制方法 |
| --- | --- | --- |
| [FenceExtension](../extension.go) | `Languages()` 返回围栏名称 | `Render` |
| [InlineExtension](../extension_syntax.go) | `Delimiters()` 返回单行分隔符 | `RenderInline` |
| [BlockExtension](../extension_syntax.go) | `BlockDelimiters()` 返回独立块分隔符 | `RenderBlock` |

自定义扩展现在需要实现 `Name() string` 并返回非空名称，例如 `func (Chart) Name() string { return "chart" }`。同时实现上表中的至少一个接口。围栏名忽略大小写，可用 `DirectedExtension` 按首行关键字共享围栏。分隔符以 ASCII 标点开头，长前缀优先，行内规则可用 `CanOpen` 和 `CanClose` 检查只读字节切片，返回 false 即放弃当前起始符。`Accept` 拒绝候选时会继续查找下一个结束符。重复的起始符、独占围栏名或共享关键字会使 `gmd.New` 返回错误。扩展返回错误时，普通模式通过 `Warn` 报告并展示源码，严格模式返回排版错误。

`ctx.FontSize` 随标题和表格变化。`ctx.TextBox` 返回文字块，`ctx.NewBlock` 创建绘制区域，`Place` 和 `Scale` 支持嵌套和缩放。行内块的 `Baseline` 为顶部到基线的距离，下降高度为 `Height - Baseline`。表格测宽后复用渲染结果。扩展须支持并发，渲染上下文仅在本次调用内有效。见[LaTeX 扩展实现](../extension/latex/latex.go)。

### SVG 插图

`![状态](release.svg =320x)` 直接走主包图片加载器，无需注册扩展。支持本地文件、Base64 和百分号编码的 SVG 数据 URL。网络图片仍需启用 `gmd.LoadImage`。PNG 按目标尺寸绘制，SVG 输出嵌入重新序列化的矢量图。使用静态 SVG，文字字体取决于本机，插图内部不加载外部图片或嵌套图片。输入上限 16 MiB，原始尺寸和栅格化尺寸均限制为 2400 万像素。

### 自定义容器

使用 `:::` 排版卡片、统计数据、分栏和网格。Go 项目导入 `github.com/lianhong2758/gmd/extension/container`，在 `Options.Extensions` 注册 `container.New()`。查看[完整示例](../example/container.md)和[语法及自定义扩展接口](guide.container.md)。

### ECharts 静态图表

在 `echarts` 围栏内写 JSON 配置。Go 项目导入 `github.com/lianhong2758/gmd/extension/echarts`，将 `echarts.New()` 加入 `Options.Extensions`。支持柱状图、折线图、散点图、饼图、雷达图、仪表盘和热力图的部分配置。查看[示例](../example/echarts.md)和[配置兼容清单](guide.echarts.md)。

### Mermaid 图表（实验性）

CLI 默认启用 [Mermaid 扩展](../extension/mermaid/)，在同一文档中支持流程图、序列图、类图、状态图、甘特图、饼图、XY 图、实体关系图和思维导图，见[基础示例](../example/diagrams.md)和[扩展示例](../example/mermaid_extended.md)。原来分别导入的三个图表包已合并，迁移时只注册一次 `mermaid.New()`。Go 库按渲染器显式注册，未注册时显示普通代码块。二级包不保证语法兼容性或绘制准确性。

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

- 在 `mermaid` 或 `flowchart` 围栏中以 `flowchart` 或 `graph` 加方向开头。支持 `TD`、`TB`、`BT`、`LR`、`RL`，节点可写为 `A[x]`、`A(x)`、`A([x])`、`A{x}`、`A((x))`。支持 `-->`、`---`、`-.->`、条件标签、链式连接和单独一行的 `%%` 注释。
- 可用 `mermaid.New(mermaid.Options{NodeGap: 36, RankGap: 56, FontSize: 18, LineWidth: 2})` 调整间距、字号和线宽。图形沿用主题和字体，居中并按需缩小。每图最多 64 KiB、256 个节点、512 条边。复杂回路和跨组连线可能交叉或重叠。
- 自定义扩展可用 `diagram, err := mermaid.Parse(src)` 解析不带围栏的源码。检查错误后，在有效的扩展上下文中调用 `diagram.Render(ctx, mermaid.Options{})`。解析结果可并发复用，每次绘制使用独立上下文。用 `errors.As` 提取 `*mermaid.SyntaxError`，行号和语句起始列均从 1 开始，列按 Unicode 码点计算。
- 流程图方向不区分大小写。支持嵌套的 `subgraph id[标题]`、组内 `direction LR`、`A & B --> C & D`、`==>`、`<-->`、`-- 是 -->`、`-. 否 .->`。标签可用双引号保护分号和括号，用 `<br/>` 换行。
- 形状包括 `A[(数据库)]`、`B[[子程序]]`、`C{{六边形}}`、`D[/输入/]`、`E>说明]`、`F@{ shape: cyl, label: "存储" }` 等。`fa:fa-user`、`fa:fa-server`、`fa:fa-database`、`fa:fa-check` 和 `fa:fa-times` 在标签开头显示为内置简图。
- `style`、`classDef`、`class` 和 `:::` 支持 `fill`、`stroke`、`color` 和 `stroke-width`。`linkStyle` 可针对已声明的连线设置颜色、宽度和虚线。颜色可用三位或六位十六进制值及部分英文色名。
- `xychart` 和 `xychart-beta` 支持 `horizontal`、`title`、分类或数值 X 轴、数值 Y 轴及多组 `bar` 和 `line`。每图最多 16 组，每组最多 256 个数值，各组长度须一致。
- `erDiagram` 支持实体、别名、逐行属性、PK/FK/UK、注释及 `USER ||--o{ ORDER : places` 一类的基数关系。`mindmap` 根据缩进绘制单根树，允许不同分支使用相同文字。
- [图表示例](../example/mermaid_gallery.md)涵盖时间线、用户旅程、看板、数据包、象限图、雷达图、矩形树图、Git 分支图和桑基图。各图的语法范围见[兼容性清单](guide.mermaid.md)。
- XY 图用 `bar "名称" [1, 2]` 或 `line "名称" [1, 2]` 自动生成图例。YAML 前置配置支持 `config.xyChart` 下的 `showLegend`、`showDataLabel`、`showDataLabelOutsideBar` 以及 `config.themeVariables.xyChart.plotColorPalette`。使用分行缩进格式。
- 其他 YAML 配置和初始化指令会跳过。遇到无法应用的样式或未知 `@{shape: ...}` 时通过 `Options.Warn` 提示并保留图形，结构错误回退到代码块。`Options.Strict` 将警告视为错误。带行号的解析错误会同时标明 Markdown 原文位置。
- 时序图在 `mermaid` 或 `sequence` 围栏中以 `sequenceDiagram` 开头。支持 `participant A as 客户端`、`autonumber`、`A->>+B: 请求`、`B-->>-A: 返回`、自调用和 `Note over A,B: 说明`。支持嵌套的 `alt/else`、`loop`、`opt`、`par/and`、`critical/option` 和 `break`，用 `end` 结束。每图最多 24 个参与者、256 个事件（含片段标记），最多嵌套 12 层。
- 甘特图在 `mermaid` 或 `gantt` 围栏中以 `gantt` 开头。支持 `title`、`section`、`YYYY-MM-DD` 日期、按天或周计算的工期、`done`、`active`、`crit` 和里程碑。里程碑允许零工期或正工期，菱形位于工期中点，后续任务从里程碑结束时开始。例如 `开发 :active, dev, 2026-12-01, 1w` 和 `上线 :milestone, after dev, 0d`。任务必须写明起始日期或 `after` 依赖，结束日期不含当天，不排除周末。每图最多 256 个任务。
- 类图用 `classDiagram` 声明。支持类成员块、`Order : +submit()`、继承、实现、组合、聚合、关联、依赖和关系标签。多重性合并显示在关系文字中。暂不支持命名空间。
- 状态图用 `stateDiagram-v2` 或 `stateDiagram` 声明。支持 `[*]` 起止节点、`state "待付款" as Pending`、`Pending --> Paid : 支付成功` 和 `direction LR`，暂不支持复合状态。
- 饼图用 `pie showData title 订单分布` 声明，每行写一项，如 `"已完成" : 42`。标题和 `showData` 可省略。最多 64 个正数，小于 10% 的扇区只在图例中显示百分比。
- 运行 `go test -count=1 -run '^TestRenderDiagrams$' ./example` 在 `output/diagrams/` 生成三种主题的 PNG 和 SVG。
- PNG 和 SVG 支持原生多边形。自定义画布可实现 [PolygonCanvas](../polygon.go)，否则通过 `DrawImage` 接收多边形位图。

## 渲染规则与限制

| 内容 | 行为 |
| --- | --- |
| 图片 | PNG、JPEG、GIF 首帧、WebP、SVG；独占段落时居中，超宽等比缩小，默认不放大小图 |
| [自定义图片尺寸](../example/image_alerts.md) | `![图](a.png =200x100)` 指定像素宽高，可能改变原比例。`=200x`、`=x100` 或 `=50%` 分别按宽度、高度或可用宽度的百分比等比缩放。尺寸使用正整数，超宽时等比缩小 |
| GFM 表格 | 支持左、中、右对齐和单元格换行，不支持合并单元格 |
| [定义列表](../example/lists.md) | 术语独占一行，下一行以 `: ` 开头写释义。术语加粗，释义缩进，支持多条释义和多段正文 |
| [任务列表](../example/lists.md) | `- [ ]`、`- [x]` 和 `- [X]` 显示为静态矢量复选框。支持嵌套，有序任务保留编号 |
| [GitHub Alerts](../example/alerts_footnotes.md) | 引用首行单独写 `> [!NOTE]`，后续引用行写正文。支持 NOTE、TIP、IMPORTANT、WARNING、CAUTION，可在引用和列表中嵌套，如 `>> [!NOTE]` |
| [脚注](../example/alerts_footnotes.md) | 用 `[^id]` 引用、`[^id]: 内容` 定义。按首次引用顺序编号，重复引用共享编号，文末列出已引用的脚注。PNG 和 SVG 均不提供回跳链接 |
| 代码 | 按围栏语言对整个代码块分词，再按宽度折行；未指定或无法识别语言时显示等宽纯文本 |
| 公式 | 行内用 `$...$` 或 `\(...\)`，独立公式用 `$$...$$`、`\[...\]` 或 `math`、`latex` 围栏。使用 untie 和内置 DejaVu Math TeX Gyre 字体排版，支持分式、根式、条件概率、矩阵等。每条公式最多 4096 个字符，不加载外部 TeX 宏包 |
| SVG | 文字转为可复用的字形路径，位图以 PNG 内嵌。查看端无需原字体，文字不能直接选中复制 |

**资源访问**：命令行允许本地文件、Base64 和 HTTP(S) 图片，只用于可信文档。库默认不发起 HTTP 请求，但 `BaseDir` 不是访问边界。处理不可信输入时，应提供受限的 `Options.ImageLoader`。默认单图上限 16 MiB、2400 万像素；页面宽高分别不超过 16384、32767 像素，总面积不超过 4800 万像素。

**错误处理**：默认用替代文本、问号或公式源码表示缺图、缺字或公式解析失败。通过 `Options.Warn` 接收警告，或设置 `Strict: true` 让排版返回错误。

运行 `go test -count=1 -run '^TestRenderFlowcharts$' ./example` 可将[六组流程图用例](../example/flowchart_cases.md)导出到 `output/flowcharts/`，包含三种内置主题及 420 像素窄版的 PNG 和 SVG。

## 验证与示例图

```powershell
go test -count=1 ./...
go vet ./...
go test -count=1 -run TestRenderBuiltinThemes ./example
go test -v -count=1 -run '^TestRenderStress$' ./example
```

[渲染测试](../example/render_test.go) 直接调用 Go 库，复用同一份排版结果生成 PNG 和 SVG。第三条命令将三个主题的预览图写入 `output/themes/`。命令行实现集中在 [cmd/main.go](../cmd/main.go)。

[压力测试](../example/render_stress_test.go) 对同一份 [Markdown](../example/stress.md) 分别关闭所有扩展和开启 LaTeX、Mermaid，覆盖公式和六类图表。两组均使用默认主题和 1200 像素宽度，各预热一次后计时 100 次，只计算排版与位图绘制。日志对比耗时、每百万像素耗时、分配量、GC 次数和进程 CPU 占用（Windows、Unix，单核为 100%）。预热后每组独立采样 Go 堆占用，Windows 还采样进程工作集。日志报告各组峰值及相对变化，2 ms 采样间隔可能漏掉短暂尖峰。关闭扩展时围栏显示为代码，输出高度和绘制内容会变化。使用 `-short` 跳过压力测试。

计时结束后，[报告生成器](../example/performance_test.go) 用 gmd 将图表和表格绘制为 `output/performance.svg` 和 `output/performance.en.svg`。在压力测试命令末尾加 `-update-performance` 可将报告同步到 `docs/`。可通过环境变量 `GMD_REPORT_FONT` 指定中文字体文件。找不到中文字体时，两份输出均为英文，保留 `docs/` 中原有的中文报告。
