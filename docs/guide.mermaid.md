# Mermaid 静态图支持清单

gmd 识别下表中的图表声明。√ 表示支持所列语法子集，布局由 Go 实现，不保证与 Mermaid 浏览器版一致。对照 [Mermaid 官方语法目录](https://github.com/mermaid-js/mermaid/tree/8816152368322bfe6c617ceeafe4269b9c83e7ee/packages/docs/syntax)，开发分支中的实验性语法可能尚未发布。

示例见 [基础图](../example/diagrams.md)、[流程图](../example/flowchart_cases.md)、[扩展语法](../example/mermaid_extended.md) 和 [图表合集](../example/mermaid_gallery.md)。

| 支持 | 声明 | 可用语法与限制 |
| :---: | --- | --- |
| √ | `flowchart` / `graph` | 方向、子图、分支、样式、边标签和常用形状。无交互回调 |
| √ | `sequenceDiagram` | 参与者、消息、激活、备注、自动编号与嵌套片段 |
| √ | `classDiagram` | 类、属性、方法、继承和关联，不支持命名空间 |
| √ | `stateDiagram` / `stateDiagram-v2` | 起止、别名、方向、转移，暂不支持复合状态 |
| √ | `erDiagram` | 实体属性、别名、主外键和基数关系 |
| √ | `gantt` | 日期、日或周工期、多依赖、分组和里程碑。默认计入周末，`excludes weekends` 按工作日计算工期 |
| √ | `pie` | 标题、正数扇区、百分比和 `showData` |
| √ | `mindmap` | 按缩进组织的单根树，按分支高度分配到根节点左右两侧 |
| √ | `xychart` / `xychart-beta` | 水平或垂直柱图、折线、多系列、图例和柱值标签，数值轴统一刻度 |
| √ | `timeline` | 时间段、`section`、同一时间段多事件和 `:` 续行，按时间纵向排列 |
| √ | `journey` | 阶段、任务、1 到 5 分和参与者，使用评分点显示 |
| √ | `kanban` | 缩进区分列和卡片，支持 `id[标题]`，未实现任务元数据 |
| √ | `packet` / `packet-beta` | 连续位段、单比特、`+长度`，固定每行 32 位，总计最多 4096 位 |
| √ | `quadrantChart` | 轴端文字、四区名称、0 到 1 的坐标。编号对应下方图例 |
| √ | `radar` / `radar-beta` | 3 到 24 个轴、按顺序赋值的多组曲线、`min`、`max`、`ticks` |
| √ | `treemap` / `treemap-beta` | 按缩进嵌套、正权重叶子、按比例切分矩形 |
| √ | `gitGraph` | LR、TB、BT，commit、branch、checkout、switch、merge，支持 id、tag 和 type。暂不支持 cherry-pick |
| √ | `sankey` / `sankey-beta` | 每行一条三列 CSV 记录，正权重、无环，最多 256 条流 |
| × | C4、Architecture、Block、Requirement、ZenUML | 未实现 |
| × | AgentFlow、Cynefin、Event Modeling、Ishikawa、JSON、Railroad、Swimlanes、TreeView、Use Case、Venn、Wardley | 未实现对应声明 |
| × | Embedded diagrams、Grid layout | 未实现跨图组合布局 |

## XY 图配置

在 `mermaid` 围栏内部、声明之前写入下列分行配置。带名称的柱和线默认进入图例。`showDataLabel` 只控制柱形。主题色按系列顺序循环。不同单位的数据建议分图显示。

~~~mermaid
---
config:
  xyChart:
    showLegend: true
    showDataLabel: true
    showDataLabelOutsideBar: true
  themeVariables:
    xyChart:
      plotColorPalette: "#2364b5, #0b8475"
---
xychart horizontal
    title "Time (ms)"
    x-axis [Layout, Render]
    bar "Before" [12, 30]
    bar "After" [9, 24]
~~~

仅处理上面用到的配置键和新图表的顶层 `title`，不执行 JavaScript，也不支持任意 YAML 或初始化指令。遇到无法解析的结构，默认回退为代码块，可通过 `Options.Warn` 查看诊断，或使用 `Strict: true` 使测试直接失败。

## 验证

~~~sh
go test ./example -run 'TestMermaidGallery|TestChartErrors|TestXYLegend|TestSVGInput|TestSVGIsolation' -count=1
go run ./cmd -in example/mermaid_gallery.md -out output/gallery.svg -width 820
~~~

