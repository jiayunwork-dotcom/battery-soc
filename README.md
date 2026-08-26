# battery-soc — 电池荷电状态估算 HTTP 服务与 CLI

用户给出额定容量、初始 SOC 与电流采样，核算库仑积分 SOC；端电压经 OCV 反查后由 EKF 修正漂移。充电使 SOC 上升、放电下降；往返效率使闭环 SOC 低于无效率路径。Peukert 放电律只在 |I|≠I_ref 时改有效容量；静置不改 SOC，端电压按时间常数回 OCV。热补偿改变有效容量与内阻，循环与日历老化相乘得到 SOH。提供无前端的 HTTP API，以及读取电流日志的 CLI。

## 构建与运行

```sh
go build -o battery-soc .
./battery-soc serve -addr :8080
./battery-soc -input example/current_log.csv -capacity 50
go test ./...
```

未提供 `-input` 且未通过管道传入数据时，CLI 以用法错误（退出码 2）结束。

## HTTP

- `GET /api/health` — `{"status":"ok"}`
- `POST /api/soc` — JSON 电流采样，返回库仑积分 SOC；容量非正或采样非法时 HTTP 422
- `POST /api/ekf` — 电流采样加端电压，用 OCV 反查作测量更新 EKF；电压条数与采样不一致或未知化学体系时 HTTP 422

`POST /api/soc` 请求：

```
{
  "capacity_ah": 50,
  "init_soc": 50,
  "samples": [{"dt": 0.5, "current": 10}, {"dt": 1.0, "current": -8}]
}
```

`dt` 为步长（小时），`current` 为正表示充电、为负表示放电。

`POST /api/ekf` 在同样的采样上附带 `voltages`（伏）和可选 `chemistry`（`nmc` 或 `lifepo4`）。

空请求体返回 HTTP 400。

## CLI 参数

| 参数         | 说明                                      | 默认值 |
| ------------ | ----------------------------------------- | ------ |
| `-input`     | 电流日志 CSV 路径（省略则读 stdin）       | 空     |
| `-capacity`  | 电池额定容量（Ah）                        | 50     |

子命令 `serve [-addr :8080]` 启动 HTTP。

## 输入格式（CSV）

两列 `dt,current`，可带表头：

```
dt,current
0.5,10
0.5,-5
```

## 估算方法

- **库仑计数**：对 `I·dt / C` 积分得到 SOC，充放电效率会使往返后 SOC 低于无效率路径。
- **EKF**：预测步用库仑模型，测量步用 OCV 反查 SOC 修正；P 随增益更新。
- **热耦合**：电芯温度改变有效容量与内阻，同一 Ah 吞吐量下 SOC 增量随之变化。
- **SOH**：循环放电容量比与 Arrhenius 温度加速。

## 许可证

MIT — 见 [LICENSE](./LICENSE)。
