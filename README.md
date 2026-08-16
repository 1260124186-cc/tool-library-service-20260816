# Tool Library Service

Tool Library Service 是一个本地运行的社区工具借用服务。社区成员可以借出可用工具、归还工具，并通过成员摘要和工具状态接口查看当前借用情况。

## 业务角色

- 社区成员：提交借用和归还请求，查看自己的借用摘要。
- 管理员：通过工具状态和每日活动报表了解工具流转情况。

## 核心功能

1. 借用工具：校验成员、工具状态和借用天数，创建借用记录并把工具标记为借出。
2. 归还工具：查找未归还记录，记录归还时间并恢复工具可用状态。
3. 查询与报表：查询成员的借用摘要、单个工具的可借状态，以及指定日期的借还活动。

数据保存在进程内存中，服务不依赖外部数据库或在线服务，适合本地演示和测试。

## API

- `GET /healthz`
- `POST /loans`，请求体：`{"member_id":"member-001","tool_id":"tool-drill","days":7,"notes":["周末维修"]}`
- `POST /returns`，请求体：`{"loan_id":"loan-..."}`
- `GET /members/{memberID}/summary`
- `GET /tools/{toolID}/availability`
- `GET /reports/daily?date=2026-08-16`
