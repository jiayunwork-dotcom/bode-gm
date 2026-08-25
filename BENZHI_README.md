# bode-gm：基于 Go 实现的开环 Bode 稳定裕度核算 Web 服务与 CLI

bode-gm 给定传递函数系数（或零极点）与增益 K，通过 HTTP API（POST /api/bode、POST /api/margins）和 CLI 子命令计算幅值裕度、相位裕度、穿越频率与闭环稳定性判定。

## 用法

```bash
# 命令行计算裕度
bode-gm margins -config example/plant-2p.json

# 启动 Web 界面与 API（默认 :8080）
bode-gm serve
```

浏览器打开 `http://localhost:8080` 即可加载预置算例并绘制 Bode 图，裕度读数来自后端 `/api/margins`。

## 构建

```bash
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
go test ./...
```
