package example_test

import (
	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/container"
	"github.com/lianhong2758/gmd/extension/echarts"
	"github.com/lianhong2758/gmd/extension/latex"
	"github.com/lianhong2758/gmd/extension/mermaid"
	"strings"
	"testing"
)

func TestAdvancedDocument(t *testing.T) {
	r, err := gmd.New(gmd.Options{Width: 1100, Strict: true, Extensions: []gmd.Extension{container.New(), echarts.New(), latex.New(), mermaid.New(), gmd.SVGFence{}}})
	if err != nil {
		t.Fatal(err)
	}
	svg := containerSVG(t, r, `Escaped \[not a link\] and ++underlined++.

\[x^2\]

:::details Details
~~~go {2,4-5} showLineNumbers
first
second
third
fourth
fifth
~~~
:::

~~~svg
<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20"><rect width="40" height="20" fill="#abcdef"/></svg>
~~~

~~~mermaid
gantt
 axisFormat %m/%d
 excludes weekends
 Work :a, 2025-03-07, 1d
 Ship :milestone, after a, 0d
~~~

~~~mermaid
mindmap
 root((Topic))
  Charts
   Pie
   Bar
  Math
   Matrix
  Text
   Index
~~~

~~~echarts
{"title":{"text":"Mixed","left":"center"},"legend":{"top":32},"xAxis":{"data":["Q1","Q2"]},"yAxis":[{},{"axisLabel":{"formatter":"{value}%"}}],"series":[{"name":"Amount","type":"bar","data":[100,200]},{"name":"Ratio","type":"line","symbol":"diamond","yAxisIndex":1,"data":[10,20]}]}
~~~

~~~echarts
{"radar":{"indicator":[{"name":"A","max":10},{"name":"B","max":10},{"name":"C","max":10}]},"series":{"type":"radar","data":[{"name":"Score","value":[2,5,8],"areaStyle":{"color":"#123abc","opacity":1}}]}}
~~~`)
	for _, token := range []string{"[not a link]", "underlined", "Details", "data:image/svg+xml;base64,", "03/10", "Topic", "Charts", "Math", "Text", "20%", "#123abc"} {
		if !strings.Contains(svg, token) {
			t.Errorf("missing %q", token)
		}
	}
	for _, token := range []string{"++", ":::details", `\[x^2\]`} {
		if strings.Contains(svg, token) {
			t.Errorf("unexpected %q", token)
		}
	}
	if strings.Count(svg, "#ffed99") != 3 {
		t.Error("expected three highlighted lines")
	}
}
