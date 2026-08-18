# cronyard

本机持久化的定时调度服务。`docker compose up --build -d` 后访问 http://127.0.0.1:18106/ 。

时钟 Asia/Shanghai。状态落在 SQLite 与 WAL，进程被杀死后按下次触发时间继续恢复。

## 运行

```bash
docker compose up --build -d
# 健康探针
curl -fsS http://127.0.0.1:18106/health
# 注册作业
curl -fsS -XPOST http://127.0.0.1:18106/v1/jobs -d '{"name":"每5秒","expr":"@every 5s","command":"noop"}'
# 走一次 tick
curl -fsS -XPOST http://127.0.0.1:18106/v1/tick
```

## 构建 / 测试

```bash
go build ./...
go test ./...
go vet ./...
```
