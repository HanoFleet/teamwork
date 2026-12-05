# 变更提案：2026-10-14-upgrade-material-library

| 项目 | 内容 |
| --- | --- |
| 变更名 | `2026-10-14-upgrade-material-library` |
| 阶段 | 阶段一：制定规约（只写规约，不实现） |
| 负责人 | 李斯坦（角色一：制定规约） |
| 评审 | 韩雅慧（角色二：开发系统）、禹霖（角色三：项目验收） |
| 基线 | 当前 main：已归档 async-grading/security-hardening，六服务 Compose，`/assignments`、`/task-audit` 已存在 |
| 规约入口 | `openspec/changes/2026-10-14-upgrade-material-library/specs/` |
| 归档状态 | 活动（未实现、未验收、未归档） |

## Why

当前 CampusClaw 已经能登录、按班级隔离、上传 txt/md、做关键字/向量/混合检索，并在没有依据时不生成回答；异步批改已经通过 RabbitMQ、outbox 和独立 worker 落地，`/assignments` 与 `/task-audit` 已有页面。材料库仍停留在“能检索的材料列表”，教师日常要用的几件事都做不了：

- `backend/internal/materials/` 只允许 `.txt` 和 `.md`，教师手里的 PDF、Word、PPT 无法入库。
- `backend/internal/httpapi/materials.go` 在上传请求里同步调用 `retrieval.IndexMaterial`，文件一大，请求就长时间不返回；页面上看不到“什么时候能搜到”。
- `backend/internal/retrieval/index.go` 重建索引时先删旧切片再写新切片，重建期间这份材料检索不到。
- `knowledge_chunks.start_offset/end_offset` 相对预处理后的文本，引用无法稳定回到原文；PDF/PPT 也没有页码或幻灯片号。
- 材料上传后不能编辑、替换或恢复历史版本；改一个错字只能删除重传，旧引用随之失效。
- 删除是硬删除，没有回收站；材料没有标签、排序和分页；学生没有阅读进度和收藏。
- `backend/internal/db/db.go` 用 `CREATE TABLE IF NOT EXISTS` 加 `ensureColumn`/`ensureIndex` 演进，无法记录版本；`backend/internal/httpapi/server.go` 信任 `X-Forwarded-For` 第一段；`backend/internal/embed/embed.go` 把向量维度写死为 256；`frontend/src/App.tsx` 是 668 行单体；`localStorage` 只保存 `campusclaw-theme` 和 `campusclaw-view`，不再保存 Bearer 令牌。

这些事实不需要读代码也能核对：它们分别对应现有接口的行为、README 的“范围”段和归档规约的条款。本 change 只修材料库和它依赖的底座，不改动异步批改链路。

## What Changes

1. **建立可演进的数据库迁移**：新增 `schema_migrations`，把当前 main 的全部 DDL 固化为 `0001_baseline.sql`（含基础表、`ensureColumn`/`ensureIndex` 结果、`csrf_nonces`、`assignment_hint_catalogs`、`skill_observations`），后续变更按编号追加；已有数据库不清空即可升级。
2. **支持常见教学文件**：新增 `.pdf`、`.docx`、`.pptx` 的扩展名白名单、文件头/压缩包校验、文字抽取、页码/幻灯片边界；扫描件、加密、损坏文件当场拒绝且无残留。
3. **把索引改成后台任务**：上传请求只做校验、抽取和事务写入，提交后把材料加入进程内队列并立即返回 201；材料暴露 `pending/indexing/ready/failed` 和失败原因，前端每 2 秒轮询，失败可重试。材料索引不占用异步批改的 RabbitMQ 队列。
4. **重建索引改为先建后换**：`knowledge_chunks` 增加 `generation`；新 generation 全部 ready 后才切换，重建期间旧索引照常可用，失败只清理新 generation。
5. **把引用固定到原文**：切片起止位置改为当前版本原文的 Unicode 码点下标，PDF 记录 `start_page/end_page`，PPT 记录 `start_slide/end_slide`；引用保存材料 id、版本号、原文区间和当时摘录，旧版本引用显示“原文已更新”。
6. **增加材料版本历史**：编辑、替换、恢复都追加新版本，旧版本不可改写；保存带 `base_version`，冲突返回 409 和最新内容；支持列出、读取、比较和恢复任意版本。
7. **增加材料库日常操作**：批量上传（最多 20 个文件）、删除/撤销/回收站/彻底删除、标签、重命名、排序、分页、阅读进度、收藏和最近阅读。
8. **拆分前端并统一反馈**：把 `App.tsx` 拆为 `pages/` 与 `components/`，路由进入 URL，提供桌面左栏/窄屏底栏、全局搜索、骨架屏、空状态、503 重试和草稿保留；保留 `/assignments`、`/task-audit` 现有页面；`localStorage` 只保留主题、视图和草稿键。
9. **修复已知底座问题**：登录失败计数落 MySQL 并只信可信代理 IP；`EMBEDDING_DIM` 配置化且 Qdrant 集合名带维度；CSP、附件下载头和上传归档资源限制；新写接口复用 security-hardening 的 CSRF/Origin 校验，`X-CSRF-Nonce` 只用于技能/助手配置。日志、`/live`/`/health`/`/ready`、优雅停机和异步批改由已归档 change 提供，本 change 不重复修改。

