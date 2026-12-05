# 设计：模块二会话式问答（conversational-qa）

## Context

基线只有单轮问答：`backend/internal/httpapi/search.go` 的 `ask` 读取 `query` 与客户端 `messages`，调用 `backend/internal/retrieval/service.go` 的 `Ask`；`Ask` 做一次本班混合检索，最多取 4 条切片，没命中时返回固定文案且不调用模型，命中时把依据交给 `backend/internal/chat`，返回 `{answer,citations}`。认证使用 HttpOnly Cookie 与 Bearer，班级只来自会话，跨班和不存在资源同形 404。`conversations`、`messages` 表尚不存在，前端没有 `/ask/:conversationId` 路由。

本 change 在现有检索和对话模块之上增加会话层和流式层，不替换 `/api/ask`。浏览器通过 Nginx 访问 Go；SSE 必须关闭 Nginx 缓冲。MySQL 是会话、消息和引用的唯一事实来源；模型网关只接收服务端构造的历史和依据。

## Decisions

### 取舍 1：服务端持久化历史，而不是客户端回传上下文

- **选了什么**：每轮从 `messages` 读取该会话的历史，按 `id` 升序、排除 `superseded_by` 非空的行，只把 `user` 与 `assistant` 两类消息交给模型。客户端只提交本轮 `content`。
- **放弃了什么**：沿用 `/api/ask` 的 `messages` 数组，让客户端携带历史。
- **代价由谁承担**：服务端每轮多一次按会话和 id 的索引查询，开发者要处理长会话截断；客户端不能离线拼历史。收益是 system 注入、伪造 assistant 回答和跳过历史在协议层不可能。

### 取舍 2：SSE 单向流，而不是 WebSocket

- **选了什么**：`POST /api/conversations/{id}/messages` 返回 `text/event-stream`，事件为 `citations`、`delta`、`done`，错误为 `error`；Go 用 `http.Flusher` 推送，响应头 `X-Accel-Buffering: no`。
- **放弃了什么**：WebSocket 双向连接、客户端在同一条连接上发送停止帧。
- **代价由谁承担**：停止只能通过断开 HTTP 连接表达，浏览器需要 `AbortController`；开发者要保证连接断开后取消模型请求。收益是代理配置简单，curl 和测试脚本都能读取事件流。

### 取舍 3：只在 `done` 时原子落库，而不是逐 delta 落库

- **选了什么**：生成期间在内存缓冲回答和引用，收到模型结束信号后在一个事务里写入 assistant 消息、引用、`retrieval_query` 和替代关系，再发送 `done`。
- **放弃了什么**：每个 `delta` 都更新数据库，刷新页面能看到已生成的部分。
- **代价由谁承担**：单条回答最多缓冲 32,000 个 Unicode 码点，超限发送 `error` 且不落库；进程崩溃会丢失正在生成的回答。收益是停止、断线和模型失败都不会留下半条回答。

### 取舍 4：引用先全量下发，越界标记在流内剔除

- **选了什么**：`citations` 事件先发送本轮全部依据；服务端在转发 `delta` 时删除 `[0]` 和大于依据数量的编号，并暂存跨 delta 的未闭合 `[数字`，在流结束时决定 `citation_status`。
- **放弃了什么**：等回答生成完再统一改写引用编号，或把越界标记留在正文让前端处理。
- **代价由谁承担**：服务端需要最多 8 个字符的标记缓冲和一次编号解析；前端在 `done` 时按 `used_citations` 标记未使用依据。收益是 `citations → delta → done` 顺序固定，正文不会出现无法打开的编号。

## Interfaces

所有接口默认要求登录，班级只来自服务端会话；请求体里的 `user_id`、`class_id` 一律忽略。错误体统一为 `{"error":"<code>"}`。写接口使用 Cookie 时仍要求 `X-CSRF-Token`，缺失或不匹配返回 403。

### 会话

| 方法与路径 | 权限 | 成功 | 主要失败 |
| --- | --- | --- | --- |
| `GET /api/conversations` | 本人 | 200 `{items:[{id,title,assistant_id,scope,message_count,created_at,updated_at}]}`，按 `updated_at DESC, id DESC` | 401；503 |
| `POST /api/conversations` | 本人 | 201 `{id,title,assistant_id,scope,created_at,updated_at}`；`title` 默认「新会话」 | 400 `invalid_request`；403；503 |
| `GET /api/conversations/{id}` | 本人 | 200 `{id,title,assistant_id,scope,messages:[...]}`，消息按 `id ASC`，排除被替代回答 | 404（他人/跨班/不存在同形）；503 |
| `PATCH /api/conversations/{id}` | 本人 | 200 `{id,title,updated_at}`；`title` 1 至 100 码点 | 400；403；404；503 |
| `DELETE /api/conversations/{id}` | 本人 | 204；同一事务删除消息及依赖消息的反馈 | 403；404；503 |

