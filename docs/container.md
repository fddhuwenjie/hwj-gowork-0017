# 容器说明

仓库已包含以下固定环境文件，不可覆盖：

- `Dockerfile`
- `benzhi.Dockerfile`（与 Dockerfile 逐字一致）
- `.dockerignore`
- `build_docker.sh`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`
- `.go-annotation-env.json`

构建命令：

```bash
./build_docker.sh        # linux/amd64
./build_benzhi_docker.sh # linux/arm64
```

运行容器时使用无网络模式，服务监听 8080 端口。
