# 七类核查

| 类别 | 核查问题及方法 | 证据 |
| --- | --- | --- |
| 接口 | 非法参数 400、未登录 401、跨班与不存在同形 404，核对实际路由用例 | [用例](../../apitest/cases/) · [运行输出](acceptance/integration.log) |
| 业务逻辑 | 提交幂等、异步状态与教师复核，逐条对照规约和状态断言 | [规约](../../openspec/specs/async-grading/spec.md) · [集成](acceptance/integration.log) |
| 数据库 | 事务回滚、出箱和并发锁边界，核对真实 MySQL 断言 | [事务](../risk-transaction.md) · [锁](acceptance/mysql-locks.log) |
| 公共函数 | 空值与边界用现有 Go 用例核对。独立覆盖率检查为 WAIVED | [评分单测](../../backend/internal/grading/score_test.go) · [验收结果](acceptance/make_check.json) |
| 错误处理 | 依赖不可用和恢复、重投及终态，用故障断言核对 | [集成](acceptance/integration.log) |
| 安全 | 拒绝越权、密钥及依赖风险，用 HTTP、浏览器及扫描结果核对 | [安全证据](security/README.md) |
| 性能 | 核对 P95、有效吞吐、错误率及实验版本 | [性能与原件](performance/README.md) |