`scope` 形状为 `{material_ids?:number[],tag?:string,unit_id?:number}`，三者互斥；会话保存默认范围，消息可覆盖。`assistant_id` 由 `class-assistant` 能力使用；本 change 只保存和返回，不解释助手字段。

### 消息与 SSE

`POST /api/conversations/{id}/messages` 请求体：

```json
{"content":"那它的反例呢？","scope":{"material_ids":[1]},"regenerate_message_id":123}
```

- 正常提问：`content` 为 1 至 4,000 个 Unicode 码点；`regenerate_message_id` 省略。
- 重新生成：`content` 必须为空，`regenerate_message_id` 必须是本会话一条未被替代的 assistant 消息；服务端读取它前面的 user 问题。
- 出现 `messages`、`system`、`assistant`、`role`、`user_id`、`class_id` 任一字段返回 400 `invalid_request`。
- `scope` 同时出现多个字段返回 400 `invalid_scope`；`material_ids` 1 至 20 个，`tag` 1 至 32 码点，`unit_id` 为正整数。

响应头：`Content-Type: text/event-stream; charset=utf-8`、`Cache-Control: no-cache`、`Connection: keep-alive`、`X-Accel-Buffering: no`。每个事件格式为 `event: <name>\ndata: <json>\n\n`。

| 事件 | 数据 | 说明 |
| --- | --- | --- |
| `citations` | `{citations:[...],grounded:bool,retrieval_query:string,rewrite_status:"none"|"rewritten"|"fallback"}` | 固定第一个事件；无依据时 `citations` 为空、`grounded=false` |
| `delta` | `{text:string}` | 零或多次；文本已剔除越界引用标记 |
| `done` | `{message_id:int64,grounded:bool,citation_status:"verified"|"unverified"|"none",used_citations:number[],retrieval_query:string}` | 最后事件；消息已持久化 |
| `error` | `{code:"unavailable",message:"服务暂时不可用"}` | 已发送响应头后发生模型或数据库错误；不发送 `done` |

引用形状：`{n,material_id,title,version,start,end,excerpt,page?,slide?}`。`n` 从 1 开始，与回答中的 `[n]` 对应；`start`/`end` 是当前版本原文的 Unicode 码点下标，`start` 含、`end` 不含。

错误优先级：认证、CSRF、会话归属、范围校验在发送 SSE 头之前完成，失败返回普通 JSON 4xx/5xx；模型或数据库错误若发生在发送头之后，用 `error` 事件表达，HTTP 状态已经是 200。

### 失败码

| 场景 | 状态与 code |
| --- | --- |
| 空 content、超长 content、客户端消息字段、非法标题 | 400 `invalid_request` |
| 范围字段冲突或数量越界 | 400 `invalid_scope` |
| 缺少/错误 CSRF token | 403 `csrf_invalid` |
| 他人会话、同班他人消息、跨班/删除/不存在的材料、标签、单元 | 404 `not_found`，响应体与随机不存在 id 相同 |
| 数据库不可用、模型网关失败且尚未发送 SSE 头 | 503 `unavailable` |

### 追问与范围

- 历史只取最近 20 条未被替代的消息；超过 32,000 码点的历史从最旧开始截断。
- 本轮 `content` 少于 12 个码点或含「它、这个、那个、其、该」时，检索问题为「上一条 user 问题 + 本轮 content」，用换行连接；否则检索问题等于本轮 content。
- 改写只用于检索；`messages.retrieval_query` 保存最终检索问题，`rewrite_status` 为 `none`、`rewritten` 或 `fallback`。改写失败不阻断回答。
- 有效范围 = 会话/消息范围与助手标签范围的交集（助手范围由 `class-assistant` 提供）；范围只缩小，不扩大。
- `material_ids`、`tag`、`unit_id` 必须属于会话班级；学生只能使用已发布且发布时间已到的单元，教师可使用本班任意单元；不满足返回 404。

### 引用与原文

- 服务端解析回答中的 `\[\d+\]`；`0` 和大于 `len(citations)` 的编号删除，其他保留。
- `[` 与数字可能跨 `delta`，服务端暂存未闭合片段，流结束时按普通文本输出未闭合部分。
- 一个有效标记都没有时 `citation_status=unverified`，前端在回答上方显示「请自行核对出处」。
- 引用版本低于材料当前版本时前端显示「原文已更新」，仍展示保存的 `excerpt`；`start`/`end` 超出当前正文时只展示摘录，不高亮。
- 引用不使用切片 id 作为长期标识，重建索引不会改变已保存引用。

## Data Model

### `conversations`

