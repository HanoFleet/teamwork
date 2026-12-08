# 项目报告·CampusClaw

- 项目：CampusClaw——中小学异步作业批改与答疑系统
- 成员与分工：
  - 李斯坦（Git 账号 `李斯坦`）：规约与规范、骨架与镜像扫描修复——集中提交在 `openspec/`、`docs/standards/`、`.cursor/rules/`、`scripts/secret_scan.py`
  - 韩雅慧（Git 账号 `韩雅慧` / 仓库维护账号 `HanoFleet`）：系统开发、安全修复与主干保护治理——集中提交在 `backend/`、`frontend/`、`scripts/`
  - 禹霖（Git 账号 `Kugeln`）：项目验收、自动化测试与干净克隆实测——集中提交在 `reports/`、`qa/lesson9/`、`tests/` 与 `report.md`
- 仓库地址：[https://github.com/HanoFleet/teamwork](https://github.com/HanoFleet/teamwork)
- 演示视频下载地址：[https://pan.baidu.com/s/1wMlfMb_dmNbU8zj0kMFEww?pwd=xsx3](https://pan.baidu.com/s/1wMlfMb_dmNbU8zj0kMFEww?pwd=xsx3)
- 使用的 Harness：OpenAI Codex（GPT-6.2 Sol）、Cursor（Claude）
- 支撑记录目录：`reports/`（评审记录、三查记录、压测记录、反馈记录与门禁证据）、`tests/evidence/`（干净克隆实测）
- 提交日期：2026-12-06

## 1 一句话介绍

CampusClaw 面向中小学教师与学生，帮助教师管理本班资料与作业，解决作业集中提交时教师来不及逐份批改、学生难以及时收到反馈的问题：学生提交作业后，系统在后台异步批改并生成分数和评语供学生查看，教师可通过任务审计页核查记录并通过复核接口修正本班评分，各班资料与提交互不可见。

## 2 AI 写了什么

- 本组的代码、规约、文档及视频字幕均由 AI 生成；代码与规约之外的 AI 产出逐项如下：
  - **规则与七类核查清单**：七类核查清单落在 [`AGENTS.md`](AGENTS.md#ai-生成代码七类核查清单) 与 [`.cursor/rules/remediation-review.mdc`](.cursor/rules/remediation-review.mdc)（常驻生效）；通用红线与工程步骤见 [`.cursor/rules/campusclaw-standards.mdc`](.cursor/rules/campusclaw-standards.mdc) 与 [`.cursor/skills/campusclaw-engineering/SKILL.md`](.cursor/skills/campusclaw-engineering/SKILL.md)。
  - **接口与场景用例**：[`apitest/cases/security/README.md`](apitest/cases/security/README.md) 与 `apitest/cases/api/` 保存参数校验、权限与 SQLi/XSS/CSRF 反例；[`scripts/async_test.py`](scripts/async_test.py) 验证批改幂等、故障恢复与重复投递；[`backend/internal/httpapi/security_validation_test.go`](backend/internal/httpapi/security_validation_test.go) 核对参数与权限。
  - **单元、集成及浏览器测试**：[`backend/internal/grading/score_test.go`](backend/internal/grading/score_test.go) 检查评分边界，[`backend/internal/audit/observation_integration_test.go`](backend/internal/audit/observation_integration_test.go) 与 [`backend/internal/grading/override_integration_test.go`](backend/internal/grading/override_integration_test.go) 检查真 MySQL 并发及回滚，[`tests/security/test_secret_scan.py`](tests/security/test_secret_scan.py) 检查密钥规则，[`frontend/e2e/assignments.spec.ts`](frontend/e2e/assignments.spec.ts) 与 [`frontend/e2e/mobile-h5.spec.ts`](frontend/e2e/mobile-h5.spec.ts) 覆盖桌面与 H5 作业轮询。
  - **审核记录**：[`reports/review-01.md`](reports/review-01.md)（人工交叉评审）、[`reports/review-02.md`](reports/review-02.md)（AI 自审）、[`reports/review-03.md`](reports/review-03.md)（脚本复现与镜像扫描修复）、[`reports/review-04.md`](reports/review-04.md)（前端高危依赖与 outbox 锁等待）、[`reports/review-05.md`](reports/review-05.md)（告警风险取舍人工确认）、[`reports/review-07-lesson11.md`](reports/review-07-lesson11.md)（健康检查夹具误报自审）。
  - **高风险三查记录**：[`reports/risk-concurrency.md`](reports/risk-concurrency.md)（并发）、[`reports/risk-transaction.md`](reports/risk-transaction.md)（事务）、[`reports/risk-authz.md`](reports/risk-authz.md)（权限）。
  - **压测与反馈记录**：[`scripts/bench/run.py`](scripts/bench/run.py)、[`reports/bench.md`](reports/bench.md) 与 [`reports/lesson11/performance/README.md`](reports/lesson11/performance/README.md) 归档三接口同参压测与连接池优化前后对照；[`reports/feedback.md`](reports/feedback.md) 归档真实使用/复核反馈及改进去向。
  - **验证编排与启动说明**：[`Makefile`](Makefile)、[`.github/workflows/check.yml`](.github/workflows/check.yml) 与 [`README.md`](README.md) 编排 `make check`、`make check-security`、`make grade`、CI 四项作业及一键启动步骤。
- 使用的 Harness：OpenAI Codex（GPT-6.2 Sol）、Cursor（Claude）。
- 七类核查问题与检查手段（同源清单见 [`AGENTS.md`](AGENTS.md#ai-生成代码七类核查清单) 与 [`.cursor/rules/remediation-review.mdc`](.cursor/rules/remediation-review.mdc)）：

| 类别 | 核查问题 | 检查手段 |
| --- | --- | --- |
| 接口入口 | 非法参数、未登录和同班越权的错误响应是否符合约定 | **脚本**运行 [接口测试](backend/internal/httpapi/security_validation_test.go) 与 [匿名路由测试](backend/internal/httpapi/phase32_auth_test.go) 及 [`scripts/layer_check.py`](scripts/layer_check.py)，断言 400、401 和同形 404 |
| 业务逻辑 | 批改状态流转、重复批改幂等与教师改分优先是否符合规约 | **AI 自审**对照 [异步批改规约](openspec/specs/async-grading/spec.md)，**脚本**以 [状态机单测](backend/internal/grading/state_test.go) 与 [异步用例](scripts/async_test.py) 验证状态与幂等 |
| 数据库 | 迁移能否保留旧数据，批改查询命中索引、事务失败完整回滚 | **脚本** [迁移校验](backend/internal/db/phase32_migration_integration_test.go) ＋ [回滚用例](backend/internal/audit/observation_integration_test.go) ＋ [MySQL 执行计划](reports/test-runs/mysql-query-plans.log) |
| 公共函数 | 空白正文、评分范围和重试退避 | **脚本** [评分与空白输入单测](backend/internal/grading/score_test.go) ＋ [退避单测](backend/internal/grading/state_test.go) ＋ [语句覆盖率测量](reports/test-runs/grading-retrieval-coverage.log) |
| 错误处理 | worker 中断或消息代理不可用时，任务能否恢复、补投或进入失败终态 | **脚本**用 [异步故障用例](scripts/async_test.py) 停启依赖，断言任务状态、补投与结果 |
| 安全 | 越权、注入、密钥和依赖风险能否被识别 | **脚本**核对 [安全反例](apitest/cases/security/README.md) 与 [密钥扫描单测](tests/security/test_secret_scan.py)，以 [`Makefile`](Makefile) 的 `make check-security` 执行安全检查 |
| 性能 | 查询耗时、N+1、并发入队延迟与查询吞吐 | **脚本** [MySQL 执行计划](reports/test-runs/mysql-query-plans.log) ＋ [入队 P95 阈值](scripts/async_test.py) ＋ [吞吐压测](scripts/bench/run.py)（[压测对照](reports/bench.md)），**源码走查** [批量查询路径](reports/testing-evidence-index.md#七类核查) |

## 3 审核记录

| # | 用什么手段查 | 查了什么 | 怎么判的 | 结果 |
| --- | --- | --- | --- | --- |
| 1 | **AI 自审＋脚本**。[`reports/review-07-lesson11.md`](reports/review-07-lesson11.md) 结合原扫描器和 `go test -run TestHealthRejectionOmitsRequestSecrets` | `GET /health` 带合成查询参数、认证头和 Cookie 时，[脱敏用例](backend/internal/httpapi/foundation_contract_test.go) 检查 [ready](backend/internal/httpapi/server.go) 与 [访问日志](backend/internal/logging/logging.go) 是否泄露敏感数据 | 返回 400，日志路径只留 `/health`，响应和日志不含输入标记 | 扫描器误报固定合成夹具。[`b82327e`](https://github.com/HanoFleet/teamwork/commit/b82327e8d5eecf341c662bfc3c872778571a6222) 改用 Go URL API 生成夹具，定向用例复测通过，见 [Go 日志](reports/test-runs/go-targeted.log) |
| 2 | **脚本**。CI 的 `make check-security` 调用 `npm audit --audit-level=high`，见 [`reports/review-04.md`](reports/review-04.md) 与 [失败日志](docs/lesson-09/2026-11-18-enqueue-latency-v2-gates-01/github-run-44260682697/2_check.txt) | 审计 [前端锁文件](frontend/package-lock.json) 构建依赖，并用 [回归用例](tests/regression/frontend_toolchain.test.mjs) 检查产物、路由直达与请求转发 | 高危依赖为 0，安全门禁退出 0 且工具链回归通过 | 审计发现 5 项高危告警并阻断。[`e0f74fb`](https://github.com/HanoFleet/teamwork/commit/e0f74fbb68f0caf9e26cbd1c37274d3201732003) 替换工具链后安全门禁退出 0，[后续 CI](https://github.com/HanoFleet/teamwork/actions/runs/44318367232) 全绿 |
| 3 | **脚本**。[受控压测](tests/performance/compare_outbox_isolation.py) 结合 MySQL 锁等待观测，见 [`reports/review-04.md`](reports/review-04.md) | 连续发起 20 次 `POST /api/submissions/{id}/grade`，检查 [outbox 投递器](backend/internal/outbox/dispatcher.go) 等待 MQ 确认期间是否阻塞入队 | 按旧门槛每次 202 且单次 ≤100 ms | 发现投递间隙锁阻塞入队。[`7ff205c`](https://github.com/HanoFleet/teamwork/commit/7ff205cdf04b9f06a25724b4809c765915611200) 改为 `READ COMMITTED` 后锁等待降至 0，仍有一笔 122.062 ms 刷盘样本（按旧门槛如实记失败），见 [对照汇总](reports/lesson9-20261118/retest-02/fix-round/round-02/controlled-comparison/summary.json) |
| 4 | **脚本**。交付 CI 执行 [镜像扫描器](scripts/secret_scan.py)，见 [`reports/review-03.md`](reports/review-03.md) | 镜像层压缩/未压缩表示与构建时间变化造成的层身份漂移，及 [扫描回归用例](tests/security/test_secret_scan.py) | 统一按未压缩 diffID 识别，精确例外放行，合成密钥必退出 1 | CI 发现基础镜像占位误报及层摘要漂移。[`843d7d3`](https://github.com/HanoFleet/teamwork/commit/843d7d32468bd5262cc8cd616403c3b712ec9818) 固定产物时间戳并统一 diffID，[同 SHA CI](https://github.com/HanoFleet/teamwork/actions/runs/46622667855) 四项作业全绿 |
| 5 | **人工确认（风险取舍）**。见 [`reports/review-05.md`](reports/review-05.md) 与 [补充授权设计](openspec/changes/2026-11-25-prepare-skill-observability/design.md) | 外部通知目标与凭据未配置时，是否允许先用隔离 Webhook 验证告警接收 | 内部接收可先验证，但严禁冒充外部送达完成 | 确认后写入 [规约场景「无授权不冒充完成」](openspec/changes/2026-11-25-prepare-skill-observability/specs/skill-observability/spec.md)、[接收器用例](tests/observability/test_receiver.py) 与 `NOT_VERIFIED` 断言，随 [`f2b83b1`](https://github.com/HanoFleet/teamwork/commit/f2b83b1196f93a60061583d85e17b82f5c86c039) 入库 |

**审核统计**：上表 5 项有可复核发现的记录均对应根目录 `reports/review-0X.md`（AI 自审＋脚本 1 项、脚本 3 项、人工确认 1 项且已固化规约与回归用例）；另存第 8 课人工交叉评审 [`reports/review-01.md`](reports/review-01.md) 与第 9 课 AI 自审 [`reports/review-02.md`](reports/review-02.md)。

## 4 高风险三查

三项均由脚本复跑验证，已在 2026-11-30 隔离真库和 2026-12-04 干净克隆环境中双重通过（完整日志见 [`reports/test-runs/mysql.log`](reports/test-runs/mysql.log)、[`tests/evidence/mysql-clean-clone-20261204.md`](tests/evidence/mysql-clean-clone-20261204.md) 与 [`tests/evidence/business-clean-clone-20261204.md`](tests/evidence/business-clean-clone-20261204.md)）：

- **并发（脚本）**：在真 MySQL 中运行 [并发子用例](backend/internal/audit/observation_integration_test.go) 对同一逻辑调用 ID 并发执行 20 次终态写入，同时在 [教师覆写用例](backend/internal/grading/override_integration_test.go) 中对教师与模型并发写入重复 10 轮；判据为 20 次无错误、`skill_observations` 与 `audit_logs` 各留 1 条、双教师仅 1 人成功。结果：全部通过，记录见 [`reports/risk-concurrency.md`](reports/risk-concurrency.md)。
- **事务（脚本）**：在真 MySQL 中运行 [教师覆写回滚子用例](backend/internal/grading/override_integration_test.go)（写入评分后触发审计外键错误）与 [观测回滚子用例](backend/internal/audit/observation_integration_test.go)；判据为返回 `ErrUnavailable`、评分与终态均为 0 行、成功审计计数不变；另由 `scripts/verify.py` 验证停启 Worker/RabbitMQ 恢复补投无孤儿任务。结果：全部通过，记录见 [`reports/risk-transaction.md`](reports/risk-transaction.md)。
- **权限（脚本）**：运行 [Go HTTP 权限用例](backend/internal/httpapi/security_validation_test.go) 与 [匿名路由用例](backend/internal/httpapi/phase32_auth_test.go)，模拟同班学生经 `POST /api/submissions/{id}/grade` 与 `POST /api/skills/grade/run` 请求他人提交并与不存在提交对照；判据为均返回同形 404（`not_found`）且未进入批改事务，匿名请求全返 401，跨班检索命中 0 条。结果：全部通过，记录见 [`reports/risk-authz.md`](reports/risk-authz.md)。
- **直接复跑命令**（权限用例可本地秒级运行；并发与事务真库命令见 [`reports/testing-evidence-index.md#隔离-mysql-复跑`](reports/testing-evidence-index.md#隔离-mysql-复跑)）：
  ```bash
  (cd backend && go test -count=1 -v ./internal/httpapi -run '^TestSameClassPeerCannotEnterGradingTransaction$')
  python3 scripts/verify.py   # 隔离 Compose 环境执行跨班 404、并发重复投递幂等与停启恢复
  ```

## 5 门禁与演示

- **本地与 CI 门禁链路**：本地执行 `make check`（退出码 0，含规约/规范/strict/分层/密钥/变异/Go/前端/API 与异步/浏览器用例）与 `make check-security`（退出码 0，npm 高危严重漏洞均为 0，Go `govulncheck` 无通报）；同一组命令已挂入 [`.github/workflows/check.yml`](.github/workflows/check.yml)，在每次 push/PR 自动运行 `check`、`grade`、`verify`、`delivery-candidate` 四项作业，当前 `main`（`b8e6610`）上的 [CI run 47636574335](https://github.com/HanoFleet/teamwork/actions/runs/47636574335) 全绿。
- **`main` 分支保护已生效**：必需状态检查 `check`、`grade`、`verify`，要求至少 1 人 PR 批准（`dismiss_stale_reviews=true`），管理员同受约束（`enforce_admins=true`），禁止强推和删除分支，实查收据见 [`reports/test-runs/github-protection-20261206.json`](reports/test-runs/github-protection-20261206.json)。
- **先红后绿拦截证据**：本地可复跑 `python3 scripts/security_gate.py --self-test`（假密钥退出 1 → 清理后退出 0，证据见 [`reports/gate-red-green.md`](reports/gate-red-green.md) 与 [`reports/lesson11/security/README.md`](reports/lesson11/security/README.md)）；真实 CI 拦截与修复复绿记录见 npm 5 项高危（[run 44260682697](https://github.com/HanoFleet/teamwork/actions/runs/44260682697) 失败 → [run 44318367232](https://github.com/HanoFleet/teamwork/actions/runs/44318367232) 通过）与镜像层扫描（[run 46208808273](https://github.com/HanoFleet/teamwork/actions/runs/46208808273) 失败 → [run 46622667855](https://github.com/HanoFleet/teamwork/actions/runs/46622667855) 四项作业全绿）。
- **演示录屏（2 分 56 秒）**：按顺序展示 `make check`、`make check-security`、Go 定向回归与真 MySQL 并发/回滚测试（MySQL 并发首次参数传错，修正后重试通过）及先红后绿证据，再登录学生账号演示作业提交、异步批改、成绩反馈与本班知识库检索（跨班 404 隔离同步见 [`reports/risk-authz.md`](reports/risk-authz.md) 与 [`tests/evidence/business-clean-clone-20261204.md`](tests/evidence/business-clean-clone-20261204.md)）；视频下载地址见报告头部。

## 6 复盘

- **代价最大的一次返工：outbox 投递器锁住批改入队**。第 8 课的 [投递器](backend/internal/outbox/dispatcher.go)（`8ccf9b5`）在默认 `REPEATABLE READ` 事务里用 `FOR UPDATE SKIP LOCKED` 取一批消息，再在同一事务里等 RabbitMQ 确认；这段时间 MySQL 在主键上保持间隙锁，导致批改接口新写的 outbox 行只能排队。因第 8 课脚本只断言 20 次请求 P95 < 500 ms，问题未暴露；第 9 课逐样本复测才出现 179.6、253.7、349.7 ms 慢请求。加 `request_id` 对照 MySQL `performance_schema` 后定位到 317.6 ms 请求中有 273.2 ms 堵在 `data_lock_waits` 主键 supremum 排他锁。修复 [`7ff205c`](https://github.com/HanoFleet/teamwork/commit/7ff205cdf04b9f06a25724b4809c765915611200) 仅改一行将投递事务设为 `READ COMMITTED`，2 轮 × 20 次同参对照下，outbox 锁等待从 27/6 降到 0/0，单次最大值从 317.6/109.2 ms 降到 122.1/77.6 ms，P95 从 89.6/50.7 ms 降到 64.5/50.5 ms（剩一笔 122.1 ms 落在 COMMIT 刷盘）。
- **代价与教训**：已归档的第 9 课被迫重开，连续开 `2026-11-18-fix-lesson9-retest`（修两轮经 [PR #2](https://github.com/HanoFleet/teamwork/pull/2) 合入）与 `2026-11-18-observe-enqueue-latency`（改为 100 ms 逐样本警告 + 500 ms P95 硬门槛）。教训两条：持有行锁的事务内严禁等待外部系统；性能验收必须保留逐请求样本，不能只看 P95。另第 10 课同参压测将 MySQL 空闲连接池由 5 调至 10，20 并发状态查询吞吐由 429.63 升至 625.58 req/s、P95 由 99.87 降至 67.06 ms（见 [`reports/bench.md`](reports/bench.md)）。
