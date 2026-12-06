# CampusClaw · 小组课程项目仓库

> **当前状态：已完成第 7–11 课全部主线交付与最终报告。** 项目报告见 [`report.md`](report.md)，规约入口见 [`SPEC.md`](SPEC.md)，支撑证据见 [`reports/`](reports/) 与 [`tests/evidence/`](tests/evidence/)。Compose 六服务一键启动；`make check`、`make check-security`、`make grade`、`verify` 与 `delivery-candidate` 在 CI 上全绿，且 `main` 分支保护已生效。早期非课件要求的 2.0 三大扩展模块规划已移出最终规约范围。

CampusClaw 面向中小学教学场景：教师管理本班教研材料、查验批改审计并通过接口复核改分；学生按班级隔离检索和提问本班资料（无依据时不编造回答），提交作业后由后台异步批改并返回分数与评语。

## 小组与角色

| 姓名 | Git 账号 | 角色 | 主要交付 |
| --- | --- | --- | --- |
| 李斯坦 | `李斯坦` | 角色一：制定规约 | OpenSpec 规约、八类工程规范、常驻规则与技能、可运行骨架、CI 镜像扫描修复 |
| 韩雅慧 | `韩雅慧` / `HanoFleet` | 角色二：开发系统 | 异步批改、安全加固与依赖清零、Playwright 修复、分支合并与主干保护维护 |
| 禹霖 | `Kugeln` | 角色三：项目验收与测试 | 安全自查与复测、四技能与观测/压测/H5 验收、干净克隆实测、`reports/` 与 `report.md` |

## 当前交付总览

- **长期生效规约**（`openspec/specs/`）：`auth-upload`、`knowledge-retrieval`、`platform-foundation`、`async-grading`、`security-hardening`。
- **已归档 change**（`openspec/changes/archive/`）：迭代 1 登录与上传、迭代 2 可追溯检索、第 7 课骨架、第 8 课异步批改（`async-202`）、第 9 课安全加固及两轮复测整改。
- **第 10 课增量与整改 change**（`openspec/changes/`）：门禁收口、一次性 CSRF、解题引导/错题讲解/教师改分/跨班检索四技能行为、技能观测、交付流水线、H5 适配、MySQL 空闲连接池优化。
- **核心报告与证据**：最终项目报告 [`report.md`](report.md)、七类核查清单 [`.cursor/rules/remediation-review.mdc`](.cursor/rules/remediation-review.mdc)（与 [`AGENTS.md`](AGENTS.md) 同源）、审核记录 [`reports/review-01.md`](reports/review-01.md) 至 [`reports/review-07-lesson11.md`](reports/review-07-lesson11.md)、高风险三查 [`reports/risk-concurrency.md`](reports/risk-concurrency.md) / [`risk-transaction.md`](reports/risk-transaction.md) / [`risk-authz.md`](reports/risk-authz.md)、压测对比 [`reports/bench.md`](reports/bench.md)、使用者反馈 [`reports/feedback.md`](reports/feedback.md)、安全先红后绿 [`reports/gate-red-green.md`](reports/gate-red-green.md)。
- **标签**：`v2.0.0-baseline`、`v0.1.0-skeleton`、`v2.0.0-stage1-spec`、`async-202`。

## 项目启动四步

| 步骤 | 交付物 | 当前状态 |
| --- | --- | --- |
| 1 建仓库 | README、`.gitignore`、LICENSE、`.env.example`、协作约定、`main` 分支保护 | 已完成 |
| 2 定规约 | `openspec/specs/` 长期规约与各课次四文件变更（已收口为纯课件范围） | 已完成 |
| 3 立规范 | 八类规范、常驻规则（含七类核查清单）、技能、`make check` / `make check-security` 门禁 | 已完成 |
| 4 落骨架 | Compose 六服务一条命令、`/live`/`/health`、JSON 日志、优雅停机、`v0.1.0-skeleton` | 已完成 |

## 快速启动

```bash
cp .env.example .env
# 填写 SESSION_SECRET、MYSQL_ROOT_PASSWORD、DB_PASSWORD、三个 SEED_*_PASSWORD
# 以及 RABBITMQ_DEFAULT_PASS 和 RABBITMQ_URL（与 broker 口令一致）
# APP_VERSION 默认 v2.0.0-skeleton，SHUTDOWN_TIMEOUT_SECONDS 默认 10
docker compose up --build -d --wait
curl -fsS http://localhost:8080/live
curl -fsS http://localhost:8080/health
```

