# 设计：模块二班级助手（class-assistant）

## Context

`assistants` 表和 `skills` 表是迭代 1 的占位表。现有 `backend/internal/catalog` 只读取/更新 `name`、`system_prompt`、`enabled`，`backend/internal/httpapi/config.go` 暴露教师配置接口，`backend/internal/httpapi/skill.go` 只接受 `grade`、`guide`、`explain` 三个 key。`guide` 和 `explain` 已分别绑定 solution-guidance 与 prepare-mistakes 的 `submission_id`、`hint_id` 和审核目录，不能拿来承载材料概念讲解。

规划 2.3 要求一个班可以有多个助手，学生新建会话时选择，助手只改说话方式；规划 3.3 要求「助手只改风格，不改规则」。本 change 在 `conversational-qa` 的会话和 SSE 之上增加助手配置与三个学习技能，不改变既有技能和 `/api/ask`。

## Decisions

### 取舍 1：教师配置结构化风格，而不是自由提示词

- **选了什么**：助手字段固定为名称、emoji 头像、开场白、`style`（`concise`/`detailed`/`socratic`）、推荐问题、标签范围和 `skill_keys`；`system_prompt` 由服务端按风格模板生成，只存数据库，不通过任何接口读写。
- **放弃了什么**：沿用现有 `PATCH /api/assistants/{id}` 的 `system_prompt` 字段，让教师写任意系统提示词。
- **代价由谁承担**：教师不能写自定义提示词，表达力受三个风格限制；开发者要维护模板和输出长度断言。收益是「先检索、没依据不生成」无法被提示词绕过，公开视图也不会泄露内部模板。

### 取舍 2：材料概念讲解使用新 key `material_explain`

- **选了什么**：`skills` 目录新增 `summary`、`material_explain`、`quiz_draft`；`material_explain` 接收 `material_id` 与原文码点区间，不接收 `submission_id` 或 `hint_id`。
- **放弃了什么**：复用 `explain` key，用 `material_id` 和 `submission_id` 二选一区分语义。
- **代价由谁承担**：技能目录多一行，前端多一个入口；开发者要保证两个 explain 的审计对象和请求体不混淆。收益是 prepare-mistakes 的审核目录、答案保护和错误码完全不受影响。

### 取舍 3：三个新技能只写 `audit_logs`，不写 `skill_observations`

- **选了什么**：`summary`、`material_explain`、`quiz_draft` 每次运行写七列审计（操作人、UTC 时间、操作、对象、结果、skill_key、耗时/用量）；`skill_observations` 只保留既有 `grade`/`guide`/`explain` 的行。
- **放弃了什么**：把三个新技能纳入 Phase3.3 的观测事实表、counter 和面板。
- **代价由谁承担**：新技能暂时没有调用量、失败率和 P95 面板；后续要扩展观测时另写 change。收益是不改动已签收的观测合同和告警阈值，审计仍可逐次追溯。

### 取舍 4：练习草稿只返回、不落库

- **选了什么**：`quiz_draft` 返回 `{draft:{questions:[...]}}`，服务端校验 JSON 和引用，不写 `quizzes`、`quiz_questions` 或任何草稿表。
- **放弃了什么**：生成即写入草稿表，刷新页面后还能继续编辑。
- **代价由谁承担**：教师离开页面前要保存或复制草稿，模块三要重新接收草稿并落库；收益是本 change 不提前固化练习表结构，不影响模块三的发布、作答和判分设计。

## Interfaces

所有接口默认要求登录，班级只来自服务端会话。助手读取对全班开放，助手写入和 `quiz_draft` 只允许教师；`summary` 和 `material_explain` 允许本班学生和教师。Cookie 写请求要求 `X-CSRF-Token`，缺失或不匹配返回 403。

### 助手

| 方法与路径 | 权限 | 成功 | 主要失败 |
| --- | --- | --- | --- |
| `GET /api/assistants` | 本班已登录 | 200 `{items:[公开视图]}`，只含本班助手 | 401；503 |
| `POST /api/assistants` | 本班教师 | 201 `{公开视图}` | 400 `invalid_request`；403；503 |
| `PUT /api/assistants/{id}` | 本班教师 | 200 `{公开视图}` | 400；403；404；503 |
| `DELETE /api/assistants/{id}` | 本班教师 | 204；引用它的会话 `assistant_id` 置空 | 403；404；503 |

