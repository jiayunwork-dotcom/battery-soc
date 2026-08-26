# battery-soc：Go 储能电池荷电状态核算，HTTP serve 与电流日志 CLI

用户给出额定容量、初始 SOC 与电流采样（步长 dt、电流 I），核算库仑积分 SOC；端电压经 OCV 反查后由 EKF 修正漂移。必须同时成立：充电 I>0 使 SOC 上升、放电下降；往返效率使闭环 SOC 低于无效率路径；Peukert 只在放电且 |I|≠I_ref 时改有效容量，I=I_ref 时与额定 Ah 一致；静置 I=0 不改 SOC，端电压按时间常数回 OCV。同一 Ah 在更高放电倍率下 SOC 跌得更多。热补偿改变有效容量与内阻；循环与日历老化相乘得到 SOH。

## 构建 / 运行 / 测试

```text
go build ./...
go run . serve -addr :8080
go run . -input example/current_log.csv -capacity 50
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
