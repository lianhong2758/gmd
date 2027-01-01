# gmd — Pure Go Markdown to Image Converter (PNG / SVG) | Markdown 转图片

**简体中文** | [English](README.en.md)

用纯 Go 把 Markdown 绘制成 PNG 或 SVG，无需浏览器或 TeX。支持中文排版、图片、表格、代码高亮、LaTeX 公式和 Mermaid 图表（实验性）。

[使用指南](docs/guide.md) · [图文报告](example/report.md) · [流程图](example/flowchart_cases.md) · [更多图表](example/mermaid_extended.md) · [第三方许可证汇总](THIRD_PARTY_LICENSES.md)

## 快速开始

安装 Go 1.27.3 或更高版本，在项目根目录运行以下命令。

```sh
go run ./cmd -in example/report.md -out output/report.png
go run ./cmd -in example/report.md -out output/report.svg -theme github -width 850
```

用 `-theme` 选择 `white`（默认）、`github`、`vscode` 或[自定义主题](example/ocean.json)。Windows 命令行会自动查找中文字体，其他系统请用 `-font` 指定字体文件。

## Markdown 语法支持表

**√ 支持　× 不支持**。按命令行默认输出的静态 PNG / SVG 判断。↵ 表示换行，␠ 表示空格。Mermaid 仅支持部分语法。

<details open>
<summary><strong>基础排版与文本样式</strong></summary>

| 支持 | 语法 | 写法示例 |
| :---: | --- | --- |
| √ | 一级至六级标题 | ` # H1 … ###### H6 ` |
| √ | 下划线式标题（一级、二级） | ` Title ↵ === / --- ` |
| √ | 段落与空行 | ` A ↵ ↵ B ` |
| √ | 软换行（转为空格） | ` A ↵ B ` |
| √ | 硬换行（行尾两空格或反斜杠） | ` A␠␠↵ B ` |
| √ | 分隔线 | ` --- / *** / ___ ` |
| √ | 引用、嵌套引用 | ` > A / >> B ` |
| √ | 粗体 | ` **bold** / __bold__ ` |
| √ | 斜体 | ` *text* / _text_ ` |
| √ | 粗斜体 | ` ***text*** ` |
| √ | 删除线 | ` ~~text~~ ` |
| √ | 反斜杠转义 | ` \*text\* ` |
| √ | 字符实体 | ` &amp; / &#169; ` |
| √ | Unicode 表情（需字体支持） | ` 😀 ` |
| √ | 表情短码 | ` :smile: ` |
| √ | 高亮标记 | ` ==text== ` |
| √ | 下划线 | ` ++text++ ` |
| × | 下划线 | ` <u>text</u> ` |
| √ | 正文上标、下标 | ` x^2^ / H~2~O ` |
| × | 键盘按键样式 | ` <kbd>Ctrl</kbd> ` |

[行内语法示例](example/inline.md) · 删除线使用双波浪号，上下标内容不能含空格。表情显示需要字体支持。

</details>

<details>
<summary><strong>列表、表格与代码</strong></summary>

