# CampusClaw 课程项目规约

> **最终交付范围严格对齐课程要求（第 3–4 课基线 + 第 7 课骨架 + 第 8 课异步批改 + 第 9 课安全加固与审计 + 第 10 课四技能/观测/压测/H5/交付流水线 + 第 11 课报告与演示）。** 早期非课件要求的 2.0 三大扩展模块规划（材料库多格式版本、多轮问答、班级教学互动）已移出最终规约范围。项目总结见 [`report.md`](report.md)，证据见 [`reports/`](reports/) 与 [`tests/evidence/`](tests/evidence/)。

| 项目 | 内容 |
| --- | --- |
| 长期主规约 | `openspec/specs/`（`auth-upload`、`knowledge-retrieval`、`platform-foundation`、`async-grading`、`security-hardening`） |
| 已归档 change | `2026-09-23-add-auth-rbac-class-knowledge`、`2026-09-28-add-traceable-vector-retrieval`、`2026-10-28-establish-platform-foundation`、`2026-11-05-add-async-grading`（`async-202`）、`2026-11-17-harden-security`、`2026-11-18-fix-lesson9-retest`、`2026-11-18-observe-enqueue-latency` |
| 第 10 课整改与交付 change | `openspec/changes/2026-11-23-*` 至 `2026-11-27-*`（门禁、一次性 CSRF、四技能、技能观测、交付流水线、H5 适配、连接池优化） |
| 负责人 | 李斯坦（角色一：制定规约） |
| 协作与验收 | 韩雅慧（角色二：开发系统，维护账号 `HanoFleet`）、禹霖（角色三：项目验收，Git 账号 `Kugeln`） |
| 骨架与基线标签 | `v2.0.0-baseline`（`4fd4232`）、`v0.1.0-skeleton`、`async-202` |

## 一分钟看懂

- 仓库本身就是可运行的 CampusClaw：Go API + 独立 Worker、React 前端 + Nginx、MySQL 8、Qdrant、RabbitMQ、Docker Compose 六服务一键启动，仅 `web` 映射宿主端口。
- 工程骨架提供 `/live` 存活、`/health` 与 `/ready` 就绪检查、单行 JSON 日志与 `X-Request-ID`、优雅停机、配置外置。
- `make check` 与 `make check-security` 是本地与 GitHub Actions 同命令质量门禁，并已接入 `main` 分支保护（必需检查 `check`/`grade`/`verify` + 1 人评审批准 + `enforce_admins=true`）。
- 第 8 课异步批改：提交返回 202 + `task_id`，任务持久化、事务性 outbox 投递、独立 worker 消费、瞬时退避 1/2/4/8/16s 与 5 次死信、幂等键防重复结果；`/assignments` 前端轮询至终态。
- 第 9 课安全加固与审计：会话级 CSRF Token + 60 秒一次性 `X-CSRF-Nonce` + Origin 校验、教师配置权限、受控技能入口、`audit_logs` 七列审计（含 denied）、SQLi/XSS/CSRF 反例、`security_gate` 红绿与 SEC-08 四步实验。
- 第 10 课运行与交付：解题引导（`guide`）、错题讲解（`explain`）、作业批改（`grade`）、教师覆写改分（`PATCH /api/submissions/{id}/grade-result`）与跨班检索隔离；Prometheus/Grafana/Alertmanager 观测配置（`monitoring/`）；MySQL 连接池 5→10 同参压测对比（`reports/bench.md`）；窄屏 H5 适配与教师任务审计页 `/task-audit`；可复现 OCI 镜像构建与层扫描。

## 已归档核心规约

### 1. auth-upload & knowledge-retrieval（第 3–4 课）

- 长期规约：[`openspec/specs/auth-upload/spec.md`](openspec/specs/auth-upload/spec.md)、[`openspec/specs/knowledge-retrieval/spec.md`](openspec/specs/knowledge-retrieval/spec.md)
- 归档四文件：[`openspec/changes/archive/2026-09-23-add-auth-rbac-class-knowledge/`](openspec/changes/archive/2026-09-23-add-auth-rbac-class-knowledge/)、[`openspec/changes/archive/2026-09-28-add-traceable-vector-retrieval/`](openspec/changes/archive/2026-09-28-add-traceable-vector-retrieval/)

### 2. platform-foundation（第 7 课）

| 文件 | 内容 |
| --- | --- |
| [`proposal.md`](openspec/changes/archive/2026-10-28-establish-platform-foundation/proposal.md) | 为什么加固骨架、范围、放弃方案 |
| [`design.md`](openspec/changes/archive/2026-10-28-establish-platform-foundation/design.md) | 分层、健康、日志、停机、legacy 例外 |
| [`specs/`](openspec/changes/archive/2026-10-28-establish-platform-foundation/specs/) | 7 条需求、19 个场景 |
| [`tasks.md`](openspec/changes/archive/2026-10-28-establish-platform-foundation/tasks.md) | 9 条任务与验证证据 |

### 3. async-grading（第 8 课）