- 登录页：`http://localhost:8080/login`（预置账号：`teacher_a`、`student_a1`、`student_b1`）
- 材料与本班检索页：`http://localhost:8080/materials`
- 知识问答页：`http://localhost:8080/ask`
- 学生作业与异步批改页：`http://localhost:8080/assignments`
- 教师任务审计页：`http://localhost:8080/task-audit`
- `/live`：存活检查，不查依赖；`/health`（别名 `/ready`）：就绪检查，核对 MySQL、Qdrant、嵌入配置，不可用返回 503。
- 只有 `web` 映射宿主端口；`db`、`qdrant`、`api`、`rabbitmq`、`worker` 均不对外暴露。
- 可观测性栈（Prometheus / Grafana / Alertmanager / 内部 Webhook 接收器）使用组合启动，见 [`monitoring/README.md`](monitoring/README.md)。

## 门禁与 CI

```bash
make check            # 规约、规范、strict、分层、密钥、变异、Go 测试/vet、前端构建、API/异步/浏览器检查
make check-security   # 安全门禁：密钥扫描 + HTTP 授权/Nonce/浏览器 + npm/govulncheck 依赖审计
make grade            # 独立 Compose 项目 18 项隔离验收，生成 reports/teacher-*/ 报告
python3 scripts/verify.py   # 登录/隔离/检索、第 8 课三条异步判据、第 9 课安全回归
cd frontend/e2e && npx playwright test   # 桌面/H5 作业、材料契约、XSS 与任务审计端到端用例
```

