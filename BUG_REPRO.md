# 修复前故障复现（Docker）

## 项目与标准命令
Tool Library Service 是一个社区工具借用服务，提供借用、归还、工具可用性和成员借用摘要等接口。在仓库根目录可执行以下标准命令：

```bash
go build ./...
go run ./cmd/tool-library-server
go test ./...
```

## 环境构建与编译
已实际执行以下 linux/amd64 命令，镜像构建和容器内编译均成功：

```bash
docker build --platform linux/amd64 -f benzhi.Dockerfile -t tool-library-bug001-base:amd64 .
docker run --rm --platform linux/amd64 tool-library-bug001-base:amd64 go build ./...
```

已实际执行以下 linux/arm64 命令，镜像构建和容器内编译均成功：

```bash
docker build --platform linux/arm64 -f benzhi.Dockerfile -t tool-library-bug001-base:arm64 .
docker run --rm --platform linux/arm64 tool-library-bug001-base:arm64 go build ./...
```

## 故障触发步骤
在仓库根目录执行以下命令：

```bash
docker run --rm --platform linux/arm64 tool-library-bug001-base:arm64 go test ./...
```

## 实际错误输出
```text
?   	github.com/1260124186-cc/tool-library-service-20260816/cmd/tool-library-server	[no test files]
ok  	github.com/1260124186-cc/tool-library-service-20260816/internal/domain	0.002s
--- FAIL: TestCreateLoanRejectsUnknownTool (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered, repanicked]
[signal SIGSEGV: segmentation violation code=0x1 addr=0x20 pc=0x12897c]

goroutine 8 [running]:
testing.tRunner.func1.2({0x15c2e0, 0x2c8dd0})
	/usr/local/go/src/testing/testing.go:1974 +0x1a0
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1977 +0x318
panic({0x15c2e0?, 0x2c8dd0?})
	/usr/local/go/src/runtime/panic.go:860 +0x12c
github.com/1260124186-cc/tool-library-service-20260816/internal/service.(*LoanService).CreateLoan(0x1a9331e63f30, {0x198c40, 0x2fa3a0}, {{0x188bf1, 0xa}, {0x187ed2, 0x7}, 0x2, {0x0, 0x0, ...}})
	/workspace/internal/service/loan_service.go:39 +0xec
github.com/1260124186-cc/tool-library-service-20260816/internal/service.TestCreateLoanRejectsUnknownTool(0x1a9331f18488)
	/workspace/internal/service/loan_service_test.go:40 +0x310
testing.tRunner(0x1a9331f18488, 0x195c48)
	/usr/local/go/src/testing/testing.go:2036 +0xc4
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:2101 +0x3a8
FAIL	github.com/1260124186-cc/tool-library-service-20260816/internal/service	0.006s
--- FAIL: TestMissingToolIsNotReportedAsFound (0.00s)
    memory_test.go:48: GetTool() = (<nil>, true), want (nil, false)
FAIL
FAIL	github.com/1260124186-cc/tool-library-service-20260816/internal/store	0.001s
ok  	github.com/1260124186-cc/tool-library-service-20260816/internal/transport	0.002s
FAIL
```

## 期望行为
提交不存在的工具编号时，借用请求应返回明确的未找到结果，接口不应异常中断，也不应创建借用记录或改变已有工具状态。
