# 工具借用服务 Docker 说明

Tool Library Service 为社区成员提供本地工具借用、归还、状态查询和活动报表能力。服务使用进程内存保存数据，不依赖外部数据库或在线服务。

## 本地标准命令

在仓库根目录执行：

```bash
go build ./...
go run ./cmd/tool-library-server
go test ./...
```

服务监听容器端口 `8080`。启动后可用 `curl http://127.0.0.1:8080/healthz` 检查健康状态，并用 `curl http://127.0.0.1:8080/tools/tool-drill/availability` 检查真实工具 API。

## 固定工具链

`go.mod` 固定使用 Go `1.26.0` 语言版本，`benzhi.Dockerfile` 使用 `golang:1.26.2-bookworm`，并设置 `GOTOOLCHAIN=local`，确保容器使用镜像内的固定工具链。Dockerfile 会先执行 `go mod download`，再复制源码并在容器构建阶段执行 `go build ./...`。

## 双架构脚本验收

脚本从仓库根目录接收平台参数，实际依次构建镜像、在容器内执行 `go build ./...`、启动服务，并请求健康接口和工具状态接口：

```bash
./build_benzhi_docker.sh linux/amd64
./build_benzhi_docker.sh linux/arm64
```

脚本使用的 Dockerfile 是 `benzhi.Dockerfile`，镜像名和容器名由脚本根据平台生成。

## 手工 Docker 验收

```bash
docker build --platform linux/amd64 -f benzhi.Dockerfile -t tool-library-service:manual-amd64 .
docker run --rm --platform linux/amd64 tool-library-service:manual-amd64 go build ./...
docker run --rm --platform linux/amd64 -p 18080:8080 tool-library-service:manual-amd64
```

另一个平台只需将命令中的 `linux/amd64` 改为 `linux/arm64`，并使用不同的宿主机端口避免冲突。服务运行后可执行：

```bash
curl --fail http://127.0.0.1:18080/healthz
curl --fail http://127.0.0.1:18080/tools/tool-drill/availability
docker run --rm --platform linux/amd64 tool-library-service:manual-amd64 go test ./...
```

通过标准是 Docker 构建退出码为 0，容器内 `go build ./...` 和 `go test ./...` 退出码为 0，服务能启动，并且健康接口及工具状态 API 返回成功的 JSON 响应。
