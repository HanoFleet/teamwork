# 设计：班级成员管理

## Context

现有 `auth-upload` 已固定 bcrypt 口令、HttpOnly Cookie、CSRF/Origin 校验和班级隔离；`users` 只有 id、username、password_hash、role、class_id，`class_invites` 尚不存在。模块三需要在不改变既有登录语义的前提下增加邀请码、批量建号和口令生命周期。所有按 id 访问的成员操作都必须先取整行再核对班级与归属，跨班和不存在保持同形 404。

## Decisions

### D01：邀请码只存哈希

- 选了什么：生成 8 位 CSPRNG 随机码，数据库只保存 SHA-256 十六进制哈希，明文码只在创建响应出现一次；列表只展示状态和用量。
- 放弃了什么：明文入库、按明文码直接查询、把码放进可检索的日志或 URL。
- 代价由谁承担：教师需要在创建时保存或转交明文码；数据库备份泄露不再能直接换算出可用邀请码。

### D02：注册使用行锁与统一失败文案

- 选了什么：`POST /api/register` 在单个事务内 `SELECT ... FOR UPDATE` 锁定邀请码行，校验状态后创建用户并递增 `used_count`；四类无效原因统一返回 400 和同一文案。
- 放弃了什么：先查后写、按失败原因返回不同提示、在事务外先创建用户再补计数。
- 代价由谁承担：同一邀请码的并发注册会短暂排队；运营和测试只能从状态字段排查原因，不能从注册响应区分。

### D03：CSV 预览与确认使用同一校验器

- 选了什么：`dry_run=1` 只校验并逐行返回 new/duplicate/invalid，`dry_run=0` 重新校验后只创建 new 行；重复行和格式错误行跳过并保留逐行结果。
- 放弃了什么：全有或全无导入、预览结果直接作为写库凭据、客户端决定哪些行可创建。
- 代价由谁承担：教师需要先看预览再确认；导入批次不是原子成功，部分新用户会先落地。

### D04：明文口令只出现一次并强制首次改密

- 选了什么：初始口令和教师重置口令只出现在本次响应的一次性结果里，数据库只存 bcrypt；两类用户都置 `must_change_password` 为 1，改密前只放行 `/api/me`、`/api/me/password`、`/api/logout`。
- 放弃了什么：把初始口令写入可重复查询的导入记录、通过邮件自动发送、允许未改密用户继续使用业务接口。
- 代价由谁承担：教师必须安全转交一次性口令；学生首次登录多一步改密；服务端需要维护强制改密闸门和会话失效逻辑。

## Interfaces

| 方法与路径 | 角色 | 成功 | 主要失败 |
| --- | --- | --- | --- |
| `POST /api/class/invites` | 本班教师 | 201，返回一次性明文码、id、expires_at、max_uses | 400 非法参数；403 非教师；503 数据库不可用 |
| `GET /api/class/invites` | 本班教师 | 200，返回 id、时间、用量、状态，不含明文码与哈希 | 403 非教师；503 数据库不可用 |
| `DELETE /api/class/invites/{id}` | 本班教师 | 200，幂等写 revoked_at | 403 非教师；404 跨班/不存在；503 数据库不可用 |
| `POST /api/register` | 匿名 | 201，返回用户 id 与班级名，不含哈希 | 400 无效/过期/撤销/用尽统一；429 限速；503 数据库不可用 |
| `POST /api/class/members/import?dry_run=1` | 本班教师 | 200，逐行 new/duplicate/invalid | 400 超 200 行/缺列/非 UTF-8；403 非教师；503 数据库不可用 |
| `POST /api/class/members/import?dry_run=0` | 本班教师 | 200，创建 new 行并返回一次性结果 CSV | 400 同预览；403 非教师；503 数据库不可用 |
| `POST /api/me/password` | 已登录用户 | 200，更新哈希并清标记 | 400 当前口令错误/弱口令/新旧相同；401 未登录；503 数据库不可用 |
| `POST /api/class/members/{id}/reset-password` | 本班教师 | 200，一次性临时明文和 `must_change_password` 为 true | 403 非教师；404 跨班/不存在；503 数据库不可用 |

所有写接口沿用 `security-hardening`：Cookie 认证必须带 `X-CSRF-Token` 且 Origin 同源；Bearer 认证免 token。成员列表和重置接口只使用会话中的 `class_id`，请求体或查询参数中的 `class_id`、`role`、`user_id` 一律忽略。

## Data Model

- `class_invites`：`id BIGINT PK`、`class_id BIGINT NOT NULL`、`code_hash CHAR(64) NOT NULL UNIQUE`、`created_by BIGINT NOT NULL`、`expires_at DATETIME NOT NULL`、`max_uses INT NOT NULL`、`used_count INT NOT NULL DEFAULT 0`、`revoked_at DATETIME NULL`、`created_at DATETIME NOT NULL`；索引 `(class_id, created_at)`。
- `users` 追加：`display_name VARCHAR(120) NULL`、`must_change_password BOOLEAN NOT NULL DEFAULT 0`、`last_login_at DATETIME NULL`、`updated_at DATETIME NOT NULL`；`username` 保持全局唯一。
- 初始口令和重置口令不新增表；明文只存在于响应内存，bcrypt 哈希写入 `users.password_hash`，操作审计写入既有 `audit_logs`，不记录明文。
- CSV 导入批次不建持久业务表；逐行结果只在响应中返回，服务端审计只记录批次 id、行数、new/duplicate/invalid 计数和操作人。

## Migration Plan

1. 在版本化迁移中创建 `class_invites`，为 `code_hash` 建唯一索引，为 `class_id` 建外键与查询索引。
2. 为 `users` 追加 `display_name`、`must_change_password`、`last_login_at`、`updated_at`；已有用户回填 `must_change_password` 为 0，显示名回填为 username。
3. 迁移只做新增列和新增表，不删除、不重命名既有列；旧行保持可用，旧登录流程在迁移后继续工作。
4. 回退时先停写邀请码和导入入口，再删除 `class_invites` 与本次新增列；回退前导出邀请码哈希与成员变更审计，避免丢失追查依据。
5. 迁移与种子全部幂等：重复执行不重复建表、不覆盖已有用户口令或显示名。

## Risks / Trade-offs

- 200 行导入的 bcrypt 并发会占用 CPU；实现必须限制并发数并在超时后返回 503，不能把未完成哈希写库。
- CSV 单元格以 `=`、`+`、`-`、`@` 开头时，结果 CSV 必须加前导单引号，避免表格软件公式注入。
- 邀请码状态由 `expires_at`、`revoked_at`、`used_count`、`max_uses` 共同决定，读取时必须使用同一时钟源；时钟漂移会让边界时刻的状态不一致。
- 教师重置口令后必须作废该学生全部会话；只改哈希不作废会话会让旧 Cookie 继续可用，必须在同一事务或紧随其后完成。
- 强制改密闸门必须放在统一中间件，遗漏任一业务路由都会让未改密用户继续访问；测试需要覆盖材料、检索、提交和教师接口。