以上每一条都能单独演示或被测试；第 1、2、3、9 条是第 4 至 8 条的前置。平台骨架、日志、就绪检查、优雅停机、RabbitMQ 批改链路由归档 change 提供。

`teacher_b` 只是测试夹具，不是生产种子：`db.Seed` 仍只创建 `teacher_a`、`student_a1`、`student_b1`；测试脚本在 B 班用 `INSERT ... SELECT` 复制 `teacher_a` 的 bcrypt 哈希创建 `teacher_b`，测试结束删除其会话和用户。这样跨班 404 和教师写权限可以用真实教师身份验证，又不把第四个账号带进生产种子。

## Out of Scope（本次不做）

- **不做会话历史、追问、SSE 流式回答、班级助手和新的 AI 技能**。它们属于模块二，本 change 只保留现有 `/api/ask` 的非流式行为。
- **不做课程单元、练习、错题、公告、通知和学情统计**。现有 `/assignments`、`/task-audit` 保留不动，本 change 不新增作业功能。
- **不做邀请码注册、CSV 批量导入和口令重置**。账号仍然只有预置的三个，注册属于模块三。
- **不做超级管理员，不做 AI 批改作业，不用 JWT 替代既有会话**。超级管理员会让跨班 404 失去证明力；批改和鉴权不在本轮范围。
- **不为材料索引引入 Redis、外部消息队列或对象存储**。材料索引用进程内队列加数据库状态；现有 RabbitMQ 只服务异步批改，不混用队列。
- **不引入 UI 框架或富文本编辑器**。前端只新增 `diff` 一个运行时依赖，编辑用文本框加实时预览，差异在前端计算。
- **不直接修改已归档的 `openspec/specs/`**。所有行为变化写成本 change 的 delta，验收通过后才合并并归档。
- **不实现学习路径、练习、错题、通知、班级管理和学情统计页面**。导航项必须显示为禁用，直接输入 URL 不注册路由；`/assignments` 和 `/task-audit` 不受此限制。

## Alternatives Considered（放弃的候选方案）

| 候选方案 | 为什么放弃 |
| --- | --- |
| 继续用 `CREATE TABLE IF NOT EXISTS` 加手工 `ALTER` 升级 | 无法在干净环境复现，也无法判断某个库升到了哪一版；已有数据升级只能靠人记。编号迁移能记录版本和校验和，失败可定位。代价是首次要把当前全部 DDL 固化成 `0001`，由开发者承担。 |
| 把文件抽取也放到后台队列 | 扫描件、加密、损坏文件会先返回成功，教师很久以后才知道失败；“上传要么全有要么全无”也很难保证。抽取放在请求内，索引放后台，代价是上传请求仍受 PDF 抽取的 10 秒上限约束。 |
| 重建索引继续先删后建 | 重建期间材料检索不到，违反“旧索引在新索引完成前可用”。先建后换需要多一列 `generation` 和一次切换事务，代价由开发者承担，收益是重建期间检索不中断。 |
| 版本历史用覆盖式或只保留当前版本 | 旧引用无法解释，恢复和审计都不可能。追加式版本会让存储随编辑增长，彻底删除前不自动清理，代价是磁盘占用，收益是可追溯。 |
| 复用 RabbitMQ 做材料索引队列 | 异步批改的 202、outbox、重试和死信语义会与材料索引的 2 秒轮询、generation 切换混在一起，故障面扩大。保留进程内队列加 `materials.index_status`，代价是只支持单实例，与现有单实例约束一致。 |
| 把 CSRF token 持久化到 localStorage | 任意 XSS 都能读走 token；现有前端把 token 放在内存，页面刷新后从 `GET /api/me` 重新获取。代价是刷新后要重新取 token，收益是减少持久化面。 |
| 引入 UI 框架或现成 Markdown 编辑器 | 会显著增加包体、主题适配和验收面；本阶段只需要文本框、预览和差异视图。代价是交互不如成熟编辑器丰富，收益是依赖少、可控。 |

