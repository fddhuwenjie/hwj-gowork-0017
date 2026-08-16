# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0017`
- 项目名称：实验室冻存架位调拨服务
- 项目说明：实验室冻存架位调拨服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0017:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0017:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0017:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 实验室冻存架位调拨服务

基于 Go 标准库实现的实验室冻存架位调拨服务，管理冰箱、冻存架、架位和样品，支持样品入位、同冰箱移位、跨冰箱调拨、临时锁定位和查询空闲架位。

## 功能特性

- 样品入位：每个架位只能容纳一个样品，样品不能重复入位。
- 同冰箱移位：在同一冰箱内移动样品到空闲架位。
- 跨冰箱调拨：原子地释放原架位并占用目标架位，目标架位被占用或锁定时不会留下半完成状态。
- 临时锁定位：支持架位锁定，到期后基于可注入时钟自动视为可用。
- 并发安全：内存存储使用互斥锁保证并发安全，跨冰箱调拨在单个锁内完成。
- 标准库 HTTP JSON 接口，无外部依赖。

## 目录结构

```
.
├── cmd/server/main.go              # 服务入口
├── internal/domain/models.go      # 领域模型
├── internal/clock/clock.go        # 可注入时钟
├── internal/storage/memory.go     # 并发安全内存存储
├── internal/service/lab_service.go# 业务服务层
├── internal/httpapi/handler.go    # HTTP JSON API
├── internal/service/lab_service_test.go
├── docs/API.md                    # API 文档
├── docs/design.md                 # 设计说明
├── docs/container.md              # 容器说明
└── examples/curl.md               # 示例请求
```

## 快速开始

```bash
go test ./...
go vet ./...
go build ./...
go run ./cmd/server
```

服务默认监听 `:8080`。

## API 摘要

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/samples` | 创建样品并放入指定架位 |
| POST | `/api/samples/{id}/move` | 同冰箱移位 |
| POST | `/api/samples/{id}/transfer` | 跨冰箱调拨 |
| POST | `/api/positions/{id}/lock` | 锁定架位 |
| GET  | `/api/positions/available?fridge_id=F1` | 查询空闲架位 |
| GET  | `/api/positions` | 列出所有架位 |
| GET  | `/api/samples/{id}` | 获取样品信息 |

详细接口见 `docs/API.md`，curl 示例见 `examples/curl.md`。

## 测试与质量

```bash
go test -race ./...
go vet ./...
go build ./...
```

测试覆盖原子调拨、冲突回滚、锁定到期和并发占位。

## 容器说明

仓库中已包含 `Dockerfile`、`benzhi.Dockerfile`、`.dockerignore`、`build_docker.sh`、`build_benzhi_docker.sh` 和 `BENZHI_README.md`，支持 `linux/amd64` 与 `linux/arm64` 构建及无网络离线运行。构建与运行说明见 `docs/container.md`。这些固定环境文件不可被本生成器覆盖。
