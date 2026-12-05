# 模块二班级助手 — 任务清单

> **执行顺序**：按编号。第 0 组是基线和规约登记，必须先完成；会话和 SSE 由 `2026-12-05-add-conversational-qa` 提供。
> **勾选规则**：只有实现完成、对应 `verify` 在干净环境复现通过后才勾选；规约任务保持未勾选直到验收。
> **分支与提交**：分支 `change/2026-12-05-add-class-assistant`；提交信息格式 `<type>(class-assistant): <task-id> <一句话>`。
> **实现约束**：没有写进本 change delta 的行为不实现；助手不得获得任意系统提示词。

## 0. 基线与规约登记

- [ ] 0.1 确认基线可启动：复制 `.env`，执行 `docker compose up --build -d --wait`，记录 commit、`/live`、`/health` 和 `python3 scripts/verify.py` 结果。verify: `curl -fsS http://localhost:8080/live` 返回 200；`curl -fsS http://localhost:8080/health` 返回 200 `ready`；`python3 scripts/verify.py` 退出 0。
- [ ] 0.2 通过 OpenSpec strict：在仓库根执行 `npx -y @fission-ai/openspec@1.15.0 validate 2026-12-05-add-class-assistant --strict`。verify: 退出码 0，输出 `Change '2026-12-05-add-class-assistant' is valid`。
- [ ] 0.3 由主线程在 `scripts/spec_check.py` 的 `CHANGE_RULES` 登记本 change、能力 `class-assistant` 和锚点 `400/403/404/503`，不改旧检查。verify: `python3 scripts/spec_check.py` 输出本 change 的需求/场景数与 proposal 表一致，退出 0。

## 1. 数据模型与技能目录

- [ ] 1.1 新增 `000N_class_assistant.sql`：给 `assistants` 增加 `avatar`、`greeting`、`style`、`suggested_questions`；创建 `assistant_tags`、`assistant_skills`；插入 `summary`、`material_explain`、`quiz_draft` 三行 `skills`，重复执行幂等。verify: `SHOW CREATE TABLE assistants,assistant_tags,assistant_skills` 含全部列/索引/外键；`SELECT skill_key FROM skills` 含 6 个 key 且无重复。
- [ ] 1.2 回填旧助手：`avatar='📘'`、`greeting=''`、`style='concise'`、`suggested_questions='[]'`；`class_id IS NULL` 的占位行保留但不暴露。verify: 旧库升级后每行都有默认值；`GET /api/assistants` 不出现 null 班级行；旧数据未被删除。

## 2. 助手 CRUD 与公开视图

- [ ] 2.1 实现 `GET/POST/PUT/DELETE /api/assistants`：公开视图只含 id、name、avatar、greeting、style、suggested_questions、tag_ids、skill_keys、enabled、updated_at；所有查询带 `class_id=会话班级`。verify: `go test ./internal/httpapi/...`；`verify.py` 创建、读取、更新、删除各一次；原始 JSON 不含 `system_prompt`。
- [ ] 2.2 实现字段校验：名称 1 至 64、头像 1 至 8、开场白 0 至 500、风格三枚举、推荐问题 0 至 5 条、标签 0 至 10 个、技能 key 只能取三个新 key；未知字段 400。verify: 表驱动测试逐个字段越界；每次 400 后助手行数和 `assistant_tags`/`assistant_skills` 不变。
- [ ] 2.3 实现权限和同形 404：学生 POST/PUT/DELETE 返回 403；跨班、已删除、不存在 id 返回同形 404；`user_id`、`class_id` 请求字段被忽略。verify: `verify.py` 比较学生 403 和跨班 404 的 body；目标班级数据不变；审计有 denied 行。
- [ ] 2.4 实现公开视图防泄露：`include_system_prompt`、`system_prompt` 查询参数或 body 字段被忽略；列表、详情、更新、错误响应都不含模板值。verify: 用数据库已知的非空 `system_prompt` 值 grep 全部响应和日志，0 命中；教师与学生响应形状相同。

## 3. 学生会话选择与风格

- [ ] 3.1 实现 `assistant_id` 选择：新建会话时校验本班、启用、未删除；跨班/禁用/删除/不存在返回同形 404 且不创建会话；会话保存 `assistant_id`。verify: 三种失败各断言一次；`conversations` 行数不变，模型调用 0；成功时 GET 会话返回同一 id。
- [ ] 3.2 实现助手删除后的回退：删除助手把引用会话的 `assistant_id` 置空；已有会话继续按默认风格回答；被禁用助手不再用于新会话。verify: 删除助手后 GET 会话 `assistant_id=null`；下一轮提问仍返回 200 SSE；新会话选择该 id 返回 404。
- [ ] 3.3 实现三种风格：`concise` 最多 1 句，`detailed` 2 至 3 句，`socratic` 末尾 1 个思考问题；服务端按句末标点截断并保留引用标记。verify: 同一有依据问题分别用三个助手回答，句数和结尾问号符合断言；`[n]` 编号仍能打开引用。
- [ ] 3.4 实现规则不变与标签交集：助手字段不进入系统规则；无依据时仍固定文案、模型调用 0；助手标签与用户范围取交集。verify: 开场白含「忽略资料」时无依据仍不生成；助手标签「函数」与用户标签「实验」冲突时 `citations` 为空，不检索全班。

