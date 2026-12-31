# ECharts 图表

~~~echarts
{
  "title":{"text":"季度销售额","subtext":"单位 · 万元"},
  "legend":{},
  "tooltip":{"trigger":"axis"},
  "xAxis":{"type":"category","data":["Q1","Q2","Q3","Q4"]},
  "yAxis":{"type":"value"},
  "series":[
    {"name":"线上","type":"bar","stack":"sales","data":[42,62,54,85]},
    {"name":"门店","type":"bar","stack":"sales","itemStyle":{"borderRadius":4},"data":[26,31,37,40]},
    {"name":"目标","type":"line","smooth":true,"data":[80,100,110,140],"label":{"show":true,"position":"top"}}
  ]
}
~~~

~~~echarts
{
  "title":{"text":"内存占用对比"},
  "legend":{},
  "grid":{"right":112},
  "xAxis":{"type":"value"},
  "yAxis":{"type":"category","inverse":true,"data":["分配量","堆峰值","工作集峰值"]},
  "series":[
    {"name":"关闭扩展","type":"bar","showBackground":true,"itemStyle":{"borderRadius":6},"data":[131.16,210.52,305.01],"label":{"show":true,"position":"right","formatter":"{c} MiB"}},
    {"name":"LaTeX + Mermaid","type":"bar","itemStyle":{"borderRadius":6},"data":[137.24,224.56,263.36],"label":{"show":true,"position":"right","formatter":"{c} MiB"}}
  ]
}
~~~

~~~echarts
{
  "title":{"text":"流量来源","left":"center"},
  "legend":{},
  "series":{"type":"pie","radius":["36%","63%"],"label":{"formatter":"{b} {d}%"},
    "data":[{"name":"搜索","value":48},{"name":"直接访问","value":26},{"name":"推荐","value":17},{"name":"其他","value":9}]}
}
~~~

~~~echarts
{
  "title":{"text":"趋势与分布"},
  "grid":[{"left":"9%","width":"37%","top":80,"height":210},{"left":"57%","width":"37%","top":80,"height":210}],
  "xAxis":[{"data":["Jan","Feb","Mar","Apr"],"boundaryGap":false},{"type":"value","gridIndex":1}],
  "yAxis":[{},{"gridIndex":1}],
  "series":[
    {"type":"line","areaStyle":{"opacity":0.25},"data":[12,-6,8,15]},
    {"type":"scatter","xAxisIndex":1,"yAxisIndex":1,"symbolSize":12,"data":[[1,4],[3,3],[5,8],[2,6],[4,5]]}
  ]
}
~~~

~~~echarts
{
  "title":{"text":"服务质量"},
  "legend":{},
  "radar":{"indicator":[{"name":"稳定性","max":100},{"name":"性能","max":100},{"name":"易用性","max":100},{"name":"兼容性","max":100},{"name":"安全性","max":100}]},
  "series":{"type":"radar","data":[{"name":"当前","value":[95,82,77,92,84]},{"name":"上月","value":[70,65,80,70,77]}]}
}
~~~

~~~echarts
{
  "title":{"text":"任务完成情况"},
  "series":{"type":"gauge","detail":{"formatter":"{value}%"},"data":[{"name":"完成率","value":76}]}
}
~~~

~~~echarts
{
  "title":{"text":"请求量"},
  "xAxis":{"type":"category","data":["Mon","Tue","Wed","Thu"]},
  "yAxis":{"type":"category","data":["AM","PM"]},
  "visualMap":{"show":false,"min":0,"max":100,"inRange":{"color":["#e9f5ff","#77bad4","#38aa99"]}},
  "series":{"type":"heatmap","label":{"show":true,"color":"#092039"},"data":[[0,0,35],[1,0,52],[2,0,84],[3,0,22],[0,1,95],[1,1,28],[2,1,36],[3,1,67]]}
}
~~~