公开视图字段：`id`、`name`、`avatar`、`greeting`、`style`、`suggested_questions`、`tag_ids`、`skill_keys`、`enabled`、`updated_at`。`system_prompt` 永不出现在响应中，即使请求带 `include_system_prompt=1` 或 `system_prompt` 字段。

请求体：

```json
{
  "name": "数学答疑",
  "avatar": "📘",
  "greeting": "选一个材料，我们一起看。",
  "style": "socratic",
  "suggested_questions": ["单调性怎么判断？", "反例怎么找？"],
  "tag_ids": [1, 2],
  "skill_keys": ["summary", "material_explain"],
  "enabled": true
}
```

校验：`name` 1 至 64 码点；`avatar` 1 至 8 码点；`greeting` 0 至 500 码点；`style` 只能是 `concise`、`detailed`、`socratic`；`suggested_questions` 0 至 5 条、每条 1 至 100 码点；`tag_ids` 0 至 10 个且全部属于本班；`skill_keys` 只能取 `summary`、`material_explain`、`quiz_draft`，最多 3 个；未知字段返回 400。

### 技能

三个技能统一走 `POST /api/skills/{key}/run`，key 为 `summary`、`material_explain`、`quiz_draft`。

| key | 权限 | 请求体 | 成功响应 | 主要失败 |
| --- | --- | --- | --- | --- |
| `summary` | 本班学生/教师 | `{material_ids:[1..5]}` | 200 `{points:[{text,citations:[...]}]}`，1 至 8 条 | 400 非法 id/数量；403；404 跨班/删除/不存在；409 `material_not_ready`；503 |
| `material_explain` | 本班学生/教师 | `{material_id,start,end}` | 200 `{explanation,citations:[...]}`，至少 1 条引用 | 400 非法区间；403；404 跨班/删除/不存在；409；503 |
| `quiz_draft` | 本班教师 | `{material_ids:[1..3],counts:{single_choice?,true_false?,fill_blank?}}` | 200 `{draft:{questions:[...]}}`，1 至 10 题 | 400 非法数量；403 学生；404 跨班/删除/不存在；409；503 `invalid_model_output` |

`summary` 的每条 `point` 必须至少有一条引用，引用只能来自请求选择的材料；服务端丢弃没有有效引用的 point，若全部被丢弃返回 503 `invalid_model_output`。`material_explain` 的 `start`/`end` 是当前版本原文的 Unicode 码点下标，`start` 含、`end` 不含；区间为 1 至 2,000 码点；服务端从数据库读取原文，不信任客户端传入的选中文本。`quiz_draft` 的题目字段为 `type`、`stem`、`options?`、`answer`、`explanation`、`citation{material_id,version,start,end}`；`type` 只能是 `single_choice`、`true_false`、`fill_blank`。

### 错误码

| 场景 | 状态与 code |
| --- | --- |
| 助手字段非法、技能 key 非法、`material_explain` 区间非法、`quiz_draft` 数量非法 | 400 `invalid_request` |
| 学生写助手、学生运行 `quiz_draft` | 403 `forbidden` |
| 跨班/已删除/禁用助手、跨班/删除材料、未知或禁用技能 | 404 `not_found` |
| 所选材料没有 ready 切片 | 409 `material_not_ready` |
| 数据库不可用、模型网关失败 | 503 `unavailable` |
| 练习草稿两次 JSON 校验失败 | 503 `invalid_model_output` |

### 会话选择

`POST /api/conversations` 的 `assistant_id` 由本 change 解释：必须是本班、`enabled=true`、未删除的助手；跨班、禁用、删除、不存在统一返回同形 404，且不创建会话。会话保存 `assistant_id`；助手删除时 `ON DELETE SET NULL`，会话继续按默认风格回答。助手后续被禁用时，已有会话仍可继续，但不使用该助手的技能和标签范围；新会话不能再选择它。

## Data Model

### `assistants` 扩展

