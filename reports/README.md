# reports/ 证据目录

这里放**实际执行过**的命令输出、报告和截图，不放“应该可以”的结论。

第 11 课选择性提交的目录、原件说明和最终准入状态见 [lesson11](lesson11/README.md)。

## 当前状态

已完成第 7–11 课全部主线验证与归档；`main` 分支已启用保护（必需检查 `check`/`grade`/`verify` + 1 人批准 + `enforce_admins=true`），最近一次全绿 CI 运行见 [run 47636574335](https://github.com/HanoFleet/teamwork/actions/runs/47636574335)。根目录核心报告与证据文件如下：

| 文件 | 内容 |
| --- | --- |
| `review-01.md` | 第 8 课人工交叉评审（李同学、韩同学独立复现 SEC-01/02） |
| `review-02.md` | 第 9 课 AI 自审（规约与代码安全核对） |
| `review-03.md` | 第 9 课脚本复现 + 2026-11-30/12-01 镜像层扫描修复与 CI 验证 |
| `review-04.md` | 脚本发现前端高危依赖与 outbox 锁等待返工评审索引 |
| `review-05.md` | 告警内部接收风险取舍的人工确认评审记录（附规约与回归用例） |
| `review-07-lesson11.md` | 第七批 Codex 自审 + 脚本发现健康检查夹具误报与修复复验 |
| `risk-concurrency.md` | 高风险三查 · 并发（真 MySQL 20 并发幂等 + 历史 8 并发与重投） |
| `risk-transaction.md` | 高风险三查 · 事务（真 MySQL 审计失败回滚 + 历史出箱故障记录） |
| `risk-authz.md` | 高风险三查 · 权限（跨班 404/检索隔离 + 同班他人同形 404） |
| `gate-red-green.md` | 安全门禁先红后绿证据（假密钥退出 1 → 正常退出 0） |
| `bench.md` | 第 10 课三接口同参压测与 MySQL 空闲连接池 5→10 优化前后对照 |
| `feedback.md` | 真实使用、干净克隆实测与交叉复现反馈记录及改进去向 |
| `async-grading.md` | 第 8 课判据一 P95、判据二停 worker、观测值与复跑命令 |
| `security-precheck.md`、`security-fix-log.md`、`security-baseline.md`、`sec08-experiment.md`、`govuln-disposition.md`、`xss-page-source.md`、`e2e-playwright.md` | 第 8–9 课安全自查、修复对照、依赖审计、SEC-08 与 XSS/Playwright 证据 |
| `testing-evidence-index.md`、`lesson11/`、`test-runs/` | 第 11 课测试证据索引、66 项整改摘录、性能原始窗口与 GitHub 保护快照 |

## 目录规则

- `teacher-*/` 是 `make grade` 自动生成的隔离验收报告，已在 `.gitignore` 中忽略；需要提交时单独挑选，不整目录提交。
- `*.tmp` 是临时输出，不提交。
- 每份报告写清：执行时间、执行人、命令、实际输出、判定；失败就写失败。
- 至少保留 1 条红项，后续课次从红改到绿并保留前后证据。
- 报告里不得出现 `.env` 明文、Cookie、令牌、数据库 DSN、上传正文或绝对路径。
