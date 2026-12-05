# 设计：模块二问答反馈与教师洞察（qa-insights）

## Context

`conversational-qa` 引入 `messages`：每条 assistant 消息有 `grounded`、`citations_json`、`retrieval_query`、`reply_to_message_id`，删除会话时消息级联删除。`class-assistant` 只改变回答风格，不改变消息结构。现有 `audit_logs` 已有七列，教师只能查询本班审计，学生查询返回 403；`message_feedback` 和问答聚合尚不存在。

规划 2.3 要求每条回答可标有用/没用，教师能看到本班最近没命中依据的问题和被标没用的回答，相同问题合并计数，且只显示问题本身、不显示提问人。本 change 在消息表上增加反馈和两个只读聚合接口，不建统计表、不缓存、不导出。

## Decisions

### 取舍 1：反馈按消息唯一，而不是按会话或按轮次追加

- **选了什么**：`message_feedback` 以 `(message_id,user_id)` 唯一；同一评分重复提交幂等，切换评分更新原行并刷新 `updated_at`。
- **放弃了什么**：每次点击都追加一行，保留完整评分历史。
- **代价由谁承担**：只能看到当前评分，看不到学生改主意的过程；开发者要处理并发 upsert。收益是聚合计数稳定，同一学生不会因为反复点击把一条回答计成多次。

### 取舍 2：直接查询业务表，而不是新建统计表或定时预聚合

- **选了什么**：`GET /api/insights/unanswered` 和 `/unuseful` 直接对 `messages`、`message_feedback` 做带 `class_id` 和时间窗的聚合，按 `question_hash` 分组。
- **放弃了什么**：新建 `qa_insight_daily` 统计表、定时任务或物化视图。
- **代价由谁承担**：每次打开教师洞察都执行一次聚合查询，数据量大时需要索引；收益是没有一致性窗口，删除会话后聚合立即排除，不需要补偿任务。

### 取舍 3：聚合结果不返回提问人，也不返回会话 id

- **选了什么**：两个接口只返回 `question`、`count`、`first_seen`、`last_seen`（无用回答另加 `answer_excerpt`），不返回 `user_id`、`username`、`conversation_id`、`message_id`。
- **放弃了什么**：返回提问人或消息 id，方便教师直接跳转和跟进。
- **代价由谁承担**：教师无法从洞察页直接定位学生，只能通过问题内容判断是否需要补材料；收益是洞察不会变成点名或窥探工具，符合规划 2.3 的隐私要求。

### 取舍 4：删除会话硬级联，而不是软删除

- **选了什么**：`DELETE /api/conversations/{id}` 在同一事务删除消息；`message_feedback` 通过 `ON DELETE CASCADE` 随消息删除；聚合只查存在的行。
- **放弃了什么**：软删除 `deleted_at`，保留数据以便恢复或审计统计。
- **代价由谁承担**：会话删除后不可恢复，历史反馈计数立即减少；收益是 404、级联和聚合规则只有一套，不需要在每个查询里补 `deleted_at IS NULL`。

## Interfaces

所有接口默认要求登录，班级只来自服务端会话；请求体里的 `user_id`、`class_id` 一律忽略。Cookie 写请求要求 `X-CSRF-Token`，缺失或不匹配返回 403。

### 反馈

`POST /api/messages/{id}/feedback`

```json
{"rating":"useful"}
```

- `rating` 只能是 `useful` 或 `unuseful`；其他值、缺失或多余字段返回 400 `invalid_request`。
- 目标必须是当前用户自己会话中的 assistant 消息；user 消息返回 400 `invalid_target`。
- 他人、同班他人、跨班、已删除和不存在的消息返回同形 404 `not_found`。
- 成功返回 200 `{message_id,rating,created_at,updated_at}`；相同评分重复提交返回同一形状，`created_at` 不变；切换评分更新 `rating` 和 `updated_at`。

### 教师洞察

| 方法与路径 | 权限 | 查询参数 | 成功响应 |
| --- | --- | --- | --- |
| `GET /api/insights/unanswered` | 本班教师 | `days` 1 至 90，默认 30；`limit` 1 至 100，默认 50 | 200 `{window:{from,to},items:[{question,count,first_seen,last_seen}]}` |
| `GET /api/insights/unuseful` | 本班教师 | `days` 1 至 90，默认 30；`limit` 1 至 100，默认 50 | 200 `{window:{from,to},items:[{question,answer_excerpt,count,first_seen,last_seen}]}` |

