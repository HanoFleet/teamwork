# 模块二问答反馈与教师洞察 — 任务清单

> **执行顺序**：按编号。第 0 组是基线和规约登记，必须先完成；消息和会话由 `2026-12-05-add-conversational-qa` 提供。
> **勾选规则**：只有实现完成、对应 `verify` 在干净环境复现通过后才勾选；规约任务保持未勾选直到验收。
> **分支与提交**：分支 `change/2026-12-05-add-qa-insights`；提交信息格式 `<type>(qa-insights): <task-id> <一句话>`。
> **实现约束**：没有写进本 change delta 的行为不实现；聚合不得返回提问人标识。

## 0. 基线与规约登记

- [ ] 0.1 确认基线可启动：复制 `.env`，执行 `docker compose up --build -d --wait`，记录 commit、`/live`、`/health` 和 `python3 scripts/verify.py` 结果。verify: `curl -fsS http://localhost:8080/live` 返回 200；`curl -fsS http://localhost:8080/health` 返回 200 `ready`；`python3 scripts/verify.py` 退出 0。
- [ ] 0.2 通过 OpenSpec strict：在仓库根执行 `npx -y @fission-ai/openspec@1.15.0 validate 2026-12-05-add-qa-insights --strict`。verify: 退出码 0，输出 `Change '2026-12-05-add-qa-insights' is valid`。
- [ ] 0.3 由主线程在 `scripts/spec_check.py` 的 `CHANGE_RULES` 登记本 change、能力 `qa-insights` 和锚点 `400/403/404/503`，不改旧检查。verify: `python3 scripts/spec_check.py` 输出本 change 的需求/场景数与 proposal 表一致，退出 0。

## 1. 数据模型与迁移

- [ ] 1.1 新增 `000N_qa_insights.sql`：创建 `message_feedback`（唯一键、外键、索引）；给 `messages` 增加 `question_normalized`、`question_hash` 和聚合索引。verify: `SHOW CREATE TABLE message_feedback,messages` 含全部列/索引；重复启动不重复执行；`schema_migrations` 有该版本。
- [ ] 1.2 回填 `question_normalized`/`question_hash`：优先 `reply_to_message_id`，缺失时取同会话更早的最近 user 消息；无法关联的置空，聚合排除。verify: 合成 3 条 assistant 消息（有 reply、无 reply 有更早 user、无 user）回填后分别得到规范化文本、正确文本、空哈希；SQL 计数与预期一致。

## 2. 消息反馈

- [ ] 2.1 实现 `POST /api/messages/{id}/feedback`：只接受 `rating` 为 `useful`/`unuseful`；只允许本人会话的 assistant 消息；user 消息 400 `invalid_target`；他人/跨班/删除/不存在 404。verify: `go test ./internal/httpapi/...`；`verify.py` 对本人、他人、跨班、删除、user 消息五种情况断言状态码和行数。
- [ ] 2.2 实现幂等 upsert 与评分切换：`(message_id,user_id)` 唯一；相同评分重复提交 200 且不新增行；切换评分更新原行和 `updated_at`。verify: 连续两次 useful 后 `message_feedback` 只有 1 行；改为 unuseful 后仍 1 行且 `rating` 变化；并发两个请求后仍只有 1 行。
- [ ] 2.3 接入 CSRF 与审计：缺少/错误 `X-CSRF-Token` 返回 403 且不写行；成功写 `message.feedback` success，拒绝写 denied；审计不含问题/回答正文。verify: 403 场景行数不变；成功后查询 `audit_logs` 的 object_id 为消息 id，grep 问题正文 0 命中。
- [ ] 2.4 实现反馈响应形状与错误码：成功统一返回 `{message_id,rating,created_at,updated_at}`；`rating` 非法 400，user 消息 400 `invalid_target`，他人/跨班/删除 404，缺少 CSRF 403，数据库不可用 503。verify: 表驱动测试逐码断言响应体只含四个字段；503 时不写 `message_feedback`；错误响应不含问题或回答正文。

