# Markdown 自定义容器

CLI 默认启用。Go 项目按需导入 `github.com/lianhong2758/gmd/extension/container`，把 `container.New()` 加入 `gmd.Options.Extensions`。公式、Mermaid、ECharts 仍需分别注册。

[完整示例](../example/container.md) · [扩展接口](../extension_container.go) · [内置容器](../extension/container/) · [回归测试](../example/container_test.go)

## 快速开始

```markdown
::: hero 服务状态 {background="#194981" padding=24}
**RosmBot** · 最近一次采样 12:00
:::

:::: grid {columns=3 gap=16 minWidth=190}
::: stat CPU {value="24.3%" accent="#3269d5"} :::
::: stat 内存 {value="59.4%" accent="#07877e"} :::
::: stat 磁盘 {value="75.0%" accent="#7856c5"} :::
::::

::: card 内存详情 {radius=16 shadow}

| 项目 | 已用 | 总量 |
| --- | ---: | ---: |
| 物理内存 | 19 GiB | 32 GiB |

::: progress 同步进度 {value=36 max=50} :::
:::
```

## 语法规则

- 块首写三个或更多英文冒号、名称、可选标题、可选属性。名称前允许省略空格，名称忽略大小写，使用英文字母、数字、下划线和连字符。
- 结束行只写与开头数量相同的冒号。按最近的起始行配对。嵌套可用相同数量，建议外层多一个冒号以便阅读。列表和引用中的起止符需要位于同一层级。
- 无正文可以写成一行，如 `::: badge 已连接 {color="#167a53"} :::`。结束冒号前留一个空格。单行形式的文字是标题。
- 标题是纯文本，过宽时缩小。含花括号的标题可用 `{title="示例 {A}"}`。希望标题换行、加粗或带公式时，在正文里用 Markdown 标题。
- 属性名区分大小写，属性之间用空格或逗号。值支持裸值、单引号、双引号。引号内可用反斜杠转义引号或反斜杠。单独写 `shadow` 等同于 `shadow=true`。
- 原生 Markdown 块经过一次解析，容器基于同层节点配对。代码围栏中的冒号不参与配对。未知名称或未闭合标记保留为文字。属性或布局出错时，普通模式通过 Warn 报告并展示内部正文，Strict 模式返回错误。
- 继承文档的 64 层排版深度限制，内部正文宽度至少为当前字号的两倍。图片、表格、图表均以内部可用宽度为准。

## 内置容器

| 名称 | 用途 |
|---|---|
| `details` | 静态展开标题和正文 |
| `card` | 圆角卡片，带边框和内边距 |
| `box` | 无预设边框或底色，自行指定样式 |
| `center` | 居中段落、标题、行内图片等 |
| `hero` | 深蓝底白字的页首横幅 |
| `stat` | 统计卡片。用标题搭配 value，或将名称和数值写成相邻两行纯文本 |
| `progress` | 进度条。value 为非负数，max 默认 100 且须大于零。显示 value / max 的百分比 |
| `badge` | 圆角徽章，只有标题时按标题宽度收缩，属于块级元素 |
| `info`、`note`、`tip`、`success`、`warning`、`danger`、`important`、`caution` | 提示块，按类型区分左侧色条 |
| `grid` | 等宽网格，默认两列，自动换行，窄页面减少列数 |
| `row`、`col` | 横排分栏，剩余宽度由未指定宽度的列平分。放不下时整行转成单列 |
| `flex` | 按子项宽度依次放入一行，空间不足时换行。未指定宽度时使用 minWidth |
| `masonry` | 瀑布流，依次放入累计高度最低的一列 |
| `timeline` | 每个直接子块作为一个时间节点，左侧绘制连续线和圆点 |
| `stack` | 按源码顺序叠放，高度取最高子块。后面的内容可能遮住前面的内容 |

每个直接 Markdown 块算一个子项。一个单元需要放多个段落、表格和图表时，用 `col`、`card` 或 `box` 包起来。

## 属性