- `items` 按 `count DESC, last_seen DESC` 排序；`question` 取同组第一条非空规范化问题文本；`answer_excerpt` 取同组最新一条 assistant 回答的前 200 个 Unicode 码点。
- `unanswered` 只统计 `role='assistant' AND grounded=0 AND citations_json` 为空数组的消息；`unuseful` 只统计存在 `rating='unuseful'` 反馈的 assistant 消息。
- 两个接口都只查 `messages.class_id = 会话班级`，并通过 `conversations.user_id = messages.user_id` 或消息自身 `class_id` 保证不跨班；不返回任何用户或会话字段。
- 学生调用返回 403 `forbidden`；非法 `days`/`limit` 返回 400 `invalid_request`；数据库不可用返回 503 `unavailable`。

### 审计

- 反馈成功写 `audit_logs`：`operation='message.feedback'`、`object_type='message'`、`object_id=<message_id>`、`result_status='success'`，`skill_key` 为空；反馈被拒绝写 `denied`。
- 洞察查询写 `audit_logs`：`operation='insights.view'`、`object_type='insight'`、`object_id='unanswered'` 或 `'unuseful'`、`result_status='success'` 或 `denied`，`usage` 只放窗口天数和返回条数。
- 审计行 MUST NOT 含问题正文、回答正文、摘录、提示词、用户名或会话 id；`object_id` 只能是消息 id 或洞察名称。

## Data Model

### `message_feedback`

| 列 | 类型 | 约束/说明 |
| --- | --- | --- |
| `id` | BIGINT | PK AUTO_INCREMENT |
| `message_id` | BIGINT | NOT NULL，FK `messages(id) ON DELETE CASCADE` |
| `class_id` | BIGINT | NOT NULL，FK `classes(id)` |
| `user_id` | BIGINT | NOT NULL，FK `users(id)` |
| `rating` | ENUM('useful','unuseful') | NOT NULL |
| `created_at` | DATETIME | NOT NULL |
| `updated_at` | DATETIME | NOT NULL |

唯一键：`uq_feedback_message_user(message_id,user_id)`；索引：`idx_feedback_class_rating_updated(class_id,rating,updated_at)`、`idx_feedback_message(message_id)`。

### `messages` 聚合列

| 列 | 类型 | 说明 |
| --- | --- | --- |
| `question_normalized` | VARCHAR(512) | assistant 消息对应的 user 问题，去首尾空白、折叠连续空白、英文转小写 |
| `question_hash` | CHAR(64) | `SHA-256(question_normalized)` 的十六进制；聚合按它分组 |

索引：`idx_messages_class_grounded_hash(class_id,grounded,question_hash)`、`idx_messages_class_created_insight(class_id,created_at)`。

`question_normalized` 和 `question_hash` 在 assistant 消息持久化时填充；本 change 的实施任务包括扩展 `conversational-qa` 的消息写入路径。迁移为已有 assistant 消息回填：优先取 `reply_to_message_id` 指向的 user 消息，缺失时取同一会话中 id 小于该 assistant 消息的最近一条 user 消息；两者都没有时置为空串和空哈希，聚合排除。

### 不新增的表

- 不新增 `qa_insights`、`qa_insight_daily` 或缓存表。
- 不新增 `users`、`conversations` 的身份展示列。
- 不扩展 `skill_observations`；问答反馈和洞察不是技能运行。

## Migration Plan

1. 追加编号迁移 `000N_qa_insights.sql`：创建 `message_feedback`；给 `messages` 增加 `question_normalized`、`question_hash` 和两个索引。
2. 回填已有 assistant 消息的 `question_normalized`/`question_hash`，规则见 Data Model；无法关联 user 问题的行置空，不回填猜测内容。
3. `message_feedback` 初始为空；不写种子反馈，不修改任何 assistant 消息正文。
4. 迁移只增列、增表、增索引，不改既有列类型；旧代码仍能读写 `messages`，新列对旧代码可空/有默认值。
5. 回滚只删除 `message_feedback` 和新增列/索引；不删除消息、会话或审计数据。
6. 全部场景通过后才把 delta 合并到 `openspec/specs/qa-insights/spec.md` 并归档。

## Risks / Trade-offs

- **聚合查询成本**：窗口查询会扫描本班消息；用 `(class_id,grounded,question_hash)` 和 `(class_id,created_at)` 索引限制范围，超过 90 天不提供。
- **规范化误差**：只做去空白、折叠空白和英文小写，不做同义词合并；语义相同但措辞不同的问题会分开计数，这是可解释的边界，不用模型猜合并。
- **摘录隐私**：`answer_excerpt` 可能包含学生问题中的个人信息；接口只给本班教师，审计不写摘录，页面不提供导出。
- **硬删除不可恢复**：删除会话后反馈和聚合计数立即消失；这是 `conversational-qa` 的删除语义，本 change 不引入软删除或回收站。
- **并发反馈**：两个请求同时切换评分时以唯一键 upsert，最后写入者生效；不保留评分历史，计数始终按当前行。
- **空分组**：`question_hash` 为空的消息不进入聚合；迁移无法关联 user 问题的旧消息不会用 assistant 回答冒充问题。
