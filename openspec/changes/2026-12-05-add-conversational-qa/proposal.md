# 模块二：会话式问答（conversational-qa）

## Why

现有 CampusClaw 只有单轮 `POST /api/ask`：请求带一个问题，服务端做一次本班混合检索，返回 `{answer,citations}`。这条链路满足验收脚本，但规划 2.3 要求的能力都不存在：

- 刷新页面就丢历史，换设备也看不到自己问过什么；`conversations`、`messages` 表尚未建立。
- 回答一次性返回，页面无法先显示依据、再逐字输出，也无法停止或重新生成。
- 追问「那它的反例呢？」只会拿这句话去检索，指代无法还原；实际检索用的问题没有留痕。
- 引用只有切片摘录，编号越界不会清理，模型不标出处时也没有提示。
- 学生只能对整个班级材料提问，不能限定几份材料、一个标签或一个课程单元。
- 模型服务和数据库失败时，页面无法区分「资料里没有」和「服务暂时不可用」。

本 change 只新增 `conversational-qa` 能力，用会话、消息和 SSE 补齐上述行为；`/api/ask` 的路径、JSON 形状和语义保持原样，供 curl、`scripts/verify.py` 和既有验收脚本继续使用。

## What Changes

1. **会话生命周期**：新增 `conversations` 与 `messages`；提供新建、列表、读取、重命名、删除。会话只属于创建者，教师也看不到学生会话；删除在同一事务级联消息，依赖消息的反馈随消息删除。
2. **服务端历史**：每轮历史从 `messages` 读取，按 id 升序并排除被替代回答；请求体只接受本轮问题和范围，客户端注入的 `messages`、`system`、`assistant`、`role` 一律返回 400。
3. **SSE 流式回答**：`POST /api/conversations/{id}/messages` 依次发送 `citations`、若干 `delta`、`done`；响应头带 `X-Accel-Buffering: no`；`done` 之前不持久化 assistant 消息。
4. **停止与重新生成**：断开连接时取消模型请求，不落半条回答；重新生成指定本会话的 assistant 消息，只有新回答完成才原子替换旧回答。
5. **追问改写**：短问句或指代词结合上一条 user 问题生成检索问题，只用于检索；实际检索问题写入 `retrieval_query` 并在 `citations` 事件返回。
6. **检索范围**：消息可限定 `material_ids`、`tag`、`unit_id` 之一；服务端按会话班级校验材料、标签和单元，跨班、已删除、未发布一律同形 404。
7. **引用校验**：只保留 1 至依据数量的 `[n]`，越界和 `[0]` 在流内删除；无标记时标记 `unverified` 并提示自行核对；引用保存材料、版本、原文码点和摘录，旧版本提示「原文已更新」。
8. **失败语义**：无依据返回固定文案且不调用模型；模型失败提示「服务暂时不可用」；数据库失败返回 503，不返回 401 或半条消息。
9. **兼容 `/api/ask`**：非流式接口的请求、响应、无依据文案、`citations` 顺序和客户端 `system` 丢弃行为全部保持不变。

## Out of Scope

- 不做班级助手配置、助手风格和助手技能；这些属于 `2026-12-05-add-class-assistant`。
- 不做消息反馈和教师侧的未命中/无用回答聚合；这些属于 `2026-12-05-add-qa-insights`。
- 不做课程单元、作业、练习、错题和通知业务；`unit_id` 只读取已存在的本班已发布单元，不创建单元。
- 不引入 WebSocket、Redis、外部消息队列或多实例会话共享；单实例 Compose 内用 SSE 和 MySQL 足够。
- 不接入新的付费模型或外部对话网关；本地模式必须能完整演示和验收。
- 不修改 `openspec/specs/` 长期规约，不写 MODIFIED；本 change 只新增 `conversational-qa`。

## Alternatives Considered