## Capabilities

### New Capabilities

- `material-library`：批量上传与逐文件进度、回收站、标签与分页、编辑与版本历史、文件替换、原文定位、阅读进度、最近阅读与收藏、统一错误形状。

### Modified Capabilities

- `platform-foundation`：六服务 Compose、版本化迁移、页面壳层、快捷搜索、索引与嵌入配置。该能力在 `openspec/specs/` 已有长期规约，因此从 New 移到 Modified。
- `auth-upload`：登录限流持久化与可信 IP、角色写权限、多格式上传与异步索引、预置数据夹具、Compose 与 Web 安全。
- `knowledge-retrieval`：异步索引与状态、当前 generation 检索、已删除材料过滤、原文码点与版本化引用、重建先建后换。

## 变更规模例外

本 change 保留 4 个 capability / 26 个 Requirement，超过通常的 20 条建议上限。理由是：多格式上传、版本化引用、迁移底座、页面壳层共享同一套 schema 与验收链，拆成多个 change 会重复评审迁移和页面壳层。影响是评审面和验收面较大，场景需要分批执行。替代检查是：每个 capability 独立跑 `openspec validate --strict`，`scripts/spec_check.py` 校验场景三段式和 map，`make check`、`make check-security`、`make grade` 分链验证。该例外在本 change 归档后失效，长期事实以 `openspec/specs/` 为准。

## Capability–Scenario Map（能力与场景对应）

| Capability | 类型 | Requirement 数 | Scenario 数 | 主要失败路径 | 验收证据 |
| --- | --- | ---: | ---: | --- | --- |
| `platform-foundation` | 修改 | 8 | 34 | 400/401/403/404/503、迁移失败、端口越界 | Go 单测、`verify.py`、Playwright、`docker compose config` |
| `material-library` | 新增 | 6 | 88 | 400/403/404/409/413/503、用户伪造字段 | `verify.py`、Go 单测、Playwright、数据库查询 |
| `auth-upload` | 修改 | 7 | 54 | 400/401/403/404/413/503、重启后锁定 | `verify.py`、curl、数据库查询 |
| `knowledge-retrieval` | 修改 | 5 | 39 | 400/403/404/503、重建失败保留旧索引 | `verify.py`、Go 单测、Qdrant 查询 |
| **合计** |  | **26** | **215** |  |  |

每个 Requirement 至少有一个 Scenario；没有 Scenario 的 Requirement 不允许出现。四个能力的具体条款见 `specs/<capability>/spec.md`，任务与场景的对应关系见 `tasks.md` 每条的 `verify`。

## Failure Path Coverage（失败路径覆盖）

