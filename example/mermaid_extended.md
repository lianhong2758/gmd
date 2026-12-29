# Mermaid · 扩展示例

## 子图与跨组连线

```mermaid
flowchart TD
    subgraph Client[客户端]
        direction LR
        A[fa:fa-user 浏览器] & B[移动端]
    end
    subgraph Server[服务端]
        direction LR
        C{{网关}} ==> D[[fa:fa-server 业务服务]]
    end
    A & B --> C
    D <-->|读写| E[(MySQL)]
    D -. 缓存 .-> F[(Redis)]
    classDef storage fill:#dbeafe,stroke:#2563eb,color:#172554
    class E,F storage
    style C fill:#fef3c7,stroke:#b45309,color:#78350f
    linkStyle 0 stroke:#d97706,stroke-width:3px
```

## 流程分支

```mermaid
flowchart td
    A[/输入/] --> B{"预算;<br/>是否足够?"}
    B -- 是 --> C([生成回答]):::ok
    B -- 否 --> D>压缩内容]
    D --> C
    classDef ok fill:#dcfce7,stroke:#16a34a,color:#14532d
```

## 每周用量

```mermaid
xychart-beta
    title "请求与缓存命中"
    x-axis "日期" ["周一", "周二", "周三", "周四", "周五"]
    y-axis "请求数" 0 --> 100
    bar [45, 55, 76, 63, 90]
    line [23, 39, 61, 47, 79]
```

```mermaid
xychart horizontal
    title "延迟变化"
    x-axis [查询, 写入, 同步]
    y-axis "变化 (ms)" -10 --> 15
    bar [-6, 4, 12]
    bar [4, -8, 7]
```

## 数据关系

```mermaid
erDiagram
    USER ||--o{ REQUEST : sends
    REQUEST ||..|{ ITEM : contains
    USER {
        int id PK
        string name
    }
    REQUEST {
        int id PK
        int user_id FK
    }
    ITEM {
        int request_id PK, FK
        string content "正文"
    }
```

## 思维导图

```mermaid
mindmap
    root((长期记忆))
        a[写入]
            提取
            去重
        b[检索]
            过滤
            召回
        c[维护]
            合并
            清理
```

## 嵌套时序分支

```mermaid
sequenceDiagram
    autonumber
    participant A as 客户端
    participant B as 服务端
    loop 最多 3 次
        A->>B: 请求
        alt 命中缓存
            B-->>A: 返回缓存
        else 未命中
            opt 允许重试
                B->>B: 更新缓存
            end
            B-->>A: 返回结果
        end
    end
```
