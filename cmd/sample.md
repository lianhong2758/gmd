# 从 Markdown 到画布

一次排版，输出 **PNG** 与 **SVG**。行内公式 $E=mc^2$、`Go` 代码和 [链接](https://example.com) 共享基线。

> 图片随正文宽度等比缩放，SVG 中的字形不依赖查看端的字体。

## 公式与表格

| 表达式 | 含义 | 数值 |
| :--- | :---: | ---: |
| $\sqrt{81}$ | 平方根 | 9 |
| $2^{10}$ | **幂运算** | 1024 |
| $\frac{22}{7}$ | 圆周率的近似值 | 3.143 |

$$
\int_0^{\infty} e^{-x^2}\,dx = \frac{\sqrt{\pi}}{2} \qquad \sum_{i=1}^{n} i = \frac{n(n+1)}{2}
$$

## 从 JSON 导入主题

内置主题有 `white`（纯白）、`github` 和 `vscode`。JSON 文件用 `Base` 选择基础主题，只需写出要修改的字段。

```json
{
  "Base": "github",
  "Background": "#0e2230",
  "Link": "#70ecce",
  "Padding": 40
}
```

在项目根目录运行以下命令，加载完整的示例主题：

```shell
go run ./cmd -theme examples/ocean.json -out output/ocean.svg
```

在 Go 中也可以直接导入同一个文件：

```go
theme, err := gmd.LoadTheme("examples/ocean.json")
if err != nil {
    return err
}
renderer, err := gmd.New(gmd.Options{
    Theme: &theme,
    Font:  fontData,
})
if err != nil {
    return err
}
return renderer.RenderToFile(markdown, "output/ocean.svg")
```
