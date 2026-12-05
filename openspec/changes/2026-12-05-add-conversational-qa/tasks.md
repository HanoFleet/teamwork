# 模块二会话式问答 — 任务清单

> **执行顺序**：按编号。第 0 组是基线和规约登记，必须先完成；没有可启动基线和通过的既有验收，不写业务代码。
> **勾选规则**：只有实现完成、对应 `verify` 在干净环境复现通过后才勾选；规约任务保持未勾选直到验收。
> **分支与提交**：分支 `change/2026-12-05-add-conversational-qa`；提交信息格式 `<type>(conversational-qa): <task-id> <一句话>`。
> **实现约束**：没有写进本 change delta 的行为不实现；规约含糊时先改 delta，再改代码。

## 0. 基线与规约登记

- [ ] 0.1 确认基线可启动：复制 `.env`，执行 `docker compose up --build -d --wait`，记录 commit、`/live`、`/health` 和 `python3 scripts/verify.py` 结果。verify: `curl -fsS http://localhost:8080/live` 返回 200；`curl -fsS http://localhost:8080/health` 返回 200 `ready`；`python3 scripts/verify.py` 退出 0。
- [ ] 0.2 通过 OpenSpec strict：在仓库根执行 `npx -y @fission-ai/openspec@1.15.0 validate 2026-12-05-add-conversational-qa --strict`。verify: 退出码 0，输出 `Change '2026-12-05-add-conversational-qa' is valid`。
- [ ] 0.3 由主线程在 `scripts/spec_check.py` 的 `CHANGE_RULES` 登记本 change、能力 `conversational-qa` 和锚点 `400/403/404/503`，不改旧检查。verify: `python3 scripts/spec_check.py` 输出本 change 的需求/场景数与 proposal 表一致，退出 0。

## 1. 数据模型与迁移

- [ ] 1.1 新增 `000N_conversational_qa.sql`：创建 `conversations`、`messages` 及索引/外键，字段与 `design.md` 的 Data Model 一致；不修改既有表。verify: 空库启动后 `SHOW CREATE TABLE conversations,messages` 含全部列和索引；重复启动不重复执行；`schema_migrations` 有该版本。
- [ ] 1.2 实现级联删除：删除 `conversations` 行时在同一事务删除其 `messages`；外键 `ON DELETE CASCADE` 与显式事务二选一，以真实删除断言为准。verify: 插入 1 会话 3 消息后 `DELETE /api/conversations/{id}`，`messages` 中该会话行数为 0；`message_feedback` 存在时对应行也为 0。

## 2. 会话生命周期与隔离

- [ ] 2.1 实现 `GET/POST/PATCH/DELETE /api/conversations`；列表只查 `user_id=会话用户`，按 `updated_at DESC,id DESC`；标题 1 至 100 码点，默认「新会话」。verify: `go test ./internal/httpapi/...`；`verify.py` 新建、改名、列表、删除场景通过；两个学生会话互不出现。
- [ ] 2.2 实现同形 404：按 id 先读整行，再核对 `user_id`；他人、同班他人、跨班、已删除和不存在 id 返回相同状态码、Content-Type 和 body（忽略 `X-Request-ID`/`Date`）。verify: `verify.py` 对 GET/PATCH/DELETE 三种方法逐字节比较两次响应；数据库行数不变。
- [ ] 2.3 接入 CSRF：Cookie 写请求缺少或错误 `X-CSRF-Token` 返回 403 `csrf_invalid`，会话和消息不变。verify: 不带 token 的 POST/DELETE 均 403；带 token 后成功；`audit_logs` 有 denied 行。

## 3. 服务端历史与角色约束

- [ ] 3.1 实现消息读取：按 `conversation_id` 和 `id ASC` 读取未被替代消息，只把 `user`/`assistant` 交给模型；历史最多 20 条、32,000 码点。verify: 模型替身记录的 messages 顺序与数据库一致；超过 20 条时只收到最近 20 条；`superseded_by` 非空行不出现。
- [ ] 3.2 实现请求体白名单：只解码 `content`、`scope`、`regenerate_message_id`；出现 `messages`、`system`、`assistant`、`role`、`user_id`、`class_id` 返回 400 `invalid_request`。verify: 表驱动测试覆盖每个禁用字段；模型调用数 0；`messages` 行数不变。

## 4. SSE 流式回答

- [ ] 4.1 实现 SSE 写出器：`Content-Type: text/event-stream`、`Cache-Control: no-cache`、`X-Accel-Buffering: no`；事件顺序 `citations` → `delta`* → `done`，`done` 后不再写事件。verify: `curl -N` 保存原始流，按行解析事件顺序；首事件在 1 秒内到达；`done.message_id` 可在 `GET /api/conversations/{id}` 查到。
- [ ] 4.2 实现无依据短路：检索为空时 `citations.citations=[]`、`grounded=false`，只发固定文案 delta 和 done，不调用模型。verify: 问「今日天气」时模型调用计数 0；SSE 文本为「资料中未找到相关内容」；数据库新增 user+assistant 两条消息且 `grounded=0`。
- [ ] 4.3 实现引用编号过滤和跨块缓冲：`[0]` 与大于依据数量的编号删除；`[` 与数字跨 delta 时暂存，最多 8 字符；流结束输出未闭合文本。verify: 单测覆盖 `[1][99][0]`、跨两个 delta 的 `[12]`、未闭合 `[`；客户端收到的正文不含越界编号。

