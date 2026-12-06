# 项目规则

没有写进 OpenSpec 的行为，就不实现。

## 当前阶段

- 本仓库聚焦课程主线交付：第 3–4 课登录/隔离/可追溯检索、第 7 课骨架、第 8 课异步批改（`async-202`）、第 9 课安全加固与复测整改、第 10 课四技能行为/观测/压测/H5/交付流水线，以及第 11 课项目报告（`report.md`）与证据包（`reports/`、`tests/evidence/`）。早期非课件要求的 2.0 三大扩展模块规划已移出最终规约范围。
- 根目录的 `backend/`、`frontend/`、Compose 是可运行工程；`archive/campusclaw-baseline.zip` 只是历史快照，不用它代替当前代码。
- 第一眼入口是 `SPEC.md` 和 `report.md`；长期生效规约在 `openspec/specs/`，已归档变更在 `openspec/changes/archive/`，第 10 课整改与交付变更在 `openspec/changes/`。
- 门禁：`make check`、`make check-security`、`make grade`、`python3 scripts/verify.py`、`cd frontend/e2e && npx playwright test`；`openspec validate --all --strict` 和两个结构自查也必须 0。`main` 分支已启用保护（必需检查 `check`/`grade`/`verify` + 1 人批准 + 管理员同受约束）。
- 现有 `httpapi/auth.go`、`materials.go`、`server.go` 的 SQL 是 legacy 例外；新增 `httpapi` 文件不得写 SQL，SQL 放 `catalog`/`grading`/`audit`/`db` 等包。第 8 课提交/任务/结果写入放 `grading`/`worker`；第 9–10 课配置/审计/技能/覆写放 `catalog`/`audit`/`grading`/`solutionguidance`/`mistakes`。

## 工程规范（必读）

以下八份规范与 `AGENTS.md` 同等有效，改代码前必须阅读：

| 规范 | 文件 | 落地方式 |
| --- | --- | --- |
| 产品设计（含前端） | `docs/standards/01-product.md` | 规则 + 页面清单 |
| 后端开发 | `docs/standards/02-backend.md` | 规则 + 加接口技能 |
| 安全开发 | `docs/standards/03-security.md` | 本文件常驻 + 规则 |
| 测试 | `docs/standards/04-testing.md` | 规则 + 补测试技能 |
| 部署运维 | `docs/standards/05-ops.md` | 规则 + 发布技能 |
| AI 应用 | `docs/standards/06-ai.md` | 规则 + 评测集 |
| 数据 | `docs/standards/07-data.md` | 规则 + 数据字典 |
| 评审与完成定义 | `docs/standards/08-review.md` | 本文件常驻 + 规则 |

常驻副本在 `.cursor/rules/campusclaw-standards.mdc` 与 `.cursor/rules/remediation-review.mdc`；按动作执行的步骤在 `.cursor/skills/campusclaw-engineering/SKILL.md`（加页面、加接口、补测试、发版本）；数据字典在 `docs/data-dictionary.md`。任何一条规范被违反，按该规范的“违反时怎么处理”执行，不得口头豁免。

## AI 生成代码七类核查清单

本清单与 `.cursor/rules/remediation-review.mdc` 同源生效，每次提交和评审按七类逐项核查并区分 **AI 自审 / 脚本 / 人工确认**：

| 类别 | 核查问题 | 检查手段 |
| --- | --- | --- |
| 接口入口 | 非法参数、未登录和同班越权的错误响应是否符合约定 | **脚本**运行 `apitest/cases/`、`backend/internal/httpapi/security_validation_test.go`、`phase32_auth_test.go` 与 `scripts/layer_check.py`，断言 400/401/同形 404 |
| 业务逻辑 | 批改状态流转、重复批改幂等与教师改分优先是否符合规约 | **AI 自审**对照 `openspec/specs/async-grading/spec.md` 与四技能规约，**脚本**跑 `backend/internal/grading/state_test.go`、`override_integration_test.go` 与 `scripts/async_test.py` |
| 数据库 | 迁移能否保留旧数据，批改查询命中索引、事务失败完整回滚 | **脚本**跑 `backend/internal/db/phase32_migration_integration_test.go`、`backend/internal/audit/observation_integration_test.go`、`override_integration_test.go` 与执行计划核查 |
| 公共函数 | 空白正文、评分范围、重试退避与边界值是否处理 | **脚本**跑 `backend/internal/grading/score_test.go`、`state_test.go`、`backend/internal/retrieval/rrf_test.go` 与语句覆盖率测量 |
| 错误处理 | worker 中断或消息代理不可用时，任务能否恢复、补投或进入失败终态 | **脚本**跑 `scripts/async_test.py`、`scripts/verify.py` 注入停启故障并校验脱敏响应 |
| 安全 | 越权、注入、密钥和依赖风险能否被识别 | **脚本**核对 `apitest/cases/security/`、`tests/security/test_secret_scan.py` 与 `make check-security`（密钥扫描 + npm/Go 依赖审计） |
| 性能 | 查询耗时、N+1、并发入队延迟与查询吞吐 | **脚本**跑 `scripts/async_test.py`（入队 P95 < 500 ms）、`scripts/bench/run.py`（三接口同参压测对照 `reports/bench.md`）与 `idle_pool_integration_test.go` |

