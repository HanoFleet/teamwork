# qa-insights Specification

## Purpose

规定 CampusClaw 2.0 模块二的问答反馈与教师洞察：assistant 消息的有用/没用反馈、教师侧未命中问题聚合、无用回答聚合，以及删除级联、跨班 404、学生 403、数据库 503 和审计不含正文的边界。每条场景都能用真实 HTTP 和数据库查询单独判定。

## ADDED Requirements

### Requirement: 消息级反馈与本人校验

系统 MUST 允许会话本人在一条 assistant 消息上设置 `useful` 或 `unuseful` 反馈；`POST /api/messages/{id}/feedback` MUST 只接受 `rating` 字段，非法值 MUST 返回 400。反馈 MUST 以 `(message_id,user_id)` 唯一，重复相同评分 MUST 返回 200 且不新增行；切换评分 MUST 更新原行。他人、教师、跨班、已删除消息和不存在的 id MUST 返回同形 404，且 MUST NOT 写反馈行；缺少 CSRF token 的 Cookie 写请求 MUST 返回 403。

#### Scenario: 本人反馈幂等

- **GIVEN** A1 的 assistant 消息 id=5，A1 已登录
- **WHEN** A1 两次 `POST /api/messages/5/feedback` 提交 `rating=useful`
- **THEN** 两次都返回 200，`message_feedback` 只有 1 行且 `rating=useful`

#### Scenario: 切换评分更新原行

- **GIVEN** 同一消息已有 `useful` 行
- **WHEN** A1 改为提交 `rating=unuseful`
- **THEN** 返回 200，仍只有 1 行且 `rating=unuseful`，`updated_at` 变化

#### Scenario: 他人消息 404 与缺少 CSRF 的 403

- **GIVEN** A2 的消息 id=6，A1 已登录
- **WHEN** A1 对 id=6 提交反馈，或不带 `X-CSRF-Token` 对自己的消息提交
- **THEN** 前者返回 404 且无新行；后者返回 403 且无新行

### Requirement: 未命中问题聚合

教师 MUST 能调用 `GET /api/insights/unanswered` 查看本班最近窗口内 `grounded=false` 的 assistant 消息对应的问题；默认窗口 30 天，允许 1 至 90 天，`days` 越界 MUST 返回 400。相同问题 MUST 按规范化文本合并计数，返回 `question`、`count`、`first_seen`、`last_seen`。响应 MUST NOT 含 `user_id`、`username`、`conversation_id` 或任何提问人标识；学生调用 MUST 返回 403；数据库不可用 MUST 返回 503。

#### Scenario: 教师看到合并计数且无提问人

- **GIVEN** A 班两名学生分别问「今天天气」和「 今天天气 」，均无依据
- **WHEN** A 班教师 `GET /api/insights/unanswered`
- **THEN** 返回 200，`items` 只有 1 条且 `count=2`，条目没有 `user_id`、`username`、`conversation_id`

#### Scenario: 时间窗与非法参数 400

- **GIVEN** 一条未命中消息在 40 天前，一条在 2 天前
- **WHEN** 教师分别用默认窗口和 `days=0` 请求
- **THEN** 默认只返回近 30 天的 1 条；`days=0` 返回 400 `invalid_request` 且不返回条目

#### Scenario: 学生 403 与数据库 503

- **GIVEN** A1 是学生，MySQL 已停止
- **WHEN** A1 请求聚合，或教师请求时数据库不可用
- **THEN** 分别返回 403 `forbidden` 和 503 `unavailable`，均不返回问题列表

### Requirement: 无用回答聚合

教师 MUST 能调用 `GET /api/insights/unuseful` 查看本班被标为 `unuseful` 的 assistant 回答；参数窗口和分页限制与 `unanswered` 相同，越界 MUST 返回 400。相同问题 MUST 合并计数，返回 `question`、最新一条 `answer_excerpt`（最多 200 码点）、`count`、`first_seen`、`last_seen`。响应 MUST NOT 含提问人或会话标识；学生调用 MUST 返回 403；数据库不可用 MUST 返回 503。

#### Scenario: 相同问题合并并给出最新摘录

- **GIVEN** 两名学生把同一问题的两条回答标为 `unuseful`，后一条回答以「反例是」开头
- **WHEN** 教师 `GET /api/insights/unuseful`
- **THEN** `items` 只有 1 条且 `count=2`，`answer_excerpt` 来自后一条且不超过 200 码点，没有 `user_id` 或 `conversation_id`

#### Scenario: 其他班与已删除会话不计入

- **GIVEN** B 班有一条 `unuseful` 反馈，A 班有一条已删除会话的 `unuseful` 反馈
- **WHEN** A 班教师查询
- **THEN** 两者都不出现在 `items`，A 班未删除的反馈仍在

#### Scenario: 学生 403 与数据库 503

- **GIVEN** A1 是学生，MySQL 已停止
- **WHEN** A1 请求，或教师请求时数据库不可用
- **THEN** 分别返回 403 和 503，不返回回答摘录

### Requirement: 删除级联、跨班 404 与审计隐私

删除会话 MUST 级联删除其消息和 `message_feedback`；删除后按消息 id 提交反馈 MUST 返回 404，聚合 MUST 不再包含这些行。跨班、他人和不存在消息 MUST 返回同形 404。反馈和聚合查询 MUST 写 `audit_logs`，至少含操作人、UTC 时间、操作类型、对象 id、结果状态；审计 MUST NOT 含问题正文、回答正文、摘录或提示词。数据库不可用 MUST 返回 503。

#### Scenario: 删除会话后反馈和聚合清除

- **GIVEN** A1 的会话 1 有 2 条消息和 2 条反馈
- **WHEN** A1 删除会话 1，再对原消息 id 提交反馈并查询教师聚合
- **THEN** 删除返回 204，`message_feedback` 中相关行为 0，反馈请求返回 404，聚合不含该问题

#### Scenario: 跨班消息返回 404

- **GIVEN** B 班消息 id=9 存在，A1 已登录
- **WHEN** A1 对 id=9 提交反馈
- **THEN** 返回 404，body 与不存在 id 相同，B 班反馈行数不变

#### Scenario: 审计不含正文

- **GIVEN** 教师查询 `unanswered` 并收到一条问题「天气如何」
- **WHEN** 查询 `audit_logs`
- **THEN** 有 `insights.view` 的 success 行，`object_id` 为 `unanswered`，行内不含「天气如何」、回答正文或摘录
