# 修复前故障复现（Docker）

## 项目与标准命令

Tool Library Service 是一个供社区成员借还工具、查询可用性和日报的本地服务。在仓库根目录可执行：

```bash
go build ./...
go run ./cmd/tool-library-server
go test ./...
```

## 环境构建与编译

已在基线状态实际执行以下命令：

```bash
docker build --platform linux/amd64 -f benzhi.Dockerfile -t tool-library-service:benzhi-linux-amd64 .
docker run --rm --platform linux/amd64 tool-library-service:benzhi-linux-amd64 go build ./...
docker build --platform linux/arm64 -f benzhi.Dockerfile -t tool-library-service:benzhi-linux-arm64 .
docker run --rm --platform linux/arm64 tool-library-service:benzhi-linux-arm64 go build ./...
```

两个平台的镜像构建和容器内编译均成功，目标故障在下节命令中触发。

## 故障触发步骤

在仓库根目录执行：

```bash
GOCACHE=/private/tmp/tool-library-gocache go test ./...
```

## 实际错误输出

```text
?   	github.com/1260124186-cc/tool-library-service-20260816/cmd/tool-library-server	[no test files]
--- FAIL: TestNewLoanCopiesNotesAndSetsDueDate (0.00s)
    rules_test.go:17: loan notes were changed by caller mutation: [changed]
FAIL
FAIL	github.com/1260124186-cc/tool-library-service-20260816/internal/domain	1.600s
ok  	github.com/1260124186-cc/tool-library-service-20260816/internal/service	3.612s
--- FAIL: TestMemoryRepositoryCopiesLoanNotes (0.00s)
    memory_test.go:23: stored notes changed: [caller changed]
FAIL
FAIL	github.com/1260124186-cc/tool-library-service-20260816/internal/store	4.364s
ok  	github.com/1260124186-cc/tool-library-service-20260816/internal/transport	7.874s
FAIL
```

## 期望行为

借用申请提交后，调用方随后整理本地备注内容不应改变已创建记录、后续查询或日报中显示的原始备注；命令应成功结束。