## 规约与实现

- 开工前先读 `openspec/specs/` 与仍在活动中的 `openspec/changes/<change>/`。归档之后，长期事实来源是 `openspec/specs/`。
- 规约含糊或没写「不做」时，先改 change 里的 delta（`proposal.md`、`design.md`、`specs/<capability>/spec.md`），再改代码。不要直接改已经归档的主力规约来迁就一次实现。
- 场景必须写成“前置条件 / 操作 / 可观测结果”：`GIVEN` 写角色、数据归属和已有数据，`WHEN` 写谁对哪个接口或页面做了什么，`THEN` 写返回值、数据变化和日志。只有 `THEN` 能被机器判定，形容词一律无效。
- 数值写具体：条数、长度、超时、阈值、分页、重试次数都写成数字，不写“较多”“较快”“视情况”。
- 每条能力至少一组场景，其中至少覆盖参数非法、无权限、资源不存在、依赖不可达四类失败路径中的一类；整个 change 必须四类都有。
- 一个 task 做完并跑过该条 verify，再勾选 `tasks.md`；不能用“代码已写”代替验收证据。

## 权限与安全

- 默认拒绝：每条路由必须显式登记方法和角色；未登记的路由不注册，访问返回 404 或 405。
- 访问控制放在 Go 服务端。前端不显示按钮，不算隔离或授权。
- 逐资源授权：按 id 先取整行，再核对会话班级和归属；跨班、同班他人私有、已删除、非法 id 和不存在 id 一律同形 404；日志可以区分，响应不可以。
- 班级只来自服务端会话；请求里的 `class_id`、`user_id`、`role` 一律不采信。
- 密码只存 bcrypt；网页只依赖 HttpOnly Cookie；Bearer 令牌只给 curl 和验收脚本，令牌不进 URL、日志或 localStorage。
- 密钥、`.env`、上传文件和数据库文件不进 Git。仓库里只保留 `.env.example`；缺必填变量启动失败；泄露后按 README 的步骤轮换。
- 上传按白名单校验扩展名、文件头和压缩包大小；上传目录不作为静态资源；下载按附件返回。
- 材料正文和用户问题都是外部数据；客户端 `system` 消息丢弃；没有依据不生成；SQL 一律参数绑定。
- Qdrant、嵌入/对话网关和数据库不映射宿主端口；`/live` 只报存活，`/health` 和 `/ready` 检查依赖，`/health` 不访问业务数据。
- 日志是单行 JSON，带 `request_id`；异步任务日志带 `task_id`、`submission_id`、`student_id`、`status`、`attempts`、`duration_ms`；安全事件落 `audit_logs` 七列，拒绝也记录。日志和错误响应不含口令、令牌、Cookie、正文、绝对路径、DSN。

## 评审与完成定义

- 完成定义五项：对应场景全部满足、用例通过、门禁通过、文档同步、验证记录归档；缺一即未完成。
- 合并前门禁：`npx -y @fission-ai/openspec@1.15.0 validate --all --strict`、`python3 scripts/spec_check.py`、`python3 scripts/standards_check.py`、`make check`、`make check-security`、`make grade`、`python3 scripts/verify.py`、Playwright e2e。任一非零退出即阻断。
- 变化规模：一次 change 不超过一个 capability 或一组任务；所有课程能力均按课次独立拆 change 并走 PR 评审合并。
- 评审检查表：先看边界和失败路径，再看接口和数据模型，最后看任务顺序和证据；工具检查格式、错误码、密钥、依赖和测试结果。
- 证据归档：变更说明、验证记录、评审结论放进 `docs/`，按 change 名可查；不接受“已实现”这类口头结论。
- 提交信息：`<type>(<capability>): <task-id> <一句话>`，正文写 `Change:`、`Task:`、`Spec:`、`Verify:` 四字段；`Spec:` 写依据的 capability/Requirement，至少能对应到 `specs/` 里的标题。
- 例外必须写进对应规范或 `design.md`，说明原因、影响、替代检查和失效时间；口头豁免无效。

## 协作

- 分支：功能与文档改动一律在独立分支（`change/<name>`、`fix/<name>`、`docs/<name>`）提交 PR，经 CI 全绿与评审批准后合入 `main`；提交信息格式 `<type>(<capability>): <task-id> <一句话>`。
- 角色一制定规约，角色二实现，角色三验收且不写功能代码。角色一不在未经评审的情况下替角色二改实现。
- 评审顺序：先确认边界和失败路径，再确认接口和数据模型，最后确认任务顺序和验收命令。
- 实现时才发现的行为选择，补进 `design.md` 或对应的 delta，再改代码。
