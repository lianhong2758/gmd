::: hero RosmBot · 运行概览 {background="#194981" padding=28}
系统自检　 /　 Windows 11　 /　 AMD64
:::

:::: grid {columns=3 gap=16 minWidth=196}
::: stat 系统 CPU {value="24.3%" accent="#3269d5" background="#edf4ff" color="#203659"}
:::
::: stat 物理内存 {value="59.4%" accent="#07877e" background="#e7f8f4" color="#10463d"}
:::
::: stat 磁盘占用 {value="75.0%" accent="#7856c5" background="#f3effe" color="#35205e"}
:::
::::

:::: row {gap=18}
::: card 流量来源 {width="44%" align=center}
~~~echarts
{"series":{"type":"pie","radius":["43%","72%"],"data":[{"value":60,"name":"API"},{"value":40,"name":"Bot"}]}}
~~~
:::
::: card 内存与存储 {width="56%" valign=middle}

| 资源 | 已用 | 总量 |
| --- | ---: | ---: |
| 内存 | 19 GiB | 32 GiB |
| 本地卷 | 750 GiB | 1 TiB |

**采样周期**　10 秒
:::
::::

::: progress 数据同步 {value=72 accent="#14856b"}
:::

:::: box {padding=22 border="#98aec8" radius=16}
::: badge 运行中 {background="#d6f3e7" color="#115943"}
:::

::: center
**所有服务已就绪**
:::
::::

:::: row
::: col {width="38%"}
**排版示例**

- 支持列表
- 支持 $E=mc^2$
:::
::: col
~~~mermaid
flowchart LR
  A[Collect] --> B[Render] --> C[Send]
~~~
:::
::::

::: info 关于自检
此处使用示例数据。容器内可以使用 **加粗**、链接和行内公式。
:::
