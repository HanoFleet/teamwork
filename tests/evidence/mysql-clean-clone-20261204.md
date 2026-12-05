# 干净克隆环境的 MySQL 实测记录

2026-12-04，在从 GitHub 干净克隆的隔离 Compose 环境中运行，源码提交为 `91ab837f372b6bb0d24e25bd27f35bddaffe6e64`。迁移使用单独的旧库和合成数据。以下是该次专项执行的原始 Go 测试输出。

对应第 11 课报告第 2 节数据库核查、第 4 节高风险三查和第 5 节验证结果。测试代码链接固定到实际运行的提交。

## 旧库迁移

在隔离数据库创建旧版表和一条合成成绩，连续执行两次迁移，确认原分数和评语保留，来源和版本字段符合预期。

用例：[TestRealPhase32LegacyMigration](https://github.com/HanoFleet/teamwork/blob/91ab837f372b6bb0d24e25bd27f35bddaffe6e64/backend/internal/db/phase32_migration_integration_test.go)。进程退出码为 0。

```text
=== RUN   TestRealPhase32LegacyMigration
--- PASS: TestRealPhase32LegacyMigration (5.17s)
PASS
```

## 并发写入

在真实 MySQL 上对同一逻辑调用并发写入 20 次，确认状态和审计各一条，同时检查失败写入不会留下状态记录。

用例：[TestRealObservationTransactions](https://github.com/HanoFleet/teamwork/blob/91ab837f372b6bb0d24e25bd27f35bddaffe6e64/backend/internal/audit/observation_integration_test.go)。进程退出码为 0。

```text
=== RUN   TestRealObservationTransactions
=== RUN   TestRealObservationTransactions/rollback-removes-both-fact-and-seven-column-audit
=== RUN   TestRealObservationTransactions/audit-rejection-cannot-leave-terminal-fact
=== RUN   TestRealObservationTransactions/concurrent-repeated-terminal-is-one-fact-one-audit
--- PASS: TestRealObservationTransactions (1.14s)
    --- PASS: TestRealObservationTransactions/rollback-removes-both-fact-and-seven-column-audit (0.02s)
    --- PASS: TestRealObservationTransactions/audit-rejection-cannot-leave-terminal-fact (0.02s)
    --- PASS: TestRealObservationTransactions/concurrent-repeated-terminal-is-one-fact-one-audit (0.69s)
PASS
```

## 评分回滚

在真实 MySQL 中执行教师改分。当审计写入触发外键错误时，检查评分和审计记录没有留下部分写入。

用例：[TestRealTeacherOverrideTransactions](https://github.com/HanoFleet/teamwork/blob/91ab837f372b6bb0d24e25bd27f35bddaffe6e64/backend/internal/grading/override_integration_test.go)。进程退出码为 0。

```text
=== RUN   TestRealTeacherOverrideTransactions
=== RUN   TestRealTeacherOverrideTransactions/teacher-first-null-task-and-CAS
=== RUN   TestRealTeacherOverrideTransactions/teacher-first
=== RUN   TestRealTeacherOverrideTransactions/model-first
=== RUN   TestRealTeacherOverrideTransactions/concurrent
=== RUN   TestRealTeacherOverrideTransactions/two-teachers-exactly-one-wins
=== RUN   TestRealTeacherOverrideTransactions/model-failure-preserves-teacher
=== RUN   TestRealTeacherOverrideTransactions/audit-failure-rolls-back-everything
--- PASS: TestRealTeacherOverrideTransactions (5.68s)
    --- PASS: TestRealTeacherOverrideTransactions/teacher-first-null-task-and-CAS (0.10s)
    --- PASS: TestRealTeacherOverrideTransactions/teacher-first (1.30s)
    --- PASS: TestRealTeacherOverrideTransactions/model-first (1.31s)
    --- PASS: TestRealTeacherOverrideTransactions/concurrent (1.64s)
    --- PASS: TestRealTeacherOverrideTransactions/two-teachers-exactly-one-wins (0.93s)
    --- PASS: TestRealTeacherOverrideTransactions/model-failure-preserves-teacher (0.12s)
    --- PASS: TestRealTeacherOverrideTransactions/audit-failure-rolls-back-everything (0.05s)
PASS
```
