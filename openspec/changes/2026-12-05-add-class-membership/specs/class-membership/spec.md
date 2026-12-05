# class-membership Specification

## Purpose

规定班级邀请码、凭码注册、CSV 批量导入、口令修改与教师重置等成员管理行为，并固定角色、班级、失败语义和一次性明文口令的边界。

## ADDED Requirements

### Requirement: 邀请码生命周期

教师 SHALL 能为本班生成 8 位 CSPRNG 邀请码，数据库只存 SHA-256 十六进制哈希；生成时记录 class_id、expires_at、max_uses，明文码只在创建响应出现一次。列表 SHALL 返回 id、创建时间、有效期、已用/上限和 active/expired/revoked/exhausted 状态，MUST NOT 返回明文码或哈希。撤销 SHALL 幂等写入 revoked_at；学生调用任一邀请码接口 MUST 返回 403；max_uses 非正整数或 expires_at 不是未来时间 MUST 返回 400。

#### Scenario: 生成邀请码并查看列表

- **GIVEN** `teacher_a` 已登录且属于 A 班
- **WHEN** 调用 `POST /api/class/invites`，body 为 `{"expires_at":"2026-12-12T00:00:00Z","max_uses":10}`，随后调用 `GET /api/class/invites`
- **THEN** 创建返回 201，`code` 为 8 位随机字符串
- **AND** 数据库对应行 `code_hash` 为 64 位十六进制且不等于明文码，`class_id` 为 A 班，`used_count` 为 0
- **AND** 列表包含 id、expires_at、used_count、max_uses、status=active，不包含明文码或 code_hash

#### Scenario: 撤销后邀请码不可用

- **GIVEN** `teacher_a` 持有一个 active 邀请码 C，`used_count` 为 2
- **WHEN** 调用 `DELETE /api/class/invites/{id}`，随后学生用 C 调用 `POST /api/register`
- **THEN** 撤销返回 200，该行 `revoked_at` 非空，`used_count` 仍为 2
- **AND** 注册返回 400，响应体与使用不存在邀请码时相同，`users` 不新增

#### Scenario: 学生管理邀请码被拒

- **GIVEN** `student_a1` 已登录
- **WHEN** 分别调用 `POST /api/class/invites`、`GET /api/class/invites` 和 `DELETE /api/class/invites/{id}`
- **THEN** 每个响应都是 403 `forbidden`
- **AND** `class_invites` 的行数和字段都不变化

#### Scenario: 非法邀请码参数

- **GIVEN** `teacher_a` 已登录
- **WHEN** 提交 `max_uses` 为 0，或 `expires_at` 早于当前时间
- **THEN** 响应为 400 `invalid_request`
- **AND** 不新增 `class_invites` 行，也不返回明文码

### Requirement: 邀请码注册与可信 IP 限速

`POST /api/register` SHALL 在一个事务内校验邀请码、创建 student 用户并把 used_count 加一；新用户 class_id MUST 只来自邀请码，MUST 忽略请求中的 role 与 class_id。无效、过期、撤销、用尽 MUST 返回同一 400 响应体和同一文案；用户名已存在 MUST 返回 400 `invalid_request` 且不递增 used_count。口令 SHALL 为 8 至 72 字符并以 bcrypt 存储。限速 MUST 只信任来自 web 容器的 X-Real-IP，其他来源使用连接地址，超限返回 429；数据库不可用 MUST 返回 503 且不创建用户。

#### Scenario: 注册成功并进入邀请码班级

- **GIVEN** `teacher_a` 生成了 A 班邀请码 C，`max_uses` 为 1，`used_count` 为 0
- **WHEN** 匿名调用 `POST /api/register`，body 含 C、`username=student_a9`、合法口令，并额外附带 `class_id` 为 B 班、`role=teacher`
- **THEN** 响应为 201，响应体含新用户 id 和 `class_name=A班`，不含口令哈希
- **AND** `users` 新行的 `role` 为 student、`class_id` 为 A 班、`password_hash` 为 bcrypt
- **AND** `class_invites.used_count` 变为 1，请求附带的 class_id 与 role 不生效

#### Scenario: 四类无效邀请码同形

