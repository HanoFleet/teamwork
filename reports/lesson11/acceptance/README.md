# 66 项整改验收

| 验收内容 | 证据和结果 |
| --- | --- |
| 第七批候选的本地双门禁 | [make check](make_check.json) 和 [make check-security](make_check_security.json) 均退出 0，源码清单 SHA-256 为 `36f0880efc430c30c933a0a5ee067c03654888c9fcc5f0db68b19bcddb7b4d42`。两份 JSON 是原始收据的安全字段摘录。 |
| 真实接口、异步和性能阈值 | [集成原件](integration.log)，20 次入队 P95 116.5 ms，低于 500 ms。 |
| 并发、事务、权限三查 | [原并发记录](../../risk-concurrency.md)、[原事务记录](../../risk-transaction.md)、[原权限记录](../../risk-authz.md)，配合隔离真库的 [锁断言原件](mysql-locks.log) 与集成结果。 |
| 规约和连接池 | [OpenSpec 严格校验](openspec-strict.log) 与 [真实连接池原件](mysql-pool.log)。 |
| 整改统计 | [66 项状态摘录](delivery-status.json)。R042、R047 保留最新台账状态，待远端核验；覆盖率子项 WAIVED。 |

按[仓库启动说明](../../../README.md)准备隔离环境，在仓库根运行 `make check` 和 `make check-security`。GitHub Actions 的 `check` Job 获取完整 Git 历史后，按顺序执行这两条命令。远端运行以实际候选 SHA 及同一次运行中两个步骤的结果为准。
