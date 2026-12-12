# 从 Markdown 到画布

一次排版，输出 **PNG** 与 **SVG**。行内公式 $E=mc^2$、`Go` 代码和 [链接](https://example.com) 共享基线。

> 超宽图片按比例缩小，小图保持原尺寸。SVG 用字形轮廓绘制文字，查看端无需安装原字体。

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

用 `Base` 选择 `white`（纯白）、`github` 或 `vscode`，再写出需要修改的字段。

```json
{
  "Base": "github",
  "Page": {"Background": "#0e2230", "Padding": 40},
  "Typography": {"Link": "#70ecce"}
}
```

在项目根目录加载完整的示例主题：

```shell
go run ./cmd -theme example/ocean.json -out output/ocean.svg
```

在 Go 中，传入 Markdown 和中文字体的字节即可使用同一份主题：

```go
func render(markdown, font []byte) error {
    theme, err := gmd.LoadTheme("example/ocean.json")
    if err != nil {
        return err
    }
    r, err := gmd.New(gmd.Options{Theme: &theme, Font: font})
    if err != nil {
        return err
    }
    return r.RenderToFile(markdown, "output/ocean.svg")
}
```
