# 流程图绘制测试

## 01　文件处理

```mermaid
flowchart LR
    src((输入)) --- read[读取文件] --> parse(解析内容) --> save([保存结果])
```

## 02　订单分流

```mermaid
flowchart TD
    order([提交订单]) --> pay{支付状态}
    pay -->|成功| ship[安排发货]
    pay -->|待支付| wait[提醒付款]
    pay -->|已取消| close[释放库存]
    ship --> log([记录状态])
    wait --> log
    close --> log
```

## 03　构建依赖

```flowchart
graph BT
    api[接口测试] --> report(汇总结果)
    unit[单元测试] --> report
    lint[静态检查] --> report
    report --> release([发布候选版本])
```

## 04　消息回传

```mermaid
graph RL
    server[服务端] -->|推送| gateway(网关) -.->|通知| client([客户端])
```

## 05　设备重连

```mermaid
flowchart TB
    %% 连接失败时返回等待状态
    start([启动]) --> delay[等待连接] --> check{连接成功?}
    check -->|是| ready((在线))
    check -.->|否| delay
```

## 06　缓存查询

```mermaid
flowchart TD
    query([查询]) --> cache{缓存命中?}
    cache -->|否| db[读取数据库]
    db --> store[更新缓存] --> result([返回结果])
    cache -->|是| result
```

