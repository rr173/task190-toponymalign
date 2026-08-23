# task190-toponymalign 历史地图地名对齐证据复核台

面向历史地理研究者：审查旧地图上的地名转写、相邻地物与行政关系，确认其对应的现代地点，并记录不确定或多解情况。系统生成候选对齐（名称变体、层级连续性、邻接一致性三因子评分），研究者接受、拒绝或标为待考；已接受决定构成地图索引版本，目录更新或新证据创建修订索引。

## 标准命令

```bash
# 构建
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...

# 静态检查
CGO_ENABLED=0 GOTOOLCHAIN=local go vet ./...

# 单元测试
CGO_ENABLED=0 GOTOOLCHAIN=local go test ./...

# 自检（创建数据→候选→复核→索引→修订→重启恢复，退出码 0 为通过）
CGO_ENABLED=0 GOTOOLCHAIN=local go run ./cmd/toponymalign --smoke-test --db /tmp/task190.db

# 启动服务
CGO_ENABLED=0 GOTOOLCHAIN=local go run ./cmd/toponymalign --addr :8080 --db ./toponymalign.db
```

## 核心实体与状态机

| 实体 | 状态机 |
|---|---|
| 地图条目 | 待转写 → 待匹配 → 存在歧义 → 已对齐 → 已封存 |
| 现代地点 | 可用 / 别名冲突 → 已合并 / 已停用 |
| 对齐候选 | 待复核 / 强匹配 / 弱匹配 → 已接受 / 已拒绝 |
| 地图索引 | 草案 → 待发布 → 已发布 → 修订中 → 已替代 |

## 持久化

SQLite（`modernc.org/sqlite`，纯 Go 无 CGO）。表：`map_entries`、`map_entry_transcripts`、`admin_levels`、`adjacency_clues`、`modern_places`、`place_aliases`、`place_adjacencies`、`align_candidates`、`review_decisions`、`disputes`、`map_indexes`、`index_entries`。条目按指纹幂等导入；候选同条目唯一已接受（部分唯一索引）；索引快照不可变。

## API 一览（前缀 /api）

| 能力 | 入口 |
|---|---|
| 导入/列表/详情地图条目 | POST /api/map-entries，GET /api/map-entries，GET /api/map-entries/{id} |
| 追加转写/层级/邻接 | POST /api/map-entries/{id}/transcripts、/admin-levels、/clues |
| 生成候选 | POST /api/map-entries/{id}/generate |
| 现代地点 CRUD/别名/邻接/合并/停用 | /api/places 系列 |
| 候选查询/复核/证据 | GET /api/candidates、GET /api/candidates/{id}、POST /api/candidates/{id}/review、GET /api/candidates/{id}/evidence |
| 争议 | GET /api/disputes、GET /api/disputes/{id}、POST /api/disputes/{id}/resolve |
| 索引 | POST /api/indexes、GET /api/indexes、GET /api/indexes/{id}、POST /api/indexes/{id}/publish、/revise、GET /api/indexes/{id}/diff |
| 系统 | GET /api/stats、GET /api/health |

## 目录结构

```
env/
├── cmd/toponymalign/main.go        # 入口：--addr --db --smoke-test
├── internal/
│   ├── model/                      # 实体与状态
│   ├── store/                      # SQLite 迁移与 CRUD
│   ├── mapentry/                   # 地图条目领域
│   ├── directory/                  # 现代地点目录领域
│   ├── candidate/                  # 候选生成与三因子评分
│   ├── evidence/                   # 证据核对
│   ├── index/                      # 索引发布/修订/差异
│   ├── dispute/                    # 争议
│   ├── service/                    # 编排层
│   ├── httpapi/                    # HTTP 层
│   └── smoke/                      # 自检
└── Dockerfile / benzhi.Dockerfile  # 双架构容器
```
