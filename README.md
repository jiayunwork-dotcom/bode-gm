# bode-gm

开环 Bode 稳定裕度核算工具。给定开环传递函数（多项式系数或零极点）与增益 K，计算幅值裕度 GM、相位裕度 PM、增益穿越频率 ω_c 与相位交界频率 ω_π，并判断闭环稳定性。

## 数学模型

开环传递函数表示为

```
G(s) = K * N(s) / D(s) * e^{-sL}
```

其中 `N(s)`、`D(s)` 为实系数多项式，`K` 为增益，`L` 为纯时延。频响在 `s = jω` 处求值：

- 幅值 `|G(jω)|`，单位 dB：`20*log10(|G|)`
- 相位 `∠G(jω)`，单位度

稳定性裕度定义：

- 增益穿越 `ω_c`：`|G(jω_c)| = 1`（0 dB）
- 相位裕度 `PM = ∠G(jω_c) + 180°`
- 相位交界 `ω_π`：`∠G(jω_π) = -180°`
- 幅值裕度 `GM = 1 / |G(jω_π)|`，单位 dB：`20*log10(GM)`

若无有限交界，结果明确标注"无有限穿越"而非给 0。对最小相位稳定对象，闭环稳定当且仅当两个裕度同号为正（GM>1 且 PM>0）。

## 包结构

- `internal/poly` 实系数多项式的复数求值与因式展开
- `internal/tf` 传递函数表示、`G(jω)` 求值与校验
- `internal/delay` 纯时延对相位裕度的削减关系
- `internal/sweep` 对数频率网格与 Bode 扫频
- `internal/margin` 交界搜索、裕度计算与稳定判定
- `internal/bode` Bode 数据装配入口
- `internal/params` 请求/响应结构与转换校验
- `internal/roots` Durand-Kerner 复多项式求根（RHP 计数交叉校验）
- `internal/report` 裕度结果的可读诊断
- `internal/api` HTTP API 与静态前端

## CLI 用法

```bash
# 从请求文件计算裕度
bode-gm margins -config example/plant-2p.json

# 启动 Web 服务与 API
bode-gm serve -addr :8080
```

## API 用法

```
POST /api/margins
{ "mode":"coeff", "num":[1], "den":[1,3,2,0], "gain":1, "delay":0 }
-> { "gain_crossover", "phase_crossover", "phase_margin", "gain_margin",
     "gain_margin_db", "stable", "has_gain_crossover", "has_phase_crossover" }

POST /api/bode
{ ..., "omega":[0.1,1,10] }
-> { "omega":[...], "db":[...], "deg":[...] }
```

非法输入（分母阶低于分子阶、ω 网格为空、系数为 NaN）返回 error JSON。

## 预置算例

`example/plant-2p.json`：二阶加一个积分 `G(s) = 1/((s+1)(s+2)s)`，相位裕度为正的几十度。

## 构建与测试

```bash
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
go test ./...
```
