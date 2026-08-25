基于 Go 实现的 PlasmaEtch 项目，一款面向晶圆等离子刻蚀腔室的设备联控服务。

服务协调晶圆批次、腔室抽气、工艺气体、射频点火、光谱终点、腔室清洁和共享尾气处理，并用本地事件文件保留可恢复证据。

运行：

```text
go run ./cmd/plasmaetch -addr 127.0.0.1:21233 -data ./runtime
```

健康检查位于 `/healthz`，业务查询入口包括 `/api/operations`、`/api/equipment`、`/api/interlocks` 和 `/api/incidents`。
