# 修复前故障复现（Docker）

## 项目与标准命令

Tool Library Service 为社区成员提供本地工具借用、归还、工具状态查询和每日活动报表能力。数据保存在进程内存中，不依赖外部数据库或在线服务。

在仓库根目录执行：

```bash
go build ./...
go run ./cmd/tool-library-server
go test ./...
```

`go build ./...` 可以成功完成。`go run ./cmd/tool-library-server` 用于启动本地 HTTP 服务。此故障由下文的测试命令稳定触发。

## 环境构建与编译

已实际执行下列 linux/amd64 命令，镜像构建和容器内编译均成功：

```bash
docker build --platform linux/amd64 -f benzhi.Dockerfile -t tool-library-service:delivery-bug005-base-amd64 .
docker run --rm --platform linux/amd64 tool-library-service:delivery-bug005-base-amd64 go build ./...
```

已实际执行下列 linux/arm64 命令，镜像构建和容器内编译均成功：

```bash
docker build --platform linux/arm64 -f benzhi.Dockerfile -t tool-library-service:delivery-bug005-base-arm64 .
docker run --rm --platform linux/arm64 tool-library-service:delivery-bug005-base-arm64 go build ./...
```

## 故障触发步骤

在仓库根目录执行：

```bash
docker run --rm --platform linux/arm64 tool-library-service:delivery-bug005-base-arm64 go test ./...
```

## 实际错误输出

```text
?   	github.com/1260124186-cc/tool-library-service-20260816/cmd/tool-library-server	[no test files]
ok  	github.com/1260124186-cc/tool-library-service-20260816/internal/domain	0.004s
--- FAIL: TestDailyActivityPropagatesAuditCloseError (0.00s)
    loan_service_test.go:55: DailyActivity() error = <nil>, want close error
--- FAIL: TestDailyActivityClosesEmptyAudit (0.00s)
    loan_service_test.go:68: OpenDailyAudit() after empty activity error = daily audit is already open
FAIL
FAIL	github.com/1260124186-cc/tool-library-service-20260816/internal/service	0.003s
ok  	github.com/1260124186-cc/tool-library-service-20260816/internal/store	0.003s
ok  	github.com/1260124186-cc/tool-library-service-20260816/internal/transport	0.004s
FAIL

exit code: 1
```

## 期望行为

管理员查询没有借用活动的日期后，后续日报查询应可以继续执行，不应显示审计仍在进行。若日报处理中的资源关闭失败，调用方应收到该关闭失败信息；有借用或归还活动的日期仍应返回正确的日报统计结果。
