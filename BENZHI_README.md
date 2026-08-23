# task190-toponymalign 评测说明

## 项目定位

历史地图地名对齐证据复核台：为历史地理研究者提供旧地图地名与现代地点目录的证据化对齐决策与索引发布能力。

## 标准命令与门禁

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go run ./cmd/toponymalign --smoke-test --db /tmp/task190.db
```

`--smoke-test` 契约：真实创建条目/地点 → 生成候选 → 复核接受/拒绝 → 发布索引 v1 → 目录更新修订 v2 → 差异比对 → 关闭并重开同一数据库验证重启恢复，全部通过以 0 退出。

## API 形态

HTTP 服务，路由前缀 `/api`，JSON 进出。健康检查 `GET /api/health`，统计 `GET /api/stats`。

## Docker 双架构

```bash
bash build_benzhi_docker.sh <镜像名> linux/amd64
bash build_benzhi_docker.sh <镜像名> linux/arm64
```

`ENTRYPOINT` 为二进制，`CMD ["--smoke-test"]`；`docker run <镜像>` 默认执行自检并以 0 退出。

## 持久化

SQLite（modernc.org/sqlite v1.52.0，纯 Go 无 CGO）；`--db` 指定数据库文件，重启后所有实体、决定与索引快照可恢复。
