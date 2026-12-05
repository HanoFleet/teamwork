# 项目报告·CampusClaw

- 项目：CampusClaw——课程作业批改与答疑系统
- 成员与分工：
  - 李斯坦：规约与规范
    - 集中提交在： `openspec/changes/`、`docs/standards/` 和 `.cursor/rules/`
  - 韩雅慧：系统开发
    - 集中提交在： `backend/`、`frontend/src/` 和 `scripts/`
  - 禹霖：项目验收与测试
    - 集中提交在： `reports/`、`qa/lesson9/`、`tests/` 和 `report.md`
- 仓库地址：[HanoFleet/teamwork: CampusClaw 的独立副本，后续优化与扩展只提交到这里。](https://github.com/HanoFleet/teamwork)
- 演示视频下载地址： https://pan.baidu.com/s/1wMlfMb_dmNbU8zj0kMFEww?pwd=xsx3 
- 使用的Harness：OpenAI Codex（GPT-6.2 Sol）、Cursor（Claude）
- 支撑记录目录：reports/（评审记录、三查记录、压测记录）
- 提交日期：12.5

## 1 一句话介绍

CampusClaw面向中小学教师，帮助教师管理班级资料与作业，解决作业集中提交时教师来不及逐份批改、学生难以及时收到反馈的问题：学生提交作业后，系统在后台批改并生成分数和评语供学生查看，教师可复核并修正本班学生的评分。

## 2 AI写了什么

- 本组的代码、规约、文档、视频的字幕部分均由AI生成

- 规则与技能：[AGENTS.md](AGENTS.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/AGENTS.md) 和 [.cursor/rules/campusclaw-standards.mdc](.cursor/rules/campusclaw-standards.mdc) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/.cursor/rules/campusclaw-standards.mdc) 规定规约先行、服务端授权、测试与提交要求。[工程技能](.cursor/skills/campusclaw-engineering/SKILL.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/.cursor/skills/campusclaw-engineering/SKILL.md) 记录加页面、加接口、补测试和发布的步骤。

- 接口与场景用例：[apitest/cases/ 用例说明](apitest/cases/security/README.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/apitest/cases/security/README.md) 保存参数校验、权限用例、安全反例和异步批改判据，[scripts/async_test.py](scripts/async_test.py) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/scripts/async_test.py) 验证批改幂等、故障恢复和重复投递。[Go 接口测试](backend/internal/httpapi/security_validation_test.go) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/backend/internal/httpapi/security_validation_test.go) 核对参数校验与权限。

- 单元、集成及浏览器测试：[评分单测](backend/internal/grading/score_test.go) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/backend/internal/grading/score_test.go) 检查评分边界，[审计事务](backend/internal/audit/observation_integration_test.go) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/backend/internal/audit/observation_integration_test.go) 和 [教师复核](backend/internal/grading/override_integration_test.go) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/backend/internal/grading/override_integration_test.go) 用例检查 MySQL 并发及回滚，[扫描器单测](tests/security/test_secret_scan.py) · [GitHub](https://github.com/HanoFleet/teamwork/blob/b87ca3322e1c653cfd87fa5cb61dbba10d4d41ac/tests/security/test_secret_scan.py) 检查密钥规则，[Playwright 用例](frontend/e2e/assignments.spec.ts) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/frontend/e2e/assignments.spec.ts) 覆盖作业提交与轮询。

- 审核记录：[review-02.md](reports/review-02.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/reports/review-02.md) 查权限、审计和输入处理。[review-03.md](reports/review-03.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/b87ca3322e1c653cfd87fa5cb61dbba10d4d41ac/reports/review-03.md) 汇总安全回归、扫描器红绿和历史 CI 依赖审计。[review-07-lesson11.md](reports/review-07-lesson11.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/reports/review-07-lesson11.md) 说明健康检查脱敏用例为何触发扫描误报，以及修正后如何复验。

- 高风险三查记录：[并发](reports/risk-concurrency.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/reports/risk-concurrency.md) 核对重复批改是否复用任务，以及并发写入是否只留下一个终态和一条审计。[事务](reports/risk-transaction.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/reports/risk-transaction.md) 保留历史出箱故障中提交仍存在的异常结果，并附本轮 MySQL 审计失败回滚的通过日志。[权限](reports/risk-authz.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/reports/risk-authz.md) 核对跨班材料读取与检索隔离，并附同班他人请求返回同形 404 的复验日志。

- 压测脚本与报告：[scripts/bench/run.py](scripts/bench/run.py) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/scripts/bench/run.py) 采集延迟、吞吐与错误率，[reports/lesson11/performance/README.md](reports/lesson11/performance/README.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/reports/lesson11/performance/README.md) 归档参数、原始数据与返工前后对照。

