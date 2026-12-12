---
name: gmd-maintenance
description: 维护 gmd 的 Go Markdown 渲染库与 CLI。用于排查 PNG/SVG 渲染差异、修改排版或主题、验证性能和视觉回归，以及同步中英文 README 与示例。
---

# gmd 维护指南

以下路径和命令均相对于包含 `go.mod` 的仓库根目录。先用最小 Markdown 样例复现问题，区分排版错误和绘制错误，再改对应层。

## 定位问题

- **两种输出都错**：先检查 `renderer.go` 的 `Layout`。Goldmark 生成语法树，`layout.go` 处理块，`inline.go`、`runs.go`、`fonts.go` 处理行内排版和测宽，`box.go` 最后展开相对坐标。可用 `canvas_test.go` 的自定义画布检查绘制顺序与坐标。
- **仅一种输出异常**：先比较同一份 `Document` 的两个后端。位图看 `raster.go`、`raster_shape.go`、`raster_text.go`；矢量图看 `svg.go` 的字形路径和图片嵌入。不要在后端重新换行、解析 Markdown 或加载资源。
- **内容排版异常**：换行看 `internal/linebreak`；表格看 `table.go` 和 `internal/columns`。列宽预估与正式排版应复用图片和公式。高亮看 `code.go`，先整块分词再折行。公式解析看 `math.go`，上下标与分式看 `math_boxes.go`，矩阵看 `math_grid.go`。
- **主题配置异常**：检查 `theme/presets.go`、`theme/json.go` 和 `theme/sections.go`。新增字段时同步 `theme/theme.go` 的校验、分组双向转换及测试，保留 `Base` → 扁平字段 → 分组字段的覆盖顺序。

## 保持兼容

- `cmd/main.go` 和 `example/main_test.go` 共用 `internal/cli/cli.go` 的 `Run`。默认保留现有命令行参数、`theme.go` 的公开入口及三个内置主题 `white`、`github`、`vscode`。`example/ocean.json` 是外部示例，Chroma 样式名不是文档主题名。
- 保持纯 Go 的 `Canvas` 接口，不重新引入 gg。`Document.Draw` 先画背景，文字 Y 表示基线，首个绘制错误应直接返回。文档、字体数据和图片只读；可变缓存归单次排版或画布所有。
- 图片加载策略见 `images.go`：库默认只读本地文件和 Base64，CLI 显式启用 HTTP(S)。`BaseDir` 不是沙箱。保留解码前的大小检查、普通模式的 `Warn` 和严格模式的错误返回。
- Go 说明性注释用英文在前、中文在后，保留 `//go:embed` 等指令原样。改动公开行为时同步 [中文 README](../../../README.md) 和 [英文 README](../../../README.en.md) 的命令、默认值与示例。固定测试素材统一放在 `example/`，临时文件用 `t.TempDir()`。`example/sample.md` 会编译进 CLI，`example/report.md` 的 `signal.png` 相对于该文档解析。

## 按改动验证

从仓库根目录运行对应检查。修改 Go 代码后对改动文件运行 `gofmt`，再执行 `go test -count=1 ./...` 和 `go vet ./...`。针对缺陷增加能复现问题的测试。

| 改动 | 验证方式 |
| --- | --- |
| 排版、画布或字体 | `go test -count=1 -run 'TestLayoutGolden' .`；对比同一输入、宽度、字体和主题的 PNG 与 SVG |
| 主题或内置示例 | `go test -count=1 -run TestRenderBuiltinThemes ./example`；检查 `output/themes/` 下三张 PNG，另用 `-theme example/ocean.json` 验证文件导入 |
| 缓存或并发 | `go test -race ./...`；避免在并发绘制间共享 `font.Face` 或临时缓冲区 |
| 性能 | `go test -run '^$' -bench . -benchmem -count=3 .`；保持输入与字体一致，中文用例需设置 `GMD_BENCH_FONT` |
| 仅文档 | 核对相对链接、示例代码与 CLI 参数。运行文档中的相关示例，临时输出放在 `output/`，不提交生成物 |

`TestLayoutGolden` 使用内置字体比较解码后的像素。先查明差异，只有明确要改变视觉效果时才为该测试临时设置 `GMD_UPDATE_GOLDEN=1`。检查 [参考图](../../../example/layout.png) 的差异后，取消该变量并重跑测试，不能用更新参考图来掩盖回归。
