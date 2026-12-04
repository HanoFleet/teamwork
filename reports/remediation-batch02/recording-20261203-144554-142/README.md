# 2026-12-03 录屏验证证据

录屏基线为 `ca46b1c417a54b1c036e5aee080f7a605ad76542`。采集工作树含未提交的 `scripts/secret_scan_exceptions.json` 改动。安全门禁的退出状态适用于该录屏配置。这里保留收据与脱敏范围，生效配置以各自提交树为准。

首次 MySQL 并发命令未正确传递参数，未进入用例。修正参数后并发用例通过。教师覆写回滚是另一条独立命令。

原件来自录屏工作树的同名目录。两份 11 月 30 日补充日志来自提交材料快照 `lesson11-submission/reports/test-runs/`。执行计划日志保留了原采集判据的列偏移问题及后续按列名复核的结论。语句覆盖率日志保留集成测试 SKIP。

| 文件 | 原件 SHA-256 | 归档处理 |
| --- | --- | --- |
| [mysql-query-plans.log](../../test-runs/mysql-query-plans.log) | `18a79b735cb421c2370025e54d244c6c714e97d2f4cc7684df7a2ffcc96c189f` | 原件逐字节保留 |
| [grading-retrieval-coverage.log](../../test-runs/grading-retrieval-coverage.log) | `94a64f1e3ea59cbd5e9ef7148eac0e78913bb41b3bcd48e77257d7ccde1dfaac` | 原件逐字节保留 |
| [make-check.console.log](make-check.console.log) | `0e01563c463046ebc6625dc8a30e72f288cc291cb8a106b49c42e21ec28c4790` | 转换为 UTF-8，将 evidence 绝对路径改为仓库相对路径 |
| [make-check-security.console.log](make-check-security.console.log) | `49837c72823ac1276395b86afdb6b418964cffe167f70a11aa1b7129630cbbe6` | 转换为 UTF-8，将 evidence 绝对路径改为仓库相对路径 |
| [mysql-concurrency.console.log](mysql-concurrency.console.log) | `2d7a16ab26c72437e4ab3b989bf84e2fc97c0b3779f877cc1717749f45cac65b` | 仅从 UTF-16 转为 UTF-8 |
| [mysql-concurrency-retry.console.log](mysql-concurrency-retry.console.log) | `4bebce7f9e51b79379ac14b3064500c99fc104a144ccdc62729d1dbdefcb6c9a` | 仅从 UTF-16 转为 UTF-8 |
| [mysql-rollback.console.log](mysql-rollback.console.log) | `83202efca818508f5118dae795afd69697a936e63fb6a99127e1c88dca73f86c` | 仅从 UTF-16 转为 UTF-8 |
| [results.json](gate-check-1796280546893708100/results.json) | `0699428c8178f2c9bc403250fc5107216f50e3587775fff620afd340d0f180f1` | 移除绝对工具路径及本地制品清单位置。步骤日志字段仅保留原文件名 |
| [results.json](gate-security-1796281593544830000/results.json) | `1899c7b26baf9a868a2514c27f0180e7f82ab4eab744db5a2aa05ab83c45ad8f` | 移除绝对工具路径及本地制品清单位置。步骤日志字段仅保留原文件名 |
| [dependency-audit.log](gate-security-1796281593544830000/dependency-audit.log) | `ba2f891c50111176c9a231bbb52d2996dc25558d6dcdf3b54caa65cfbbe1c670` | 仅摘录两条 npm 审计计数及 Go 审计结论，省略全量制品扫描明细与工具路径 |

收据中的步骤日志名称用于核对原始执行。随报告交付的是本页列出的最小证据集。
