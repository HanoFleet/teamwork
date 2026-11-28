# 本地验收与正式交付准入

| 课内要求 | 证据和结果 |
| --- | --- |
| 同版双门禁 | [make check](make_check.json) 和 [make check-security](make_check_security.json) 均退出 0，源码清单 SHA-256 为 `36f0880efc430c30c933a0a5ee067c03654888c9fcc5f0db68b19bcddb7b4d42`。两份 JSON 是原始收据的安全字段摘录。 |
| 真实接口、异步和性能阈值 | [集成原件](integration.log)，20 次入队 P95 116.5 ms，低于 500 ms。 |
| 并发、事务、权限三查 | [原并发记录](../../risk-concurrency.md)、[原事务记录](../../risk-transaction.md)、[原权限记录](../../risk-authz.md)，配合隔离真库的 [锁断言原件](mysql-locks.log) 与集成结果。 |
| 规约和连接池 | [OpenSpec 严格校验](openspec-strict.log) 与 [真实连接池原件](mysql-pool.log)。 |
| 整改统计 | [66 项状态摘录](delivery-status.json)。R042、R047 待远端证据；覆盖率子项 WAIVED。 |

从仓库根使用 README 的隔离环境说明。门禁命令为 `make check` 和 `make check-security`。仓库的 `check` Actions job 顺序执行这两个步骤。正式候选的同次远端运行、PR 审核、main 生效保护和失败合入拦截尚待验收。管理员登记的是实际 PR 上报的 job 检查名称。

六节报告在 [仓库根](../../../report.md)。本地提交是送审版本。正式录屏下载链接、课堂派同版提交和最终准入结论在实际完成后添加。