- **GIVEN** 存在不存在的码、已过期的码、已撤销的码和已用尽的码各一个
- **WHEN** 分别用这四个码调用 `POST /api/register`
- **THEN** 四个响应都是 400，状态码、响应体和 `Content-Type` 相同
- **AND** 文案不区分无效、过期、撤销或用尽的原因，`users` 不新增

#### Scenario: 用户名冲突不递增计数

- **GIVEN** A 班已有用户名 `student_a1`，邀请码 C 仍然有效且 `used_count` 为 3
- **WHEN** 用 `student_a1` 和 C 调用 `POST /api/register`
- **THEN** 响应为 400 `invalid_request`
- **AND** `users` 不新增，`class_invites.used_count` 仍为 3

#### Scenario: 最后一个名额并发注册

- **GIVEN** 邀请码 C 的 `max_uses` 为 1、`used_count` 为 0
- **WHEN** 两个不同用户名的请求并发调用 `POST /api/register`，都使用 C
- **THEN** 恰好一个响应为 201，另一个为 400
- **AND** `class_invites.used_count` 为 1，`users` 只新增一行

#### Scenario: 可信 IP 限速不可绕过

- **GIVEN** 同一连接来源的注册失败次数已达到限速阈值
- **WHEN** 再次提交注册，并伪造 `X-Forwarded-For` 与 `X-Real-IP` 为不同地址
- **THEN** 响应为 429 `too_many_requests`
- **AND** 限速键仍来自可信连接地址，`users` 不新增

#### Scenario: 数据库不可用时注册失败

- **GIVEN** MySQL 已停止，邀请码 C 仍然有效
- **WHEN** 提交合法注册请求
- **THEN** 响应为 503 `unavailable`
- **AND** `users` 与 `class_invites` 都没有部分写入，`used_count` 不变

### Requirement: CSV 预览与确认导入

教师 SHALL 通过 `POST /api/class/members/import?dry_run=1` 预览 UTF-8 CSV，数据行 MUST 为 1 至 200；响应 SHALL 逐行返回 line、username、new/duplicate/invalid 与原因，预览 MUST NOT 写库。确认导入 SHALL 重新校验并在一个事务内只创建 new 行，duplicate 与 invalid 跳过并逐行返回。超过 200 行、缺少 username 列或非 UTF-8 MUST 返回 400；学生 MUST 返回 403。

#### Scenario: 预览逐行标记且不写库

- **GIVEN** `teacher_a` 已登录，CSV 含三行：新用户名 `student_a9`、已存在用户名 `student_a1`、非法用户名 `bad name`
- **WHEN** 调用 `POST /api/class/members/import?dry_run=1` 上传该 CSV
- **THEN** 响应为 200，三行分别标记 new、duplicate、invalid，并给出 line 与原因
- **AND** `users` 行数不变，响应不含任何初始口令

#### Scenario: 确认导入只创建新行

- **GIVEN** 同一 CSV 已通过预览，A 班当前有 `student_a1`
- **WHEN** 调用 `POST /api/class/members/import?dry_run=0` 上传该 CSV
- **THEN** 响应为 200，`student_a9` 被创建，重复行和非法行被跳过并逐行返回
- **AND** `users` 新增数等于 new 行数，所有新行属于 A 班

#### Scenario: 超过 200 行被拒绝

- **GIVEN** `teacher_a` 已登录，CSV 含 201 个数据行
- **WHEN** 分别以 dry_run=1 和 dry_run=0 上传
- **THEN** 两个响应都是 400 `invalid_request`
- **AND** `users` 不新增，不返回任何初始口令

#### Scenario: 学生导入被拒

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `POST /api/class/members/import?dry_run=1` 或 dry_run=0
- **THEN** 响应为 403 `forbidden`
- **AND** `users` 行数与内容不变

### Requirement: 初始口令与强制改密

CSV 确认导入 SHALL 为每个新用户生成 12 位随机初始口令并只存 bcrypt，明文 MUST 只出现在本次一次性结果 CSV，MUST NOT 入库、写日志或被后续查询返回。新用户 MUST 置 `must_change_password` 为 1；登录后除 `GET /api/me`、`POST /api/me/password`、`POST /api/logout` 外的业务接口 MUST 返回 403 `password_change_required`，改密成功后清除标记。

#### Scenario: 初始口令只出现一次