| 候选方案 | 放弃原因 |
| --- | --- |
| 给 `/api/ask` 增加 `stream=true` 参数 | 会让既有 curl 和验收脚本面对同一路径的两种响应类型；新接口独立，`/api/ask` 的非流式契约不动，代价是实现两套入口共享检索和模型层。 |
| 会话历史由客户端回传，服务端只处理当前轮 | 客户端可以伪造 assistant 回答、注入 system 提示或跳过历史；服务端按 `conversation_id` 读取历史，代价是每轮多一次数据库查询。 |
| 用 WebSocket 推送回答 | 需要额外的握手、心跳和代理配置；SSE 是单向文本流，浏览器 `fetch` 可直接读取，Nginx 只需关闭缓冲。代价是不能在同一连接上双向发送。 |
| 每个 delta 立即写入数据库 | 断线或停止会留下半条回答，刷新后还能看到；改为内存缓冲、`done` 时一次事务写入，代价是单条回答最多占 32,000 码点内存。 |
| 重新生成时先删除旧回答再生成 | 新回答失败会让该轮变空；改为新回答完成后原子替换，失败保留旧回答，代价是多一列 `superseded_by` 和一次事务。 |

## Capabilities

### New Capabilities

- `conversational-qa`：会话生命周期、服务端历史、SSE 流式回答、停止与重新生成、追问改写、检索范围、引用校验、失败语义和 `/api/ask` 兼容。

## Capability–Scenario Map

| Capability | 类型 | Requirement 数 | Scenario 数 | 主要失败路径 |
| --- | --- | ---: | ---: | --- |
| `conversational-qa` | 新增 | 9 | 27 | 400 注入/范围冲突、403 CSRF、404 他人/跨班、503 数据库/模型、断开取消 |

每个 Requirement 至少有一个 Scenario；场景数与 `specs/conversational-qa/spec.md` 逐条对应，表内数字由 `scripts/spec_check.py` 和独立统计脚本复核。

## Failure Path Coverage

| 类别 | 代表场景 | 期望结果 |
| --- | --- | --- |
| 输入非法 | 客户端注入 `messages`/`system`/`assistant`，同时提交 `material_ids` 与 `tag`，空问题 | 400 `invalid_request` 或 `invalid_scope`；不调用模型，不写消息 |
| 无权限 | 新建/改名/删除会话缺少 CSRF token | 403 `csrf_invalid`；会话和消息不变 |
| 资源不可见 | 他人会话、同班他人消息、跨班材料/标签/单元、不存在的 id | 同形 404；响应体不泄露标题、正文或是否存在 |
| 外部依赖不可达 | MySQL 停止、模型网关超时 | 未发 SSE 头时 503 `unavailable`；已发头时 `error` 事件且无 `done`；不写半条回答 |
| 客户端取消 | 用户点停止或关闭页面 | 2 秒内取消模型请求；不持久化 assistant 消息、引用或 `done` |
| 无依据 | 本班材料没有相关内容 | 200 SSE；`citations` 为空、固定文案、模型调用 0 |
| 并发替换 | 对同一 assistant 消息并发重新生成 | 只有一个新回答成为当前回答，另一个按 `superseded_by` 不可见 |

## Success Criteria

- `npx -y @fission-ai/openspec@1.15.0 validate 2026-12-05-add-conversational-qa --strict` 退出码为 0。
- 27 个场景逐条通过，覆盖 SSE 事件顺序、断开取消、无依据、模型失败、数据库失败和 `/api/ask` 回归。
- 会话、消息、引用三层都能用真实 HTTP 和数据库查询核对；同样请求重复执行不产生重复会话或半条回答。
- `python3 scripts/verify.py` 原有检查全部保留并通过，`/api/ask` 的响应仍为 JSON 而不是 SSE。
- 本 change 的判据都写成可执行的 HTTP、SSE 或数据库断言，实现阶段不需要再补业务选择。

## Dependencies

- 本 change 依赖 `2026-10-14-upgrade-material-library` 提供的当前版本、原文码点、页码和检索范围字段；实现时不得回退这些语义。
- `2026-12-05-add-class-assistant` 依赖本 change 的 `conversations.assistant_id` 与 `messages`；`2026-12-05-add-qa-insights` 依赖本 change 的 `messages.grounded`、`citations` 和删除级联。
