# 修复前故障复现（Docker）

## 项目与标准命令
Tool Library Service 是社区工具借用服务，提供借用、归还、工具可用性和成员摘要查询。

在仓库根目录可执行以下标准命令：

```bash
go build ./...
go run ./cmd/tool-library-server
go test ./...
```

## 环境构建与编译
已在两个目标平台实际构建镜像，并在各自容器中执行 `go build ./...`，均成功：

```bash
docker build --platform linux/amd64 -f benzhi.Dockerfile -t tool-library-service:benzhi-linux-amd64 .
docker run --rm --platform linux/amd64 tool-library-service:benzhi-linux-amd64 go build ./...

docker build --platform linux/arm64 -f benzhi.Dockerfile -t tool-library-service:benzhi-linux-arm64 .
docker run --rm --platform linux/arm64 tool-library-service:benzhi-linux-arm64 go build ./...
```

## 故障触发步骤
在仓库根目录执行以下命令：

```bash
docker build --platform linux/arm64 -f benzhi.Dockerfile -t tool-library-service-bug003-base-arm64 .
docker run --rm --platform linux/arm64 tool-library-service-bug003-base-arm64 go test ./...
```

## 实际错误输出
```text
?   	github.com/1260124186-cc/tool-library-service-20260816/cmd/tool-library-server	[no test files]
--- FAIL: TestValidateLoanRequestRejectsInvalidDays (0.00s)
    rules_test.go:26: ValidateLoanRequest() accepted zero days
FAIL
FAIL	github.com/1260124186-cc/tool-library-service-20260816/internal/domain	0.002s
--- FAIL: TestCreateLoanRejectsInvalidDurationBeforeRepositoryAccess (0.00s)
    loan_service_test.go:65: CreateLoan() error = <nil>, want invalid loan
FAIL
FAIL	github.com/1260124186-cc/tool-library-service-20260816/internal/service	0.021s
ok  	github.com/1260124186-cc/tool-library-service-20260816/internal/store	0.026s
ok  	github.com/1260124186-cc/tool-library-service-20260816/internal/transport	0.029s
FAIL
=== exit 1 ===
```

## 期望行为
当借用天数为 0 或超出允许范围时，系统应明确拒绝请求，不创建借用记录，工具应保持可用。合法借用天数的借用、归还和查询行为应保持可用。