- **GIVEN** 确认导入创建了 `student_a9`
- **WHEN** 读取本次导入响应，随后查询 `users`、检查服务日志，并再次请求成员列表
- **THEN** 本次结果 CSV 每个新用户一行，各含 12 位明文初始口令且每个明文只出现一次
- **AND** `users.password_hash` 为 bcrypt 且不等于该明文，日志、成员列表和后续查询都不含该明文
- **AND** 再次导入同名用户时结果为 duplicate，不再生成初始口令

#### Scenario: 首次登录被强制改密

- **GIVEN** `student_a9` 使用初始口令登录，`must_change_password` 为 1
- **WHEN** 登录后请求 `GET /api/materials`，再调用 `POST /api/me/password` 修改口令，然后再次请求 `GET /api/materials`
- **THEN** 登录返回 200，响应含 ``must_change_password` 为 true`
- **AND** 第一次材料请求返回 403 `password_change_required`
- **AND** 改密返回 200，第二次材料请求返回 200

### Requirement: 自助修改口令

已登录用户 SHALL 通过 `POST /api/me/password` 提交 current_password 与 new_password；服务端 MUST 校验当前口令、新口令 8 至 72 字符且不同于当前口令，成功 SHALL 更新 bcrypt 哈希、清除 must_change_password 并作废该用户其他会话。当前口令错误、弱口令或新旧相同 MUST 返回 400 `invalid_request`，且 MUST NOT 修改哈希或会话。

#### Scenario: 修改口令成功

- **GIVEN** `student_a1` 已登录，并在另一个浏览器持有第二个会话
- **WHEN** 调用 `POST /api/me/password`，提交正确 current_password 和新的合法口令
- **THEN** 响应为 200，`password_hash` 已更新，`must_change_password` 为 0
- **AND** 第二个会话失效，旧口令登录返回 401，新口令登录返回 200

#### Scenario: 当前口令错误

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `POST /api/me/password` 并提交错误的 current_password
- **THEN** 响应为 400 `invalid_request`
- **AND** `password_hash` 和现有会话都不变化

#### Scenario: 新旧口令相同

- **GIVEN** `student_a1` 已登录
- **WHEN** 提交的 new_password 与 current_password 相同
- **THEN** 响应为 400 `invalid_request`
- **AND** `password_hash` 和现有会话都不变化

### Requirement: 教师重置口令与成员边界

教师 SHALL 通过 `POST /api/class/members/{id}/reset-password` 为本班学生生成一次性临时口令；响应 SHALL 只返回一次明文、用户 id 与 `must_change_password` 为 true，服务端 MUST 只存 bcrypt 并作废该学生全部会话。跨班或不存在 id MUST 返回同形 404；非教师 MUST 返回 403；数据库不可用 MUST 返回 503 且不改哈希。

#### Scenario: 教师重置本班学生口令

- **GIVEN** `teacher_a` 与 `student_a1` 同属 A 班，`student_a1` 有一个活跃会话
- **WHEN** 调用 `POST /api/class/members/{student_a1}/reset-password`
- **THEN** 响应为 200，含一次性临时明文、用户 id 和 ``must_change_password` 为 true`
- **AND** `users` 只存新的 bcrypt 哈希，旧会话失效，旧口令登录返回 401
- **AND** 临时口令登录返回 200，并因 `must_change_password` 为 1 被要求先改密

#### Scenario: 跨班与不存在成员同形 404

- **GIVEN** `teacher_a` 属于 A 班，`student_b1` 属于 B 班
- **WHEN** `teacher_a` 分别重置 `student_b1` 和 id 为 999999 的成员
- **THEN** 两个响应都是 404，响应体和 `Content-Type` 相同
- **AND** `student_b1` 的哈希与会话不变，响应不含其用户名或班级

#### Scenario: 学生重置口令被拒

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `POST /api/class/members/{id}/reset-password` 指向自己或同班同学
- **THEN** 响应为 403 `forbidden`
- **AND** 目标用户的哈希与会话都不变化

#### Scenario: 数据库不可用时重置失败

- **GIVEN** MySQL 已停止
- **WHEN** `teacher_a` 重置本班学生口令
- **THEN** 响应为 503 `unavailable`
- **AND** 目标用户的哈希与会话没有部分修改