| 类别 | 本 change 的代表场景 | 期望可观测结果 |
| --- | --- | --- |
| 输入非法 | 非法扩展名、伪造 PDF 头、加密 PDF/Office、损坏 Office、超过 100 MiB 解压、超过 2,000,000 字符、10 秒超时、非法分页/排序、非法标签、非文本格式编辑、空查询 | 400/413；无文件、无数据库行、无版本 |
| 无权限 | 学生上传/批量上传/编辑/删除/重建/读取回收站、客户端声明 `role=teacher`、Cookie 写请求缺少 CSRF | 403；相关表和目录计数不变 |
| 资源不存在或不可见 | 跨班 id、已删除材料、非法 id、永不存在的 id；同班他人的进度/收藏 | 同形 404：状态码、Content-Type、body 逐字节相同（忽略 X-Request-ID/Date）；他人私有数据不可通过任何 id 读取 |
| 外部依赖不可达 | Qdrant 停止、数据库停止、嵌入失败、RabbitMQ 停止、迁移失败 | `keyword` 仍可用；`vector`/`hybrid` 503；`/live` 不查库、`/health` 返回依赖状态；材料 `failed` 可重试；批改任务保持 pending；迁移失败启动退出 |
| 并发冲突 | 两个窗口基于同一 `base_version` 保存 | 后者 409，含 `current_version` 和最新正文，旧内容不被覆盖 |
| 边界值 | 20/21 个文件、20 MiB、`page_size` 100/101、800/80 切分、0.35 阈值、`k=60`、95% 已读、2 秒轮询/节流 | 边界内成功，越界返回 400/413 或按规则过滤 |

## Compatibility and Existing Contracts

本 change 保留以下既有底线，任何新接口都不得破坏：

1. 班级只来自服务端会话，请求里的 `class_id` 一律忽略。
2. 跨班、已删除和不存在 id 都返回同形 404；响应不泄露资源是否存在；同班他人的进度和收藏不可通过任何 id 或查询参数读取。
3. 没有依据就不生成；`/api/ask` 的非流式协议和 `citations` 顺序保持不变。
4. 六服务 Compose 为 web/api/db/qdrant/rabbitmq/worker；只有 web 映射宿主端口；RabbitMQ 与 worker 有健康检查；密钥只在服务端环境变量。
5. `/live` 不查数据库，依赖状态由 `/health` 提供；异步批改的 202、outbox、RabbitMQ 和独立 worker 语义不变。
6. 上传的文件、`materials`、`material_versions`、`knowledge_entries` 要么全部写入，要么全部不写。
7. 不做超级管理员，不让 AI 给作业打分。
8. 网页只依赖 HttpOnly Cookie；Bearer 令牌只为 curl 和验收脚本保留；Cookie 写请求带 `X-CSRF-Token`，`X-CSRF-Nonce` 只用于技能/助手配置。
9. `/assignments`、`/task-audit` 现有路由保留；`localStorage` 只保存主题、视图和草稿。
10. `teacher_b` 只是测试夹具，生产种子仍只有 `teacher_a`、`student_a1`、`student_b1`。

与后续 change 的关系：模块二（会话、追问、SSE、助手、技能）和模块三（邀请码、单元、作业、练习、通知、学情）不在本 change 内。本 change 只提供它们依赖的材料、索引、版本和页面壳层；后续 change 必须另行写 delta，不得直接把本 change 的规约当作已实现功能。

## Success Criteria（完成现象）

- `npx -y @fission-ai/openspec@1.15.0 validate 2026-10-14-upgrade-material-library --strict` 退出码为 0，无 error、无 warning。
- `python3 scripts/spec_check.py` 和 `python3 scripts/standards_check.py` 退出码为 0：前者检查四份文件、场景三段式、失败路径和任务清单；后者检查八类工程规范、规则入口和检查列。
- `make check`、`make check-security`、`make grade` 退出码为 0；任何一项失败都不得归档。
- 四份文件齐备：`proposal.md`、`design.md`、`specs/*/spec.md`、`tasks.md`。
- 26 个 Requirement、215 个 Scenario 与 Capability–Scenario Map 逐行一致；每条 Requirement 至少一组 Scenario。
- 数值判据具体：20 个文件、20 MiB、2 秒、800/80 字、0.35、`k=60`、100 条分页、95% 已读、409/413/503 等均可直接转成测试断言。
- 另起一次不带历史上下文的会话，只给仓库路径和变更名，执行者能按 `tasks.md` 的编号顺序实现，且问不出规约未回答的行为问题。
- 本 change 的实现若发现冲突，必须先在 delta 里改，再改代码。

## Open Questions

没有留给实现阶段的业务选择。实现若发现规约冲突或缺口，先修改本 change 的 delta，再修改代码；不得用实现细节反向解释规约。