## 5. 停止、重新生成与取消

- [ ] 5.1 实现断开取消：`r.Context().Done()` 触发模型请求取消，2 秒内返回；不写 assistant 消息、引用或 done。verify: 客户端在第 2 个 delta 后断开，2 秒内数据库无新增 assistant 行；模型替身记录到 context canceled；再次 GET 会话只有旧消息。
- [ ] 5.2 实现重新生成：`regenerate_message_id` 必须属于本会话且未被替代；只有新回答完成才在事务中写新行并把旧行 `superseded_by` 指向新行；中止或失败保留旧行。verify: 成功后 GET 会话只返回新回答；中途断开时旧回答仍为当前；并发两个请求只有一个成功，另一个 409 `regenerate_conflict`。
- [ ] 5.3 实现他人消息 404：用同班他人/跨班/不存在的 `regenerate_message_id` 请求返回同形 404，不新增消息。verify: `verify.py` 比较状态码与 body；目标会话消息数不变。

## 6. 追问改写与检索范围

- [ ] 6.1 实现追问改写：少于 12 码点或含指代词时拼接上一条 user 问题；只用于检索；`retrieval_query` 和 `rewrite_status` 落库并在 citations 事件返回；改写失败回退原文。verify: 单测覆盖拼接、独立问题、改写失败三条；数据库 `retrieval_query` 与事件一致。
- [ ] 6.2 实现范围校验：`material_ids`、`tag`、`unit_id` 互斥；材料/标签/单元必须属于会话班级；学生单元必须已发布且到时；跨班/删除/未发布返回同形 404。verify: `verify.py` 覆盖三种范围的成功和跨班 404；同时提交两个范围返回 400 `invalid_scope`；模型调用 0。
- [ ] 6.3 实现范围沿用与交集：会话默认范围写入 `conversations.scope_json`，消息覆盖写入 `messages.scope_json`；与助手标签范围取交集，只缩小不扩大。verify: 无消息范围时沿用会话范围；助手范围与用户范围冲突时 `citations` 为空；数据库 scope_json 与请求一致。

## 7. 引用、失败与兼容

- [ ] 7.1 实现引用持久化与展示数据：每条引用含 `n`、材料 id、标题、版本、`start`、`end`、`excerpt`、`page/slide`；版本低于当前版本或区间越界时前端显示「原文已更新」/只显示摘录。verify: 编辑材料后旧引用仍返回旧 excerpt 和 version；emoji 前后高亮不偏移；越界不 500。
- [ ] 7.2 实现失败语义：数据库不可用返回 503 而不是 401；模型失败未发头返回 503，已发头发 `error` 且无 `done`；不写 assistant 行；文案不是无依据文案。verify: 停 MySQL、模型超时两个场景各断言一次；`/live` 仍 200；`messages` 无新增。
- [ ] 7.3 回归 `/api/ask`：保持 JSON `{answer,citations}`、无依据固定文案、citations 顺序、丢弃客户端 system、忽略 `class_id`；不改成 SSE。verify: `python3 scripts/verify.py` 原有 `/api/ask` 检查全绿；`curl -i /api/ask` 的 Content-Type 为 `application/json`。

## 8. 前端与验收

- [ ] 8.1 实现问答页：会话列表、新建/改名/删除、消息历史、`AbortController` 停止、重新生成、引用角标与原文高亮、`retrieval_query` 展开、范围选择。verify: Playwright 在 1440×900 和 390×844 各跑一次提问→引用高亮→停止→重新生成；刷新后历史仍在。
- [ ] 8.2 扩展 `scripts/verify.py` 并归档证据：覆盖 27 个场景的 HTTP/数据库断言，保存命令、SHA、exit 和原始 SSE。verify: 干净 Compose 下 `python3 scripts/verify.py` 退出 0；`docs/verification.md` 有逐场景记录。
- [ ] 8.3 合并 delta 并归档：全部任务和门禁通过后才把 `specs/conversational-qa/spec.md` 合并到长期 specs，并按日期归档。verify: `openspec validate --all --strict` 通过；归档目录含四份文件和验收记录。

## 完成定义

九个 Requirement 的 27 个 Scenario 全部有真实 HTTP/数据库断言并通过；SSE 事件顺序、断开取消、无依据、模型失败、数据库失败和 `/api/ask` 回归均有原始证据；`make check`、`make check-security`、`python3 scripts/verify.py` 和 OpenSpec strict 退出 0；文档同步，任务仅在验收复现后勾选。