| 文件 | 内容 |
| --- | --- |
| [`proposal.md`](openspec/changes/archive/2026-11-05-add-async-grading/proposal.md) | RabbitMQ、outbox、worker、202 + `task_id`、三条判据 |
| [`design.md`](openspec/changes/archive/2026-11-05-add-async-grading/design.md) | 队列拓扑、状态机、事务序列、幂等键、失败分类 |
| [`specs/async-grading/spec.md`](openspec/specs/async-grading/spec.md) | 10 条需求、32 个场景，已并入长期 spec |
| [`tasks.md`](openspec/changes/archive/2026-11-05-add-async-grading/tasks.md) | 30 条任务全部勾选，标签 `async-202` |

### 4. security-hardening（第 9 课及复测整改）

| 文件 | 内容 |
| --- | --- |
| [`proposal.md`](openspec/changes/archive/2026-11-17-harden-security/proposal.md) | CSRF、配置权限、技能入口、审计、注入反例、门禁和 SEC-08 |
| [`design.md`](openspec/changes/archive/2026-11-17-harden-security/design.md) | 会话 token、审计表、catalog、技能包装、安全测试 |
| [`specs/security-hardening/spec.md`](openspec/specs/security-hardening/spec.md) | 6 条需求、29 个场景，已并入长期 spec |
| [`tasks.md`](openspec/changes/archive/2026-11-17-harden-security/tasks.md) | 40 条任务全部勾选；后续整改见 `2026-11-18-fix-lesson9-retest` 与 `2026-11-18-observe-enqueue-latency` |

### 5. 第 10 课增量与整改规约（`openspec/changes/`）

- 门禁与安全加固：`2026-11-23-remediate-gate`、`2026-11-23-remediate-security`
- 四技能行为与隔离：`2026-11-24-prepare-guidance`、`2026-11-24-prepare-mistakes`、`2026-11-24-prepare-override`、`2026-11-24-prepare-retrieval-isolation`
- 观测、交付、H5 与性能：`2026-11-25-prepare-skill-observability`、`2026-11-26-prepare-delivery-pipeline`、`2026-11-26-prepare-mobile-h5`、`2026-11-27-retain-mysql-idle-connections`

## 核心边界

**做（本课程交付主体）：**

- 一条 Compose 命令启动六服务；只有 `web` 映射宿主端口；所有必填配置外置且缺失即启动失败。
- `/live` 存活；`/health`、`/ready` 检查 MySQL、Qdrant、嵌入配置；单行 JSON 日志 + `X-Request-ID`；SIGTERM 优雅停机。
- 登录与班级隔离（跨班/同班他人/不存在同形 404）、`.txt`/`.md` 上传与可追溯混合检索、无依据拒答。
- 异步批改（202 + `task_id`、outbox、worker、退避/死信、幂等）+ `/assignments` 轮询 + `/task-audit` 教师任务审计。
- 四技能后端行为（`grade`/`guide`/`explain` + 教师覆写改分 + 跨班检索隔离）、七列审计、一次性 CSRF Nonce、依赖与密钥安全门禁。
- CI 四 job 流水线、`main` 分支保护、可复现镜像构建扫描、监控三图与内部告警验收、同参压测与连接池改进。

**不做（明确范围边界）：**

- 早期非课件扩展规划中的三大模块（PDF/DOCX/PPTX 多格式版本/回收站/标签/阅读收藏、多轮 SSE 会话、邀请码/单元/练习/公告/学情统计）。
- 超级管理员、家长端、多校区运营；公网 HTTPS 生产托管与外部第三方通知渠道。
- 独立 `mcp-server/` 与 Swagger 页面（未纳入本组第 7–11 课主线范围）。

## 关键判据与校验

```bash
make check
make check-security
make grade
python3 scripts/verify.py
npx -y @fission-ai/openspec@1.15.0 validate --all --strict
```

预期：`make check` 与 `make check-security` 退出 0；`make grade` 独立隔离验收通过；`verify.py` 覆盖登录、隔离、异步三条判据和安全回归全绿；OpenSpec strict、[`scripts/spec_check.py`](scripts/spec_check.py) 与 [`scripts/standards_check.py`](scripts/standards_check.py) 退出 0。详细验收与最终报告见 [`report.md`](report.md)、[`reports/testing-evidence-index.md`](reports/testing-evidence-index.md) 与 [`docs/lesson-09/checklist.md`](docs/lesson-09/checklist.md)。

## 工程规范与核查清单

八类规范在 [`docs/standards/`](docs/standards/)；常驻规则入口是 [`AGENTS.md`](AGENTS.md)、[`.cursor/rules/campusclaw-standards.mdc`](.cursor/rules/campusclaw-standards.mdc) 与七类核查清单 [`.cursor/rules/remediation-review.mdc`](.cursor/rules/remediation-review.mdc)；工程技能在 [`.cursor/skills/campusclaw-engineering/SKILL.md`](.cursor/skills/campusclaw-engineering/SKILL.md)。

## 旧实现

[`archive/campusclaw-baseline.zip`](archive/campusclaw-baseline.zip) 是基线历史快照；当前可运行代码已经在根目录的 `backend/`、`frontend/`。旧快照用于对比和回溯，不作为本次提交主体。