| 支持 | 语法 | 写法示例 |
| :---: | --- | --- |
| √ | 无序列表 | ` - item / * item / + item ` |
| √ | 有序列表、自定义起始编号 | ` 3. item / 3) item ` |
| √ | 嵌套列表 | ` - A ↵ ␠␠- B ` |
| √ | 任务列表（静态） | ` - [ ] todo / - [x] done ` |
| × | 可点击的复选框 | ` - [ ] todo ` |
| √ | 定义列表 | ` Term ↵ : Description ` |
| √ | GFM 表格 | ` \| A \| B \| ↵ \| --- \| --- \| ` |
| √ | 列左对齐、居中、右对齐 | ` :--- / :---: / ---: ` |
| × | 合并单元格 | ` colspan / rowspan ` |
| × | 单元格内 HTML 强制换行 | ` <br> ` |
| √ | 行内代码 | ```` `code` ```` |
| √ | 缩进代码块 | ` ␠␠␠␠code ` |
| √ | 围栏代码块 | ```` ``` / ~~~ ```` |
| √ | 指定语言高亮 | ```` ```go / ```python ```` |
| √ | 代码行号、指定行高亮 | ` go {2,5-6} showLineNumbers ` |

</details>

<details>
<summary><strong>链接、图片与脚注</strong></summary>

| 支持 | 语法 | 写法示例 |
| :---: | --- | --- |
| √ | 行内链接 | ` [gmd](https://example.org) ` |
| √ | 引用式链接 | ` [gmd][id] ↵ ↵ [id]: https://example.org ` |
| √ | 自动链接、邮箱 | ` https://example.org / <a@example.org> ` |
| × | 点击跳转、页内锚点 | ` [Top](#top) ` |
| √ | 行内图片 | ` ![alt](image.png) ` |
| √ | 引用式图片 | ` ![alt][id] ↵ ↵ [id]: image.png ` |
| √ | 本地位图 | ` PNG / JPEG / GIF (frame 1) / WebP ` |
| √ | SVG 围栏绘图 | ` svg ` · ` gmd.SVGFence{} ` |
| √ | SVG 矢量插图 | ` ![Build](release.svg =320x) ` |
| √ | 网络图片（库需配置加载器） | ` ![alt](https://example.org/a.png) ` |
| √ | 内嵌图片 | ` ![alt](data:image/png;base64,...) ` |
| √ | [自定义图片尺寸语法](example/image_alerts.md) | ` ![alt](a.png =200x100) ` |
| × | 动画播放 | ` GIF animation ` |
| √ | 脚注引用与定义 | ` A[^1] ↵ ↵ [^1]: Note ` |
| × | 脚注回跳 | ` ↩ ` |

</details>

<details>
<summary><strong>GitHub 提示块、HTML 与其他扩展</strong></summary>

| 支持 | 语法 | 写法示例 |
| :---: | --- | --- |
| √ | 顶层提示块 | ` > [!NOTE] ↵ > Text ` |
| √ | 顶层技巧、重要提示 | ` > [!TIP] / > [!IMPORTANT] ` |
| √ | 顶层警告、注意事项 | ` > [!WARNING] / > [!CAUTION] ` |
| √ | [嵌套提示块样式](example/image_alerts.md) | ` >> [!NOTE] ` |
| × | 折叠区交互 | ` <details> / <summary> ` |
| × | 原生 HTML 排版、CSS | ` <div style="..."> ` |
| × | 自动目录 | ` [TOC] ` |
| × | 标题自定义 ID | ` ## Title {#id} ` |
| × | 文档元数据 | ` --- ↵ title: Demo ↵ --- ` |
| × | 双链与嵌入 | ` [[Page]] / ![[Page]] ` |
| × | 用户提及与议题自动关联 | ` @user / #123 ` |
| × | 文献引用 | ` [@key] ` |
| × | 自定义容器 | ` ::: warning ` |

</details>

<details>
<summary><strong>数学公式与图表（命令行默认启用）</strong></summary>

| 支持 | 语法 | 写法示例 |
| :---: | --- | --- |
| √ | 行内公式 | ` $x^2$ / \(x^2\) ` |
| √ | 独立公式 | ` $$x^2$$ / \[x^2\] ` |
| √ | 公式围栏 | ```` ```math / ```latex ```` |
| √ | 分式、根式、上下标 | ` \frac{a}{b} / \sqrt{x} / x_i^2 ` |
| √ | 求和、积分、矩阵 | ` \sum / \int / \begin{matrix} ` |
| × | 加载宏包、自定义宏 | ` \usepackage / \newcommand ` |
| √ | [自定义容器](docs/guide.container.md) · [卡片与分栏示例](example/container.md) | ` ::: card / grid / row / stat ` |
| √ | [ECharts 静态图表](docs/guide.echarts.md) · [七类示例](example/echarts.md) | ` echarts ` JSON 配置 |
| √ | Mermaid 流程图 | ` flowchart TD / graph LR ` |
| √ | 时序图 | ` sequenceDiagram ` |
| √ | 类图 | ` classDiagram ` |
| √ | 状态图 | ` stateDiagram-v2 ` |
| √ | 甘特图 | ` gantt ` |
| √ | 饼图 | ` pie ` |
| √ | XY 柱状图、折线图 | ` xychart / xychart-beta ` |
| √ | 实体关系图 | ` erDiagram ` |
| √ | 思维导图 | ` mindmap ` |
| √ | [桑基图、时间线、用户旅程图](example/mermaid_gallery.md) | ` sankey / timeline / journey ` |
| √ | [看板、数据包图、Git 分支图](example/mermaid_gallery.md) | ` kanban / packet / gitGraph ` |
| √ | [象限图、雷达图、矩形树图](example/mermaid_gallery.md) | ` quadrantChart / radar / treemap ` |
| × | 其他绘图引擎（未内置） | ` plantuml / dot ` |

</details>

[列表](example/lists.md) · [提示块与脚注](example/alerts_footnotes.md) · [公式](example/sample.md) · [图表](example/diagrams.md)

> [!TIP]
> 命令行已启用 LaTeX、Mermaid、ECharts 和容器扩展。用 Go 绘制公式、图表或容器时，请在 `Options.Extensions` 中[注册对应扩展](docs/guide.md#扩展与数学公式)。

</details>

## 在 Go 中批量绘制 MD

创建一次渲染器，循环读取 `example/` 下的两份文档，按原文件名输出到 `output/batch/`。将代码保存为 `demo/main.go`，按需替换中文字体路径，在项目根目录运行 `go run ./demo`。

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

将 `.png` 改为 `.svg` 即可输出矢量图。

## 渲染性能

该性能测试使用超长md做极限测试,峰值为200+Mb,日常低速率使用仅为30+Mb,测试结果仅供参考

![gmd 开启和关闭扩展时的渲染耗时、CPU 与内存对比](docs/performance.svg)

gmd 用[自定义条形图](example/performance_test.go)和 Markdown 表格绘制这份[压力测试报告](example/render_stress_test.go)。每组预热后绘制 [stress.md](example/stress.md) 100 次。两组输出高度不同，可结合每次耗时和每百万像素耗时比较。

<details>
<summary>重新生成性能报告</summary>

在项目根目录运行以下命令。省略 `-update-performance` 时只写入 `output/`。

```sh
go test -v -count=1 -run '^TestRenderStress$' ./example -update-performance
```

</details>
