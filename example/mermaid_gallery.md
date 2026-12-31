# Release dashboard

![Build status](release.svg =320x)

## Throughput

~~~mermaid
---
config:
  xyChart:
    showDataLabel: true
    showDataLabelOutsideBar: true
  themeVariables:
    xyChart:
      plotColorPalette: "#2364b5, #0b8475"
---
xychart horizontal
    title "Completed jobs per hour"
    x-axis [Build, Test, Deploy]
    bar "Previous" [94, 65, 37]
    bar "Current" [115, 89, 54]
~~~

## Milestones

~~~mermaid
timeline
    title Delivery history
    section Prototype
    Jan : First design : Agree on scope
    Feb : Local build
        : First integration test
    section Release
    Mar : Public preview
    Apr : Stable release
~~~

## Developer experience

~~~mermaid
journey
    title From checkout to release
    section Local
        Install tools: 3: Developer
        Build project: 5: Developer
    section CI
        Review changes: 4: Developer, Reviewer
        Sign artifacts: 2: Release manager
~~~

## Work queue

~~~mermaid
kanban
    todo[Planned]
        a[New platform]
        b[Examples]
    doing[Active]
        c[Integration]
    done[Complete]
        d[Unit tests]
        e[Benchmarks]
        f[Docs]
~~~

## Protocol

~~~mermaid
---
title: Frame header
---
packet
0-7: "Version"
8-15: "Flags"
16-31: "Payload length"
+32: "Request ID"
+16: "Status"
+16: "Checksum"
~~~

## Priorities

~~~mermaid
quadrantChart
    title Release backlog
    x-axis Low effort --> High effort
    y-axis Low impact --> High impact
    quadrant-1 Plan
    quadrant-2 Do first
    quadrant-3 Delegate
    quadrant-4 Defer
    Examples: [0.2, 0.7]
    Integration: [0.8, 0.8]
    Cleanup: [0.3, 0.2]
    Redesign: [0.65, 0.35]
~~~

## Quality

~~~mermaid
---
title: Quality scores
---
radar-beta
    axis a[Speed], b[Memory], c[Coverage], d[Usability], e[Stability]
    curve v1[Previous]{70, 55, 78, 60, 80}
    curve v2[Current]{85, 72, 88, 82, 94}
    max 100
~~~

## Build time

~~~mermaid
treemap-beta
"Compile"
    "Core": 32
    "Plugins": 24
"Check"
    "Tests": 25
    "Lint": 12
    "Package": 7
~~~

## Version history

~~~mermaid
gitGraph
    commit id: "Init"
    branch feature
    commit id: "SVG"
    checkout main
    commit id: "Docs"
    merge feature tag: "v1.1"
    commit id: "Publish"
~~~

## Request distribution

~~~mermaid
sankey
Web,Cache,65
Web,Worker,15
API,Worker,20
Cache,Served,65
Worker,Served,30
Worker,Retry,5
~~~