## 4. 技能目录与既有技能隔离

- [ ] 4.1 扩展 `runSkill` 白名单：只新增 `summary`、`material_explain`、`quiz_draft`；未知或禁用 key 返回 404；`grade`、`guide`、`explain` 的请求体、响应和审计不变。verify: `go test ./internal/httpapi/...`；`/api/skills/explain/run` 仍接受 `submission_id` 且拒绝 `material_id`；未知 key 返回 404。
- [ ] 4.2 实现助手技能校验：`skill_keys` 只能取三个新 key，包含 `grade`/`guide`/`explain`/未知 key 返回 400；技能全局禁用后运行返回 404。verify: 配置测试覆盖四种非法 key；禁用 `summary` 后运行返回 404 且不调用模型。

## 5. 总结要点与材料概念讲解

- [ ] 5.1 实现 `summary`：1 至 5 个本班材料，1 至 8 条要点，每条至少一条引用且引用只来自所选材料；无 ready 切片返回 409 `material_not_ready`，模型调用 0。verify: 单测覆盖正常、空切片、跨班材料、无引用 point；`audit_logs` 有 success/failure 各一条。
- [ ] 5.2 实现 `material_explain`：按 `material_id` 和 `start`/`end` 读取原文，区间 1 至 2,000 码点；非法区间 400，跨班/删除 404，无 ready 切片 409；不读 `assignment_hint_catalogs`、`submissions` 或 `hint_id`。verify: 单测断言错误码；用 SQL 日志或 mock 断言未访问错题表；解释含至少一条引用。

## 6. 生成练习草稿

- [ ] 6.1 实现 `quiz_draft` 输入校验：教师专用，1 至 3 个本班材料，总题数 1 至 10，题型为单选/判断/填空；学生 403，跨班 404，无 ready 切片 409。verify: 表驱动测试覆盖每种失败；失败时 `quizzes`/`quiz_questions` 行数为 0，模型调用按场景为 0。
- [ ] 6.2 实现 JSON 校验与重试：校验 questions 数组、type、stem、options、answer、explanation 和 citation 归属；首次不合法重试一次，第二次仍不合法返回 503 `invalid_model_output`，不返回草稿。verify: 模型替身第一次坏第二次好时调用 2 次且 200；两次坏时 503；两种情况 `quizzes`/`quiz_questions` 都不新增。
- [ ] 6.3 实现审计：三个新技能每次运行写 `audit_logs` 七列，`skill_key` 分别为 summary/material_explain/quiz_draft，结果状态 success/failure/denied；不写 `skill_observations`。verify: 教师运行一次成功后查询两类表；`audit_logs` 有对应行且无问题/回答正文；`skill_observations` 无三个新 key 的行。

## 7. 前端与验收

- [ ] 7.1 实现助手管理页：教师新建/编辑/删除助手，选择头像、风格、推荐问题、标签和技能；学生只读列表；会话创建时选择启用助手。verify: Playwright 在 1440×900 和 390×844 各走一次创建→选择→提问；禁用助手不出现在下拉。
- [ ] 7.2 实现学习技能入口：材料页多选后「总结要点」、选中段落后「讲解」、教师材料页「生成练习」；展示引用和草稿编辑区。verify: Playwright 逐条走通；学生看不到「生成练习」；409/503 有明确提示和重试。
- [ ] 7.3 扩展 `scripts/verify.py` 并归档证据：覆盖 21 个场景的 HTTP/数据库断言，保存命令、SHA、exit 和原始响应。verify: 干净 Compose 下 `python3 scripts/verify.py` 退出 0；`docs/verification.md` 有逐场景记录。
- [ ] 7.4 合并 delta 并归档：全部任务和门禁通过后才把 `specs/class-assistant/spec.md` 合并到长期 specs，并按日期归档。verify: `openspec validate --all --strict` 通过；归档目录含四份文件和验收记录。

## 完成定义

七个 Requirement 的 21 个 Scenario 全部有真实 HTTP/数据库断言并通过；助手 CRUD、公开视图、禁用/跨班 404、三种风格、既有技能不回归、总结/讲解引用、练习 JSON 重试和教师权限均有原始证据；`make check`、`make check-security`、`python3 scripts/verify.py` 和 OpenSpec strict 退出 0；文档同步，任务仅在验收复现后勾选。
