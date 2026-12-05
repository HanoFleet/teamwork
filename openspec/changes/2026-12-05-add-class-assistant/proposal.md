# 模块二：班级助手（class-assistant）

## Why

`assistants` 和 `skills` 两张表目前只是占位：`assistants` 只有名称、`system_prompt`、`enabled`，没有头像、开场白、风格、推荐问题、标签范围或技能开放清单；`skills` 只登记了既有技能，没有总结要点、材料概念讲解和生成练习。规划 2.3 要求教师为本班配置多个助手，学生新建会话时选择助手，并且「不管用哪个助手，都遵守先检索、没依据不生成」。

现状还有两个必须明确的边界：

- 教师不应能写任意系统提示词来改变问答规则；助手只能改说话方式。
- 既有 `guide`、`explain` 已经被 Phase3.2 的引导和错题讲解占用；材料概念讲解不能复用 `explain` 的 `submission_id`/`hint_id` 语义。

本 change 只新增 `class-assistant` 能力：助手配置、公开视图、学生会话选择、风格约束、技能目录，以及总结要点、材料概念讲解、生成练习草稿三个技能。会话和 SSE 协议由 `2026-12-05-add-conversational-qa` 提供，本 change 不重复定义。

## What Changes

1. **助手字段与 CRUD**：助手增加 emoji 头像、开场白、风格、推荐问题、标签范围和技能开放清单；教师可新建、读取、更新、删除本班助手，学生写操作 403，跨班/不存在同形 404，非法字段 400。
2. **公开视图**：所有助手响应只返回公开字段，`system_prompt`、内部模板和提示词原文永不出现在列表、详情、更新响应或错误体中。
3. **学生会话选择**：学生新建会话时可选择本班一个启用助手；跨班、已删除、禁用和不存在的助手返回同形 404，且不创建会话；会话保存 `assistant_id`。
4. **助手只改风格**：`concise`、`detailed`、`socratic` 只影响句数和结尾追问，不改变检索优先、无依据不生成、班级隔离、引用校验和失败处理；助手标签范围与用户范围取交集，只缩小不扩大。
5. **技能目录关系**：`skills` 增加 `summary`、`material_explain`、`quiz_draft`，保留 `grade`、`guide`、`explain` 的 key 和语义；助手只能开放三个新 key，既有技能不被重映射。
6. **总结要点**：对 1 至 5 份本班材料生成 1 至 8 条要点，每条至少一条引用；切片未就绪返回 409 且不调用模型。
7. **材料概念讲解**：按材料 id 和原文码点区间解释选中段落，返回引用；不复用 prepare-mistakes 的 `explain`、`hint_id` 或 `assignment_hint_catalogs`。
8. **生成练习草稿**：教师选择 1 至 3 份材料生成 1 至 10 道题；服务端校验 JSON，首次不合法只重试一次，第二次不合法返回 503；草稿只返回给教师，不写 `quizzes`/`quiz_questions`。
9. **权限与审计**：助手配置和三个技能运行写 `audit_logs` 七列；本 change 的三个技能不写 `skill_observations`，既有 `grade`/`guide`/`explain` 观测不变。

## Out of Scope

- 不做会话生命周期、SSE 事件、停止、重新生成、追问改写和引用编号校验；这些属于 `2026-12-05-add-conversational-qa`。
- 不做消息反馈、未命中聚合和无用回答聚合；这些属于 `2026-12-05-add-qa-insights`。
- 不做练习发布、学生作答、判分、错题本和学情统计；`quiz_draft` 只返回草稿，不落库。
- 不允许教师编辑任意 `system_prompt` 或上传提示词模板；助手风格由服务端模板和三个枚举值决定。
- 不扩展 `skill_observations` 的表结构、指标、面板或告警；三个新技能只写 `audit_logs`。
- 不接入新的付费模型或外部模型网关；本地模式必须能完成总结、讲解和练习草稿。

## Alternatives Considered