| 属性 | 写法和行为 |
|---|---|
| `title` | 纯文本标题，直接写在名称后的标题优先 |
| `background`、`color`、`border`、`accent` | 六位十六进制颜色，如 #3366cc。依次控制底色、正文颜色、边框、强调色 |
| `borderWidth`、`radius` | 边框宽度、圆角半径，单位为像素。只设边框颜色时默认 1 像素 |
| `padding`、`paddingX`、`paddingY` | 内边距，单独设置的水平或垂直值优先 |
| `gap` | 布局间距，也会设置子内容段落和块间距 |
| `width` | 像素、百分比或 auto。row 子项百分比按扣除间距后的可用宽度计算，flex 子项按整行计算 |
| `minWidth` | 布局的最小列宽，row 默认 12 倍字号，其他多列布局默认 7 倍字号 |
| `minHeight` | 外框最小高度，内容过高时自动增高 |
| `columns` | grid、masonry 的最大列数，1 至 64 |
| `equalHeight` | grid、row、flex 同行可伸展容器默认等高，设为 false 可关闭 |
| `align` | left、center、right。标题与正文水平对齐，表格仍使用 Markdown 列对齐 |
| `valign` | top、middle、bottom。容器增高后控制内部内容的位置 |
| `fontSize`、`lineHeight` | 正文字号 8 至 128 像素，行高倍数 1 至 4 |
| `shadow` | 布尔值，使用向下偏移的实色阴影，没有模糊效果 |
| `value`、`max` | stat 的 value 是文字。progress 使用数值，value 不得超过 max |

## 布局示例

```markdown
:::: row {gap=20 minWidth=180}
::: col {width="35%"}
![头像](avatar.png)
:::
::: card 运行信息
**版本** 0.1.2

**已加载** 128 个插件
:::
::::

:::: flex {gap=12}
::: badge 在线 {width=120 background="#d6f3e7" color="#115943"} :::
::: badge 已同步 {width=140} :::
::::

:::: timeline {accent="#14856b"}
::: box 09:00
完成数据采集
:::
::: box 09:02
生成 [报告](report.md)
:::
::::
```

## 编写自己的容器

实现 `gmd.ContainerExtension` 并把实例加入 `Options.Extensions`。自定义名称不得与已注册名称重复。只需要自定义容器时可以单独注册。

```go
type Panel struct{}

func (Panel) Name() string         { return "panel" }
func (Panel) Containers() []string { return []string{"panel"} }

func (Panel) LayoutContainer(c *gmd.ContainerContext, n gmd.ContainerNode) (*gmd.Block, error) {
    c.Theme.Text = "#163759"
    body, err := c.LayoutChildren(c.Width - 32)
    if err != nil {
        return nil, err
    }
    panel := c.NewBlock(c.Width, body.Height+32)
    panel.DrawRect(gmd.Rect{
        Width: panel.Width, Height: panel.Height,
        Radius: 16, Color: "#eff6ff",
    })
    panel.Place(*body, 16, 16)
    return panel, nil
}
```

- n.Name、n.Title、n.Attrs 提供名称、标题和属性，c.Parent 是直接父容器名称。标题由扩展选择如何绘制，上例只处理正文。
- c.LayoutChildren(width) 排版全部正文。做分栏时用 c.ChildCount() 和 c.LayoutChild(i, width)。索引从 0 开始。c.Child(i) 读取嵌套容器元数据，c.ChildText(i) 只读取纯文本段落。
- 修改 c.Theme 和 c.Align 只影响当前容器内的排版。先确定宽度再排版，尽量让每个子块只排版一次。
- 需要等高布局时，子容器可设置 c.Stretch 回调，复用内容重新绘制外框。父容器排版后调用 c.StretchChild(i, height)。仅全宽、无额外 PaddingY 的容器支持此操作。
- 扩展实例可能被并发使用。不要跨调用保存上下文、子块和回调。使用 Block.Place 组合绘制指令，保留原生 SVG 与分块 PNG 输出。
