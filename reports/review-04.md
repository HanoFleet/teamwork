# 评审记录 04：脚本发现前端高危依赖与 outbox 锁等待返工

本记录汇总第 9 课两轮脚本门禁与受控压测发现的缺陷及修复复验结论，均可在原日志与提交记录中复核。

## A. 前端构建依赖高危漏洞（脚本门禁发现）

- **用什么手段查**：**脚本**。CI 的 `make check-security` 调用 `npm audit --audit-level=high`（见 [独立复核记录](lesson9-20261118/retest-02/review-07.md) 与 [失败 CI 日志](../docs/lesson-09/2026-11-18-enqueue-latency-v2-gates-01/github-run-44260682697/2_check.txt)）。
- **查了什么**：[frontend/package-lock.json](../frontend/package-lock.json) 固定的前端构建依赖；回归用例 [frontend_toolchain.test.mjs](../tests/regression/frontend_toolchain.test.mjs) 检查构建产物、页面直达及批改请求转发。
- **判据**：高危及严重依赖计数为 0，`make check-security` 退出 0，工具链构建与路由/代理回归通过。
- **结果**：首次 CI 发现 5 项高危告警并阻断。提交 [`e0f74fb`](https://github.com/HanoFleet/teamwork/commit/e0f74fbb68f0caf9e26cbd1c37274d3201732003) 替换前端工具链并更新锁文件后，复测高危为 0、安全门禁退出 0，后续 [CI run 44318367232](https://github.com/HanoFleet/teamwork/actions/runs/44318367232) 全绿。详见 [复测结论](lesson9-20261118/retest-02/fix-round/round-02/复测结论.md) 与 [工具链回归输出](lesson9-20261118/retest-02/fix-round/round-02/logs/toolchain-regression-final.txt)。

## B. outbox 投递器锁等待阻塞批改入队（受控压测脚本发现）

- **用什么手段查**：**脚本**。[compare_outbox_isolation.py](../tests/performance/compare_outbox_isolation.py) 结合 MySQL `performance_schema.data_lock_waits` 锁等待观测。
- **查了什么**：连续发起 20 次 `POST /api/submissions/{id}/grade` 请求，对照逐请求耗时与 MySQL 锁等待，检查 [outbox 投递器](../backend/internal/outbox/dispatcher.go) 在 `flush` 等待 RabbitMQ 确认期间是否阻塞新入队写入。
- **判据**：每次请求返回 202；按当时旧门槛单次延迟不超过 100 ms，后经独立变更调整为 P95 < 500 ms 硬门槛 + 100 ms 逐样本观测警告。
- **结果**：[返工记录](lesson9-20261118/retest-02/fix-round/返工记录.md) 证实默认 `REPEATABLE READ` 下的间隙锁导致单次耗时飙升至 317.6 ms。提交 [`7ff205c`](https://github.com/HanoFleet/teamwork/commit/7ff205cdf04b9f06a25724b4809c765915611200) 将投递批次事务调整为 `READ COMMITTED` 后，outbox 锁等待边从 27/6 降至 0/0，P95 降至 64.5/50.5 ms（剩一笔 122.1 ms 落在 COMMIT 刷盘，按旧 100 ms 门槛如实保留失败记录）。原件见 [对照汇总](lesson9-20261118/retest-02/fix-round/round-02/controlled-comparison/summary.json)。