| 列 | 类型 | 约束/说明 |
| --- | --- | --- |
| `id` | BIGINT | PK AUTO_INCREMENT |
| `class_id` | BIGINT | NOT NULL，FK `classes(id)` |
| `user_id` | BIGINT | NOT NULL，FK `users(id)`，创建者 |
| `assistant_id` | BIGINT NULL | FK `assistants(id)`，删除助手时 `SET NULL` |
| `title` | VARCHAR(100) | NOT NULL，默认「新会话」 |
| `scope_json` | JSON NULL | `{material_ids?,tag?,unit_id?}`，会话默认范围 |
| `created_at` | DATETIME | NOT NULL |
| `updated_at` | DATETIME | NOT NULL，每次新消息更新 |

索引：`idx_conversations_user_updated(user_id,updated_at)`、`idx_conversations_class_updated(class_id,updated_at)`。

### `messages`

| 列 | 类型 | 约束/说明 |
| --- | --- | --- |
| `id` | BIGINT | PK AUTO_INCREMENT |
| `conversation_id` | BIGINT | NOT NULL，FK `conversations(id) ON DELETE CASCADE` |
| `class_id` | BIGINT | NOT NULL，FK `classes(id)` |
| `user_id` | BIGINT | NOT NULL，会话本人 |
| `role` | ENUM('user','assistant') | NOT NULL，只由服务端写入 |
| `content` | MEDIUMTEXT | NOT NULL，user 问题或 assistant 回答 |
| `citations_json` | JSON NULL | assistant 消息的依据数组 |
| `grounded` | BOOLEAN | NOT NULL DEFAULT 0 |
| `citation_status` | ENUM('verified','unverified','none') | NOT NULL DEFAULT 'none' |
| `retrieval_query` | VARCHAR(2000) NULL | 实际检索问题 |
| `rewrite_status` | ENUM('none','rewritten','fallback') | NOT NULL DEFAULT 'none' |
| `scope_json` | JSON NULL | 本条消息使用的范围 |
| `assistant_id` | BIGINT NULL | 本轮使用的助手快照 |
| `reply_to_message_id` | BIGINT NULL | assistant 消息对应的 user 消息 |
| `superseded_by` | BIGINT NULL | 被哪条新 assistant 消息替代 |
| `created_at` | DATETIME | NOT NULL |

索引：`idx_messages_conversation_id(conversation_id,id)`、`idx_messages_class_created(class_id,created_at)`、`idx_messages_reply(reply_to_message_id)`。

### 级联与反馈

- `message_feedback` 由 `qa-insights` 新增，外键 `message_id → messages(id) ON DELETE CASCADE`；删除会话时数据库自动清理。
- 本 change 不新增 `message_feedback`，但删除事务必须按 `conversation_id` 删除消息；若反馈表存在，依赖外键级联。
- 会话和消息不软删除；删除后按 id 访问返回 404，数据库不保留正文。

## Migration Plan

1. 追加编号迁移 `000N_conversational_qa.sql`，只新建 `conversations` 和 `messages`，不修改既有表；迁移由 `schema_migrations` 记录并在监听端口前执行。
2. 为 `conversations.user_id`、`class_id` 和 `messages.conversation_id`、`class_id` 建索引；外键先建父表约束，再建子表。
3. 不写种子会话；旧库升级后两张表为空，`/api/ask`、材料、检索和批改行为不变。
4. 若 `assistants` 存在 `class_id IS NULL` 的占位行，`assistant_id` 外键仍可引用；本 change 不读取助手，不清理占位行。
5. 回滚只删除 `messages`、`conversations` 两张新表；不得删除既有材料、切片、审计或批改数据。
6. 全部场景通过后才把 delta 合并到 `openspec/specs/conversational-qa/spec.md` 并归档。

## Risks / Trade-offs

- **SSE 被代理缓冲**：Nginx 默认可能缓冲上游响应；必须设置 `proxy_buffering off` 或透传 `X-Accel-Buffering: no`，并用真实 curl 断言首事件在 1 秒内到达。
- **长连接与优雅停机**：在途 SSE 连接会占用 `SHUTDOWN_TIMEOUT_SECONDS` 预算；停机时取消模型请求并结束流，不写入半条回答。
- **模型输出超限**：单条回答限制 32,000 码点；超限发送 `error` 且不落库，避免内存和数据库被超长输出拖垮。
- **引用标记跨块**：`[` 与数字可能被模型分成两个 delta；服务端缓冲最多 8 个字符，流结束仍未闭合时按普通文本输出，避免吞字。
- **重新生成并发**：两个并发重新生成可能都完成；事务中按 `superseded_by IS NULL` 条件更新，只有第一个成功，第二个返回 409 `regenerate_conflict`，不产生两条当前回答。
- **无全文搜索**：会话列表只按 `updated_at` 排序，不提供消息搜索；这是本 change 的明确边界，后续需要时另写 change。
- **单位依赖**：`unit_id` 依赖课程单元数据；单元不存在或未发布返回 404，不会退化成全班检索。
