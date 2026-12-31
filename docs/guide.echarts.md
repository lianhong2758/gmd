# ECharts 静态图表

CLI 默认启用。Go 项目导入 `github.com/lianhong2758/gmd/extension/echarts`，将 `echarts.New()` 加入 `gmd.Options.Extensions`。扩展只依赖 Go 标准库与 gmd，直接生成绘图指令，SVG 保留矢量图形与文字。

复制 [Apache ECharts 配置手册](https://echarts.apache.org/zh/option.html) 中的 option 对象时，请转成严格 JSON。属性名和字符串用双引号，移除注释、尾逗号、`option =` 和分号。不能执行函数。

````markdown
```echarts
{
  "title": {"text": "月销量"},
  "legend": {},
  "xAxis": {"type": "category", "data": ["一月", "二月", "三月"]},
  "yAxis": {"type": "value"},
  "series": [
    {"type": "bar", "name": "实际", "data": [32, 45, 51]},
    {"type": "line", "name": "目标", "data": [35, 40, 50]}
  ]
}
```
````

[完整 Markdown 示例](../example/echarts.md) · [Go 实现](../extension/echarts/) · [压力测试报告配置](../example/performance_test.go)

## 配置对照

√ 表示表中列出的写法可用，△ 表示有限实现，× 表示未实现。未列出的字段不保证兼容。布局、配色和默认值以 gmd 输出为准。

| 状态 | 官方 option 路径 | 可用写法和限制 |
|---|---|---|
| √ | `color`、`backgroundColor` | 调色板数组、单个背景色。颜色使用 `#RRGGBB` |
| △ | `title` | 单对象，支持 show、text、subtext、left、top、textStyle 和 subtextStyle 的 color、fontSize |
| △ | `legend` | 单对象，支持 show、data 字符串数组、left、top、textStyle.color / fontSize。水平排列，默认自动换行 |
| √ | `grid` | 单对象或数组，left / top / right / bottom / width / height 可用数字或百分比。containLabel 按预估边距留白 |
| √ | `xAxis / yAxis` | 单对象或数组，type 支持 category、value。分类轴 data 使用字符串或数字。支持 name、show、inverse、gridIndex |
| △ | 轴范围与位置 | 数值轴 min / max 仅数字，splitNumber 为建议分段数。分类轴 boundaryGap 用布尔值，柱图需要留白。position 可切换 top / bottom 或 left / right |
| △ | `axisLabel` | show、color、fontSize、formatter 中的 {value}，密集刻度自动抽取 |
| △ | `axisLine / axisTick / splitLine` | show、lineStyle.color、lineStyle.width |
| √ | `series` | 单对象或数组。用 xAxisIndex、yAxisIndex 选轴，索引从 0 开始。每个 grid 可共用一个 X 轴和最多两个数值 Y 轴，不同 grid 独立缩放 |
| √ | `series.data` | 分类图可用数字、null、"-" 和含 value 的对象。数值坐标用 [x,y]，分类坐标用数字索引 |
| △ | `series.label` | show、color、fontSize、formatter。直角坐标用 top / bottom / left / right / inside，饼图用 outside / inside / center。数据项可覆盖。模板支持 {a} 系列、{b} 名称、{c} 单值和饼图 {d} 百分比 |
| △ | `itemStyle` | 柱和点支持 color、opacity，柱支持单数值 borderRadius。透明度按背景色混合，重叠区域没有真实 alpha 合成 |
| √ | [bar](https://echarts.apache.org/zh/option.html#series-bar) | 竖柱、横条、分组、同名 stack 正负分开堆叠。把分类轴放到 yAxis 即为横向 |
| △ | `barWidth / barMaxWidth / barGap / barCategoryGap` | 同一 grid 共用最后指定的宽度及间距。间距推荐百分比。showBackground、backgroundStyle.color / borderRadius 支持背景条 |
| △ | [line](https://echarts.apache.org/zh/option.html#series-line) | 与柱图混合、stack、connectNulls、showSymbol、lineStyle.color / width、areaStyle.color / opacity。smooth 为布尔值，使用分段插值近似曲线 |
| △ | [scatter](https://echarts.apache.org/zh/option.html#series-scatter) | 与折线共用 symbol 和数值 symbolSize，支持 circle、rect、diamond、none。成对数据的 {c} 取数值方向的分量 |
| △ | [pie](https://echarts.apache.org/zh/option.html#series-pie) | 非负数据且总和大于零。radius 为数字、百分比或内外半径数组。支持 center、startAngle、clockwise、数据项 name / value / itemStyle.color。扇区多时可关闭标签 |
| △ | [radar](https://echarts.apache.org/zh/option.html#series-radar) | 一个多边形 radar，center、radius，3–64 个 indicator，每项指定 name 和 max，可设 min。数据项 value 数组与指标一一对应。支持线色、线宽与系列或数据项的 areaStyle 填充 |
| △ | [gauge](https://echarts.apache.org/zh/option.html#series-gauge) | 单指针，min、max、splitNumber、startAngle、endAngle、center、radius、detail.show / formatter / color / fontSize。用 {value} 显示读数 |
| △ | [heatmap](https://echarts.apache.org/zh/option.html#series-heatmap) | 独立 grid，双分类轴，[列索引,行索引,数值]。连续 visualMap 支持 min、max、show、inRange.color。可显示单元格标签 |

## 暂未实现

| 状态 | 配置 | 原因与处理 |
|---|---|---|
| × | tooltip、animation | 静态输出没有悬停或时间轴，接受这两个顶层字段并忽略 |
| × | toolbox、dataZoom、brush、axisPointer、emphasis、select、事件与 JS 回调 | 需要交互状态或脚本执行环境 |
| × | dataset、encode、transform、dimensions | 未实现数据转换管线，先把数据写入 series.data |
| × | 同 grid 多 X 轴或超过两个 Y 轴、time / log 轴、polar、calendar、parallel、matrix、geo | 需要独立的刻度、投影及布局实现 |
| × | map、lines、graph、tree、treemap、sunburst、sankey、chord | 尚缺地理数据与关系、层级布局 |
| × | candlestick、boxplot、funnel、pictorialBar、themeRiver、effectScatter、custom | 尚缺专用图形或自定义渲染能力 |
| × | markPoint、markLine、markArea、graphic、rich、渐变、阴影、图片符号 | 尚缺标注布局及对应绘制样式 |

未知字段、未实现的系列、错误索引和非法数据会返回错误。共用结构中与图型无关的字段可能被忽略。开启 `gmd.Options.Strict` 可在测试时捕获错误。显式指定位置时请预留标题、轴名和数值标签的空间。密集数据标签没有通用避让，超出数值轴范围的点会被限制到边界。

每个围栏最多 4 MiB、128 个系列、64 个网格、合计 20000 个数据项，单个饼图最多 1024 个扇区。图表按至少 560 的逻辑宽度布局，窄页面整体缩小。