- 验证编排与启动说明：[Makefile](Makefile) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/Makefile) 和 [CI 工作流](.github/workflows/check.yml) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/.github/workflows/check.yml) 编排 `make check`、`make check-security`，覆盖用例、静态检查、密钥扫描和依赖审计。

- README：[README.md](README.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/README.md) 说明环境准备、启动与验证命令。

- 使用的Harness：OpenAI Codex（GPT-6.2 Sol）、Cursor（Claude）

- 七类核查问题与检查手段如下：

  | 类别     | 核查问题                                                     | 检查手段                                                     |
  | -------- | ------------------------------------------------------------ | ------------------------------------------------------------ |
  | 接口入口 | 非法参数、未登录和同班越权的错误响应是否符合约定             | **脚本**运行 [接口测试](backend/internal/httpapi/security_validation_test.go) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/backend/internal/httpapi/security_validation_test.go) 和 [匿名路由测试](backend/internal/httpapi/phase32_auth_test.go) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/backend/internal/httpapi/phase32_auth_test.go)，断言 400、401 和同形 404 |
  | 业务逻辑 | 批改状态流转和重复批改是否符合规约                           | **AI 自审**对照 [异步批改规约](openspec/specs/async-grading/spec.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/openspec/specs/async-grading/spec.md)，**脚本**以 [状态机单测](backend/internal/grading/state_test.go) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/backend/internal/grading/state_test.go) 和 [异步用例](scripts/async_test.py) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/scripts/async_test.py) 验证状态与幂等 |
  | 数据库   | 迁移能否保留旧数据，批改查询命中索引、事务失败完整回滚       | **脚本** [迁移校验](backend/internal/db/phase32_migration_integration_test.go) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/backend/internal/db/phase32_migration_integration_test.go) ＋ [回滚用例](backend/internal/audit/observation_integration_test.go) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/backend/internal/audit/observation_integration_test.go) ＋ [MySQL 执行计划](reports/test-runs/mysql-query-plans.log) |
  | 公共函数 | 空白正文、评分范围和重试退避                                 | **脚本** [评分与空白输入单测](backend/internal/grading/score_test.go) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/backend/internal/grading/score_test.go) ＋ [退避单测](backend/internal/grading/state_test.go) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/backend/internal/grading/state_test.go) ＋ [语句覆盖率测量](reports/test-runs/grading-retrieval-coverage.log) |
  | 错误处理 | worker 中断或消息代理不可用时，任务能否恢复、补投或进入失败终态 | **脚本**用 [异步故障用例](scripts/async_test.py) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/scripts/async_test.py) 停启依赖，断言任务状态、补投与结果 |
  | 安全     | 越权、注入、密钥和依赖风险能否被识别                         | **脚本**核对 [安全反例](apitest/cases/security/README.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/apitest/cases/security/README.md) 与 [密钥扫描单测](tests/security/test_secret_scan.py) · [GitHub](https://github.com/HanoFleet/teamwork/blob/b87ca3322e1c653cfd87fa5cb61dbba10d4d41ac/tests/security/test_secret_scan.py)，以 [Makefile](Makefile) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/Makefile) 的 `make check-security` 执行安全检查 |
  | 性能     | 查询耗时、N+1、并发入队延迟与查询吞吐                        | **脚本** [MySQL 执行计划](reports/test-runs/mysql-query-plans.log) ＋ [入队 P95 阈值](scripts/async_test.py) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/scripts/async_test.py) ＋ [吞吐压测](scripts/bench/run.py) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/scripts/bench/run.py)，**源码走查** [批量查询路径](reports/testing-evidence-index.md#七类核查) · [GitHub 基线](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/reports/testing-evidence-index.md) |

## 3 审核记录

| #    | 用什么手段查                                                 | 查了什么                                                     | 怎么判的                                                     | 结果                                                         |
| ---- | ------------------------------------------------------------ | ------------------------------------------------------------ | ------------------------------------------------------------ | ------------------------------------------------------------ |
| 1    | **AI 自审＋脚本**。[第七批评审](reports/review-07-lesson11.md)结合原扫描器和 `go test -run TestHealthRejectionOmitsRequestSecrets` | `GET /health` 带合成查询参数、认证头和 Cookie。[脱敏用例](backend/internal/httpapi/foundation_contract_test.go)走完整 HTTP 处理链，检查 [ready](backend/internal/httpapi/server.go) 拒绝请求时，[访问日志](backend/internal/logging/logging.go)和响应会带出哪些数据。 | 请求带合成查询、认证头和 Cookie 时返回 400，日志路径只保留 `/health`，日志和响应不含输入标记 | 扫描器误报固定合成夹具。[b82327e](https://github.com/HanoFleet/teamwork/commit/b82327e8d5eecf341c662bfc3c872778571a6222) 收录了用 Go URL API 生成夹具的写法。定向用例复测通过，见 [Go 日志](reports/test-runs/go-targeted.log) |
| 2    | **脚本**。历史 CI 的 `make check-security` 调用 `npm audit --audit-level=high`，见[独立复核记录](reports/lesson9-20261118/retest-02/review-07.md)和[审计失败日志](docs/lesson-09/2026-11-18-enqueue-latency-v2-gates-01/github-run-44260682697/2_check.txt) | 审计[锁文件](frontend/package-lock.json)固定的前端构建依赖。[回归用例](tests/regression/frontend_toolchain.test.mjs)检查构建产物、页面直达及批改请求转发 | 高危依赖计数为 0，构建、路由和代理回归通过                   | 审计发现 5 项高危告警。[e0f74fb](https://github.com/HanoFleet/teamwork/commit/e0f74fbb68f0caf9e26cbd1c37274d3201732003) 替换工具链并更新锁文件。[复测记录](reports/lesson9-20261118/retest-02/fix-round/round-02/复测结论.md)与[工具链测试输出](reports/lesson9-20261118/retest-02/fix-round/round-02/logs/toolchain-regression-final.txt)分别记录安全门禁退出 0 和工具链回归结果，[后续 CI](https://github.com/HanoFleet/teamwork/actions/runs/44318367232)成功 |
| 3    | **脚本**。[受控压测](tests/performance/compare_outbox_isolation.py)结合 MySQL 锁等待观测 | 连续发起 20 次 `POST /api/submissions/{id}/grade` 请求，对照请求耗时与 MySQL 锁等待，检查 [outbox 投递器](backend/internal/outbox/dispatcher.go) `flush` 等待消息确认期间是否阻塞入队 | 按当时门槛，每次请求均返回 202，且单次延迟不超过 100 ms      | [返工记录](reports/lesson9-20261118/retest-02/fix-round/返工记录.md)记载投递事务锁阻塞入队。[7ff205c](https://github.com/HanoFleet/teamwork/commit/7ff205cdf04b9f06a25724b4809c765915611200) 调整批次事务隔离级别。历史复测锁等待边降至 0，仍有 122.062 ms 样本，按旧门槛判为失败。见[原始比较汇总](reports/lesson9-20261118/retest-02/fix-round/round-02/controlled-comparison/summary.json) |
| 4    | **脚本**。交付 CI 执行镜像扫描                               | [镜像扫描器](https://github.com/HanoFleet/teamwork/blob/843d7d32468bd5262cc8cd616403c3b712ec9818/scripts/secret_scan.py)处理同一镜像层的压缩和未压缩表示，以及构建时间变化造成的层身份漂移 | 两种表示应得到相同的未压缩层摘要，只有已登记的精确例外可放行，合成密钥仍应被拒绝。`test_image_deleted_file_earlier_layer` 对两种表示均断言退出 1、命中相同层成员且输出不含合成值，见[扫描回归用例](https://github.com/HanoFleet/teamwork/blob/843d7d32468bd5262cc8cd616403c3b712ec9818/tests/security/test_secret_scan.py) | CI 发现基础镜像占位字符串误报及应用层摘要漂移。修复固定了构建产物时间戳并统一按未压缩层摘要识别，见[变更设计](https://github.com/HanoFleet/teamwork/blob/843d7d32468bd5262cc8cd616403c3b712ec9818/openspec/changes/2026-11-26-prepare-delivery-pipeline/design.md)。[同一修复 SHA 的 CI](https://github.com/HanoFleet/teamwork/actions/runs/46622667855)四项作业均通过 |
| 5    | **人工确认（风险取舍）**。[11 月 25 日补充授权](openspec/changes/2026-11-25-prepare-skill-observability/design.md)记载用户批准内部技术实施 | 外部通知目标、负责人和凭据未配置时，是否允许先用隔离 Webhook 验证告警接收 | 内部测试可先实施。外部发送须取得授权及真实回执，内部 ACK 只能证明内部接收。见[规约场景「无授权不冒充完成」](openspec/changes/2026-11-25-prepare-skill-observability/specs/skill-observability/spec.md) | 确认后将通知配置从整体实施前置移至外部送达验收前置，写入[任务 0.1、2.3](openspec/changes/2026-11-25-prepare-skill-observability/tasks.md)。[接收器用例](tests/observability/test_receiver.py)断言触发与恢复回执均标为内部接收，[验证脚本](scripts/verify_observability.py)保留外部送达 `NOT_VERIFIED`。相关规约和实现随 [f2b83b1](https://github.com/HanoFleet/teamwork/commit/f2b83b1196f93a60061583d85e17b82f5c86c039) 入库 |

**审核统计**。计入五项有可复核发现的记录。AI 自审配合脚本发现 1 项，脚本发现 3 项，人工确认1项。三项有修正后通过的证据，入队锁等待为部分修复。

## 4 高风险三查

结果取自 2026-11-30 归档日志。并发和事务的环境准备及复跑命令见[隔离 MySQL 复跑](reports/testing-evidence-index.md#隔离-mysql-复跑)，权限复跑命令见[录屏脚本](deliverables/demo-video-plan.md)。

- **并发（脚本）**。在真 MySQL 中用[并发子用例](backend/internal/audit/observation_integration_test.go)对同一个逻辑调用 ID 并发执行 20 次终态记录操作。判据为 20 次均无错误，`skill_observations` 和 `audit_logs` 各保留 1 条，审计中的状态、技能键、耗时、请求 ID 和使用量通过断言。子用例通过。记录见 [reports/risk-concurrency.md](reports/risk-concurrency.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/reports/risk-concurrency.md) · [MySQL 日志](reports/test-runs/mysql.log)
- **事务（脚本）**。在真 MySQL 中用[教师覆写子用例](backend/internal/grading/override_integration_test.go)写入评分，再用不存在的审计操作者触发外键错误。判据为返回 `ErrUnavailable`，该提交的评分仍为 0 行，成功审计计数不变。子用例通过。记录见 [reports/risk-transaction.md](reports/risk-transaction.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/reports/risk-transaction.md) · [MySQL 日志](reports/test-runs/mysql.log)
- **权限（脚本）**。用 [Go HTTP 用例](backend/internal/httpapi/security_validation_test.go)在进程内运行接口和数据库替身，模拟同班学生经 `POST /api/submissions/{id}/grade` 和 `POST /api/skills/grade/run` 请求他人的提交，并与不存在的提交对照。判据为四个请求均返回 404 与同一 `not_found` 响应，数据库替身未收到批改写入、开启事务或意外查询。四个子用例通过。记录见 [reports/risk-authz.md](reports/risk-authz.md) · [GitHub](https://github.com/HanoFleet/teamwork/blob/ca46b1c417a54b1c036e5aee080f7a605ad76542/reports/risk-authz.md) · [Go 日志](reports/test-runs/go-targeted.log)

## 5 门禁与演示

- **验证命令：**`make check`（退出码0，API用例全绿）；`make check-security`（退出码0，npm审计高危、严重漏洞均为0，Go依赖审计无漏洞）；Go定向回归（`TestHealthRejectionOmitsRequestSecrets`、`TestSameClassPeerCannotEnterGradingTransaction`均通过）；真MySQL集成测试（`TestRealObservationTransactions`、`TestRealTeacherOverrideTransactions`均通过，验证并发写入与事务回滚）。先红后绿的完整证据在`reports/lesson11/security/`。MySQL并发测试首次参数传递错误，修正后重试通过。
- **演示录屏（2分56秒）：** 按上述顺序展示验证命令及结果、先红后绿证据，再登录学生账号，演示作业提交、异步批改、成绩反馈及班级知识库检索。视频下载地址见报告首页。

## 6 复盘

- 代价最大的一次返工：outbox 投递器锁住批改入队。第 8 课的 [投递器](backend/internal/outbox/dispatcher.go)（`8ccf9b5`）在默认 REPEATABLE READ 事务里用 `FOR UPDATE SKIP LOCKED` 取一批消息，再在同一个事务里等 RabbitMQ 确认。这段时间 MySQL 在主键上保持间隙锁，批改接口新写的 outbox 行只能排队。规范里有单次 100 ms 的要求，但第 8 课的脚本只断言 20 次请求 P95 < 500 ms，所以这个问题没有暴露。到第 9 课复测逐条看样本，才出现 179.6、253.7、349.7 ms 的慢请求。定位时给每次请求加了 request_id，再对照 MySQL `performance_schema`：317.6 ms 那次请求里，有 273.2 ms 在等 outbox 插入，`data_lock_waits` 抓到主键 supremum 上的排他锁。修复 [7ff205c](https://github.com/HanoFleet/teamwork/commit/7ff205cdf04b9f06a25724b4809c765915611200) 只改一行，把投递事务设为 READ COMMITTED。同一套 2 轮 × 20 次对照下，outbox 锁等待从 27/6 次降到 0/0，单次最大值从 317.6/109.2 ms 降到 122.1/77.6 ms，P95 从 89.6/50.7 ms 降到 64.5/50.5 ms。剩下那次 122.1 ms 落在 COMMIT 刷盘上，不再是锁等待。

- 代价是已经归档的第 9 课重新打开：新开 change `2026-11-18-fix-lesson9-retest`，修了两轮才经 [PR #2](https://github.com/HanoFleet/teamwork/pull/2) 合入。100 ms 仍有一次超限，又另开 `2026-11-18-observe-enqueue-latency`，把它改成逐样本警告，保留 P95 < 500 ms 硬门槛。教训有两条：持有行锁的事务里不要等外部系统；性能验收要保留逐请求样本，不能只看 P95。前后对照见 [复测结论](reports/lesson9-20261118/retest-02/fix-round/round-02/复测结论.md)、[对照汇总](reports/lesson9-20261118/retest-02/fix-round/round-02/controlled-comparison/summary.json) 和 [慢请求归因](reports/lesson9-20261118/retest-02/fix-round/round-02/performance-analysis.json)。