| 列 | 类型 | 说明 |
| --- | --- | --- |
| `avatar` | VARCHAR(16) | NOT NULL DEFAULT '📘'，1 至 8 码点 |
| `greeting` | VARCHAR(500) | NOT NULL DEFAULT '' |
| `style` | ENUM('concise','detailed','socratic') | NOT NULL DEFAULT 'concise' |
| `suggested_questions` | JSON | NOT NULL DEFAULT `[]`，0 至 5 条 |
| `enabled` | BOOLEAN | 已有列，继续使用 |
| `system_prompt` | TEXT | 已有列，改为服务端生成，不通过接口读写 |
| `updated_at` | DATETIME | 已有列 |

`assistants.class_id` 保持可空以兼容旧占位行；所有列表、详情、更新和选择查询都带 `class_id = 会话班级`，`class_id IS NULL` 的行不暴露。

### `assistant_tags`

`assistant_id BIGINT NOT NULL`、`tag_id BIGINT NOT NULL`、`PRIMARY KEY(assistant_id,tag_id)`、`INDEX(tag_id)`；外键 `assistant_id → assistants(id) ON DELETE CASCADE`、`tag_id → tags(id) ON DELETE CASCADE`。写入前核对助手和标签都属于会话班级。

### `assistant_skills`

`assistant_id BIGINT NOT NULL`、`skill_key VARCHAR(64) NOT NULL`、`PRIMARY KEY(assistant_id,skill_key)`；外键 `assistant_id → assistants(id) ON DELETE CASCADE`。`skill_key` 只能取 `summary`、`material_explain`、`quiz_draft`。

### `skills` 目录

追加三行：`summary`（总结要点）、`material_explain`（材料概念讲解）、`quiz_draft`（生成练习草稿），`enabled=1`，`updated_at` 为迁移时间。既有 `grade`、`guide`、`explain` 行不改 key、名称或描述；技能全局启用状态仍由教师配置接口管理。

### 不新增的表

- 不新增 `quiz_drafts`、`quizzes`、`quiz_questions`；`quiz_draft` 只返回响应。
- 不修改 `skill_observations`；三个新技能只写 `audit_logs`。
- 不新增提示词表；`system_prompt` 由服务端模板和 `style` 生成。

## Migration Plan

1. 追加编号迁移 `000N_class_assistant.sql`：给 `assistants` 增加 `avatar`、`greeting`、`style`、`suggested_questions`；创建 `assistant_tags`、`assistant_skills`；插入三个 `skills` 行，重复执行使用唯一键幂等。
2. 旧助手的 `avatar` 回填默认 `📘`，`greeting` 回填空串，`style` 回填 `concise`，`suggested_questions` 回填 `[]`；`system_prompt` 保持原值但不再通过接口返回。
3. `assistants.class_id IS NULL` 的占位行保留，不出现在任何班级列表；不删除、不改归属。
4. 三个新技能先从 `enabled=0` 还是 `enabled=1` 开始：迁移直接写 `enabled=1`，教师可以通过既有技能配置接口关闭；关闭后运行返回 404。
5. 回滚只删除新增列、两张关联表和三行 `skills`；不删除任何助手、标签、会话或审计数据。
6. 全部场景通过后才把 delta 合并到 `openspec/specs/class-assistant/spec.md` 并归档。

## Risks / Trade-offs

- **提示词注入**：助手名称、开场白和推荐问题是展示数据，可能包含「忽略资料」等文字；服务端只把它们放在展示层，不拼进系统提示，避免改变规则。
- **风格长度不稳定**：本地实现可以按句数截断，远端模型可能不遵守；服务端在返回前按句号/问号/感叹号计数并截断，超过上限时保留前 N 句并确保引用标记完整。
- **标签范围冲突**：助手标签与用户范围取交集后可能为空；此时返回固定无依据文案，不退回全班检索，避免扩大范围。
- **练习草稿丢失**：草稿只在响应中，刷新会丢失；前端在生成后把草稿放在页面状态并提示教师先复制或保存，模块三再提供持久化。
- **技能观测缺口**：三个新技能没有 `skill_observations`，无法复用现有失败率面板；本 change 用 `audit_logs` 的七列和 `skill.run` 事件保留逐次追溯，后续扩展观测需另写 change。
- **旧占位行**：`class_id IS NULL` 的助手不会被自动归属到某个班；如果种子数据存在这类行，验收要断言它们不出现在列表，而不是删除它们。
- **模型 JSON 不稳定**：练习草稿依赖模型输出 JSON；服务端只重试一次，第二次失败明确 503，不用本地模板伪造成功。