- `Makefile` 在 macOS/Linux 默认调用 `python3`（Windows 默认 `python`），可通过 `PYTHON=...` 覆写。
- `.github/workflows/check.yml` 在每次 push 和 PR 上自动运行 `check`（含 `make check` + `make check-security`）、`grade`、`verify` 与 `delivery-candidate`（OCI 镜像构建与层扫描）。
- `main` 分支已启用分支保护：要求 `check`、`grade`、`verify` 全部通过、至少 1 人 PR 批准、`enforce_admins=true`、禁止强推与删除分支（实查快照见 [`reports/test-runs/github-protection-20261206.json`](reports/test-runs/github-protection-20261206.json)）。`main` 最新 CI 全绿运行见 [run 47636574335](https://github.com/HanoFleet/teamwork/actions/runs/47636574335)。

## 接口与语义

| 方法与路径 | 说明 |
| --- | --- |
| `GET /live`、`GET /health`、`GET /ready` | 存活与就绪探针（拒绝 query 返回 400，非 GET 返回 405） |
| `POST /api/login`、`POST /api/logout`、`GET /api/me`、`GET /api/csrf-nonce` | 会话认证（HttpOnly Cookie + Bearer JWT）与 60 秒一次性 CSRF Nonce |
| `GET/POST /api/materials`、`GET /api/materials/{id}[/file]`、`POST /api/materials/{id}/reindex` | 教师上传 `.txt`/`.md`、本班读取下载与重建索引（跨班同形 404） |
| `POST /api/search`、`POST /api/ask` | 本班 keyword/vector/hybrid 可追溯检索与无依据拒答问答 |
| `GET /api/assignments`、`POST /api/assignments/{id}/submissions`、`POST /api/submissions/{id}/grade`、`GET /api/tasks/{task_id}` | 异步批改：首次 202 + `task_id`，已有结果 200，只读轮询 |
| `GET/PATCH /api/submissions/{id}/grade-result` | 查询批改结果与教师 CAS 覆写改分（教师改分优先于模型迟到结果） |
| `GET/PATCH /api/skills`、`GET/PATCH /api/assistants`、`POST /api/skills/{key}/run`、`GET /api/audit-logs` | 教师配置管理、受控技能入口（`grade`/`guide`/`explain`）与七列审计查询 |

## 工程规范（八类）与七类核查清单

| 规范 | 文件 | 检查方式 |
| --- | --- | --- |
| 产品设计（含前端） | [`docs/standards/01-product.md`](docs/standards/01-product.md) | 路由清单、四态、术语、键盘与断点 |
| 后端开发 | [`docs/standards/02-backend.md`](docs/standards/02-backend.md) | 分层、错误码、幂等、事务、迁移 |
| 安全开发 | [`docs/standards/03-security.md`](docs/standards/03-security.md) | 默认拒绝、越权、密钥、输入输出、CSRF |
| 测试 | [`docs/standards/04-testing.md`](docs/standards/04-testing.md) | 三层用例、场景追溯、数据隔离、门禁 |
| 部署运维 | [`docs/standards/05-ops.md`](docs/standards/05-ops.md) | 镜像、`/live`/`/health`、日志、回滚 |
| AI 应用 | [`docs/standards/06-ai.md`](docs/standards/06-ai.md) | 无依据拒答、提示词版本、超时降级 |
| 数据 | [`docs/standards/07-data.md`](docs/standards/07-data.md) + [`docs/data-dictionary.md`](docs/data-dictionary.md) | 命名审计、迁移、敏感分级、删除副本 |
| 评审与完成定义 | [`docs/standards/08-review.md`](docs/standards/08-review.md) | DoD、门禁、证据、提交信息 |

常驻规则与七类核查清单入口：[`AGENTS.md`](AGENTS.md)、[`.cursor/rules/campusclaw-standards.mdc`](.cursor/rules/campusclaw-standards.mdc)、[`.cursor/rules/remediation-review.mdc`](.cursor/rules/remediation-review.mdc)；工程技能：[`.cursor/skills/campusclaw-engineering/SKILL.md`](.cursor/skills/campusclaw-engineering/SKILL.md)；结构自查脚本：[`scripts/spec_check.py`](scripts/spec_check.py) 与 [`scripts/standards_check.py`](scripts/standards_check.py)。

## 仓库结构

```text
.
├── report.md                   第 11 课最终项目报告
├── SPEC.md                     课程规约总入口
├── README.md                   本文件
├── AGENTS.md                   项目规则与七类核查清单
├── Makefile                    up / check / check-security / grade
├── docker-compose.yml          web / api / db / qdrant / rabbitmq / worker（仅 web 映射端口）
├── .env.example                环境变量模板，只写键名和占位
├── LICENSE                     未选择许可证说明
├── backend/                    Go api 与 worker
├── frontend/                   React 18 + Nginx + Playwright e2e
├── monitoring/                 Prometheus / Grafana / Alertmanager / 内部告警接收器
├── apitest/cases/              第 8 课异步判据与第 9 课 SQLi/XSS/CSRF 反例
├── scripts/                    门禁、验收、压测、观测、密钥扫描与镜像交付脚本
├── tests/                      安全单测、性能诊断、回归脚本与干净克隆实测证据
├── reports/                    审核记录、高风险三查、压测、反馈、先红后绿与第 11 课交付证据
├── deliverables/               录屏脚本与测试汇报大纲
├── docs/                       八类规范、数据字典、课次自查与贡献记录
├── openspec/                   长期 specs 与各课次 change（已归档 + 第 10 课增量）
└── archive/                    基线历史快照
```

## 第一次提交检查

| 检查项 | 现状 |
| --- | --- |
| README 有项目定位和克隆到启动步骤 | 有；`docker compose up --build -d --wait` |
| `.gitignore` 过滤依赖、构建产物、密钥、临时文件 | 有；含 `node_modules`、`dist`、`.env`、`reports/teacher-*`、`.env.acceptance` |
| LICENSE 或“未选择”说明 | 有；见下面“许可证” |
| 协作约定写进 README | 有；主干唯一、变更命名、提交依据、每人跑通、密钥边界 |
| `.env.example` 只写键名和占位 | 有 |
| 变更目录按 `YYYY-MM-DD-英文名` 命名 | 有；由 `scripts/spec_check.py` 校验 |
| 归档后的规约能在主干检索到 | 有；`openspec/specs/` 和 `openspec/changes/archive/` |
| 全部提交历史检索不到密钥 | `make check` / `make check-security` 的 `secret_scan.py` 全量扫描工作树、历史与镜像 |
| 主干保护、直接推送被拒绝 | 已在 GitHub 开启（`check`/`grade`/`verify` + 1 人批准 + `enforce_admins=true`） |
| 干净克隆独立跑通 | 已完成；记录见 `tests/evidence/business-clean-clone-20261204.md` 与 `mysql-clean-clone-20261204.md` |

## 协作约定

- **主干唯一**：`main` 是唯一主干且已开启保护规则；所有改动通过独立分支发 PR，经 CI 全绿与评审批准后合并。
- **每次改动一条变更**：命名 `YYYY-MM-DD-短横小写英文名`；验收通过后归档，归档规约并入 `openspec/specs/`。
- **提交信息写依据**：`<type>(<capability>): <task-id> <一句话>`，正文含 `Change:`、`Task:`、`Spec:`、`Verify:`。
- **密钥边界**：只放 `.env.example`；密钥不进代码、镜像、前端构建、日志、问题单和截图；泄露立即轮换并重写历史。

## 许可证

未选择许可证。课程作业保留所有权利；如需复用代码、规约或规范，请先联系作者。详见 [`LICENSE`](LICENSE)。

## 链接

- 团队仓库：https://github.com/HanoFleet/teamwork
- 课程主页：https://devops.hello1023.com/