## 3. 未命中问题聚合

- [ ] 3.1 实现 `GET /api/insights/unanswered`：教师专用，`days` 1 至 90 默认 30，`limit` 1 至 100 默认 50；只统计本班 `grounded=0` 且 citations 为空的 assistant 消息；按 `question_hash` 合并。verify: 两名学生问同一问题的空白/大小写变体，items 只有 1 条且 count=2；默认窗口排除 40 天前消息；`days=0` 返回 400。
- [ ] 3.2 实现隐私形状与权限：响应不含 `user_id`、`username`、`conversation_id`、`message_id`；学生调用 403；数据库不可用 503。verify: 原始 JSON 断言四个字段 0 出现；A1 学生 403；停 MySQL 后教师请求 503 且不返回 items。
- [ ] 3.3 写 `insights.view` 审计：object_id 为 `unanswered`，usage 只放 `days` 和 `count`，不含问题正文。verify: 查询 `audit_logs` 有 success 行；grep 问题正文和回答正文 0 命中。

## 4. 无用回答聚合

- [ ] 4.1 实现 `GET /api/insights/unuseful`：教师专用，窗口和分页同 unanswered；按 `question_hash` 合并，`answer_excerpt` 取同组最新 assistant 回答前 200 码点。verify: 两条同一问题的回答被标 unuseful 后 items 只有 1 条且 count=2，摘录来自较新回答且不超过 200 码点；`days=91` 返回 400。
- [ ] 4.2 实现跨班与删除排除：只查本班会话；B 班反馈和已删除会话的反馈不出现；学生 403；数据库不可用 503。verify: 合成 A/B 两班和一条已删除会话，A 班教师只看到 A 班未删除项；删除会话后 count 减少；数据库停止返回 503。
- [ ] 4.3 写 `insights.view` 审计：object_id 为 `unuseful`，不含摘录或回答正文。verify: `audit_logs` 有 success 行；grep 摘录文本 0 命中。
- [ ] 4.4 实现聚合排序与 limit：两个接口都按 `count DESC,last_seen DESC` 排序，`limit` 截断到 1 至 100，空结果返回 `items:[]` 而不是 404；`days` 与 `limit` 越界统一 400。verify: 构造 3 组不同计数，断言顺序；`limit=1` 只返回 1 条；无数据时 200 空数组；越界参数 400。

## 5. 删除级联与验收

- [ ] 5.1 验证删除级联：删除会话后消息为 0，`message_feedback` 相关行为 0，按原消息 id 反馈返回 404，聚合不再包含该问题。verify: `verify.py` 删除前后对比三张表计数；反馈 404 与不存在 id 同形；教师聚合 count 减少。
- [ ] 5.2 前端实现：消息下方「有用/没用」按钮和已选状态；教师班级管理页新增「没答上的问题」和「没用的回答」两个列表，显示计数和时间，不显示学生。verify: Playwright 学生反馈后按钮状态保持；教师页面能看到合并计数；学生直接访问教师页面被拒绝。
- [ ] 5.3 扩展 `scripts/verify.py` 并归档证据：覆盖 12 个场景的 HTTP/数据库断言，保存命令、SHA、exit 和原始响应。verify: 干净 Compose 下 `python3 scripts/verify.py` 退出 0；`docs/verification.md` 有逐场景记录。
- [ ] 5.4 合并 delta 并归档：全部任务和门禁通过后才把 `specs/qa-insights/spec.md` 合并到长期 specs，并按日期归档。verify: `openspec validate --all --strict` 通过；归档目录含四份文件和验收记录。

## 完成定义

四个 Requirement 的 12 个 Scenario 全部有真实 HTTP/数据库断言并通过；反馈幂等、评分切换、教师聚合计数、无提问人字段、删除级联、跨班 404、学生 403、数据库 503 和审计无正文均有原始证据；`make check`、`make check-security`、`python3 scripts/verify.py` 和 OpenSpec strict 退出 0；文档同步，任务仅在验收复现后勾选。
