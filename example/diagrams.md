# 订单服务

## 请求时序

```mermaid
sequenceDiagram
    autonumber
    participant U as 客户端
    participant S as 订单服务
    participant DB as 数据库
    U->>+S: 提交订单
    S->>S: 校验参数
    S->>+DB: 写入订单
    DB-->>-S: 返回订单号
    Note over S,DB: 订单已持久化
    S-->>-U: 创建成功
```

## 交付计划

```mermaid
gantt
    dateFormat YYYY-MM-DD
    axisFormat %m-%d
    section 开发
    接口设计 :done, spec, 2026-12-01, 3d
    服务实现 :active, api, after spec, 5d
    客户端联调 :client, 2026-12-06, 5d
    section 发布
    集成测试 :crit, test, after api client, 3d
    上线 :milestone, launch, after test, 0d
```

## 订单状态

```mermaid
flowchart LR
    A([提交订单]) --> B[校验参数] --> C[写入订单] --> D([创建成功])
```


## 订单模型

```mermaid
classDiagram
    class Order {
        +String id
        +String status
        +submit()
        +cancel()
    }
    class OrderItem {
        +String product
        +int quantity
        +subtotal()
    }
    class Payment {
        +String currency
        +pay()
    }
    Order "1" *-- "*" OrderItem : 包含
    Order --> Payment : 支付
```

## 支付状态

```mermaid
stateDiagram-v2
    state "待付款" as Pending
    state "已付款" as Paid
    state "已取消" as Cancelled
    [*] --> Pending
    Pending --> Paid : 支付成功
    Pending --> Cancelled : 超时
    Paid --> [*]
    Cancelled --> [*]
```

## 支付渠道

```mermaid
pie showData title 本月订单分布
    "移动支付" : 540
    "银行卡" : 280
    "账户余额" : 140
    "其他" : 40
```