| 候选方案 | 放弃原因 |
| --- | --- |
| 让教师直接编辑 `system_prompt` | 任意提示词可以改变「没依据不生成」和班级规则，无法用场景约束；改为三个风格枚举加服务端模板，代价是教师不能写自由提示词。 |
| 复用 `explain` key 做材料概念讲解 | `explain` 已绑定 prepare-mistakes 的 `submission_id`、`hint_id` 和审核目录；复用会让两个业务语义互相污染。新增 `material_explain`，代价是技能目录多一行。 |
| 把练习草稿直接写入 `quizzes`/`quiz_questions` | 模块三尚未实现练习发布和作答，提前落库会固化题目格式并产生未发布数据；本 change 只返回草稿，代价是刷新页面会丢失，教师需在页面内修改后由模块三保存。 |
| 三个新技能也写 `skill_observations` | Phase3.3 的观测合同只冻结了 `grade`/`guide`/`explain`，新技能的表结构、指标和面板未审定；本 change 只写七列审计，代价是暂时没有三技能观测面板，后续另写 change 扩展。 |
| 助手标签范围与用户范围取并集 | 取并集会让学生借助手绕过自己选择的范围，扩大可见材料；取交集只会更小，代价是冲突时可能没有依据，但仍返回固定无依据文案。 |

## Capabilities

### New Capabilities

- `class-assistant`：助手字段与 CRUD、公开视图、学生会话选择、风格约束、技能目录、总结要点、材料概念讲解、练习草稿和权限审计。

## Capability–Scenario Map

| Capability | 类型 | Requirement 数 | Scenario 数 | 主要失败路径 |
| --- | --- | ---: | ---: | --- |
| `class-assistant` | 新增 | 7 | 21 | 400 非法字段/技能 key/区间/模型 JSON、403 学生写配置/生成练习、404 跨班/禁用/未知、409 材料未就绪、503 模型/数据库 |

表内数字与 `specs/class-assistant/spec.md` 的 Requirement/Scenario 逐条对应，由 `scripts/spec_check.py` 和独立统计脚本复核。

## Failure Path Coverage

| 类别 | 代表场景 | 期望结果 |
| --- | --- | --- |
| 输入非法 | 名称超长、风格不在枚举、助手技能含未知 key、material_explain 区间非法、练习 JSON 不合法 | 400 `invalid_request`；配置、消息和草稿不变 |
| 无权限 | 学生新建/修改/删除助手，学生运行 `quiz_draft` | 403 `forbidden`；助手和草稿不变，模型调用 0 |
| 资源不可见 | 跨班助手、已删除助手、禁用助手、跨班材料、未知技能 | 同形 404；不创建会话、不返回材料正文、不执行技能 |
| 状态未就绪 | 所选材料没有 ready 切片 | 409 `material_not_ready`；不调用模型，不返回空要点冒充成功 |
| 模型输出不合法 | 练习草稿缺字段、选项数量错误、引用不在所选材料 | 首次重试一次；第二次 503 `invalid_model_output`；不返回草稿 |
| 外部依赖不可达 | MySQL 停止、模型网关超时 | 503 `unavailable`；不写配置、草稿或半条消息 |
| 审计缺失 | 助手配置和技能运行未写七列 | 视为验收失败；不把 `skill_observations` 缺失当成审计替代 |

## Success Criteria

- `npx -y @fission-ai/openspec@1.15.0 validate 2026-12-05-add-class-assistant --strict` 退出码为 0。
- 21 个场景逐条通过，覆盖助手 CRUD、公开视图、禁用/跨班 404、三种风格、既有技能不回归、总结/讲解引用、练习 JSON 重试和教师权限。
- 所有助手响应用真实 HTTP 断言不含 `system_prompt`，数据库中的提示词模板不出现在响应、日志或审计正文。
- 三个新技能各有一条成功和一条失败审计记录，`audit_logs` 七列齐全，`skill_observations` 不新增这三个 skill 的行。
- 本 change 的判据都写成可执行的 HTTP、数据库或审计断言，实现阶段不需要再补业务选择。

## Dependencies

- 依赖 `2026-12-05-add-conversational-qa` 的 `conversations.assistant_id`、`messages` 和 SSE 契约；本 change 只定义助手的配置、选择和技能，不重复定义会话协议。
- 依赖 `2026-10-14-upgrade-material-library` 的标签、当前版本、原文码点、页码和 ready 切片；总结、讲解和练习引用必须使用这些字段。
- 既有 `grade`、`guide`、`explain` 的合同来自已归档/活动 change；本 change 只增加目录项，不修改它们的请求、响应和审计。
