# 数据字典

本文件是字段含义、约束、敏感级别和删除规则的唯一来源。结构变更必须同一提交更新本文件；`docs/standards/07-data.md` 只写规则，不重复字段定义。

## Phase2.3追加：`csrf_nonces`

来源：2026-11-23-remediate-security/配置写入的单次CSRF凭证；迁移仅追加db/csrf_migration.go，沿用已记录bootstrap例外。

| 字段 | 类型/约束 | 含义与级别 |
|---|---|---|
| id | BIGINT AUTO_INCREMENT PRIMARY KEY | 内部标识 |
| nonce_hash | CHAR(64) UNIQUE NOT NULL | 敏感；随机nonce的SHA256，仅服务端使用，原值从不落库 |
| session_id | CHAR(64) FK sessions(id), ON DELETE CASCADE | 敏感；绑定现有会话，不能由请求身份字段代替 |
| method | VARCHAR(8) | 当前仅PATCH |
| resource_path | VARCHAR(255) | 规范化的skills/assistants配置路径 |
| expires_at | DATETIME(6) | UTC，签发后60秒有效 |
| consumed_at | DATETIME(6) NULL | 与业务写/成功审计同事务消费 |
| created_at / updated_at | DATETIME(6) NOT NULL | UTC创建与消费时间 |

索引(session_id,expires_at)，每会话最多20个有效未消费值。过期值在下次签发时清理；会话删除级联删除，失效判定不依赖是否物理清除。原值不进URL/日志/浏览器持久化。该表不是模型或第三方密钥库。

## 约定

- 表名小写复数，字段 snake_case，时间统一 UTC `DATETIME`。
- 主键统一 `BIGINT AUTO_INCREMENT`；外键列加索引。
- 敏感级别：公开 / 内部 / 敏感 / 个人信息。
- 删除规则：软删除只改标记；彻底删除按 `07-data.md` 的副本清单执行。

## 当前 change 的数据影响

`2026-10-28-establish-platform-foundation` 不改数据库结构，只增加 `APP_VERSION`、`SHUTDOWN_TIMEOUT_SECONDS` 等运行配置。材料库的表结构变更（`material_versions`、`tags`、`material_reads` 等）属于 `2026-10-14-upgrade-material-library`，实现时按本字典一起更新。第 8 课 `2026-11-05-add-async-grading` 新增 `submissions`、`grade_tasks`、`outbox_messages`、`grade_results`，并扩展 `assignments`；由 `db.Migrate` 用 `CREATE TABLE IF NOT EXISTS` 与 `ensureColumn` 幂等执行，不改已有建表语句的语义。

## 迁移与认证

### `schema_migrations`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `version` | BIGINT | PK | 迁移版本号，从 1 递增 | 公开 |
| `name` | VARCHAR(128) | NOT NULL | 迁移文件名 | 公开 |
| `checksum` | CHAR(64) | NOT NULL | 文件 SHA-256，防止已执行脚本被改 | 公开 |
| `applied_at` | DATETIME | NOT NULL | 执行时间 | 内部 |

删除规则：不删除；只在重置数据库时随库清空。

### `classes`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 班级 id | 内部 |
| `name` | VARCHAR(64) | NOT NULL, UNIQUE | 班级名（A/B） | 内部 |

删除规则：有用户或材料时禁止删除。

### `users`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 用户 id | 内部 |
| `username` | VARCHAR(64) | NOT NULL, UNIQUE | 登录名 | 个人信息 |
| `password_hash` | VARCHAR(255) | NOT NULL | bcrypt 哈希 | 敏感 |
| `role` | ENUM('teacher','student') | NOT NULL | 角色 | 内部 |
| `class_id` | BIGINT | NOT NULL, FK classes | 归属班级 | 内部 |
| `display_name` | VARCHAR(64) | NULL | 显示名（本 change 可空） | 个人信息 |
| `must_change_password` | BOOLEAN | NOT NULL DEFAULT 0 | 首次登录强制改口令（后续模块） | 内部 |
| `last_login_at` | DATETIME | NULL | 最近登录时间（后续模块） | 个人信息 |

删除规则：不物理删除；停用后续模块实现。

### `sessions`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | CHAR(64) | PK | 会话 id | 敏感 |
| `user_id` | BIGINT | NOT NULL, FK users | 用户 | 内部 |
| `csrf_token` | CHAR(64) | NULL | 会话级一次性 CSRF token；旧 session 为空 | 敏感 |
| `expires_at` | DATETIME | NOT NULL | 过期时间 | 内部 |
| `created_at` | DATETIME | NOT NULL | 创建时间 | 内部 |

删除规则：登出、过期、改口令时删除。

### `login_failures`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `username` | VARCHAR(64) | PK 组成 | 尝试登录的用户名 | 个人信息 |
| `ip` | VARCHAR(45) | PK 组成 | 可信客户端 IP（IPv4/IPv6） | 个人信息 |
| `fail_count` | INT | NOT NULL DEFAULT 0 | 连续失败次数 | 内部 |
| `locked_until` | DATETIME | NULL | 锁定截止时间 | 内部 |
| `updated_at` | DATETIME | NOT NULL | 更新时间 | 内部 |

删除规则：成功登录清除；锁定到期后可重置；超过 24 小时的行由清理任务删除。

## 材料与版本

### `materials`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 材料 id | 内部 |
| `class_id` | BIGINT | NOT NULL, FK classes, INDEX | 归属班级 | 内部 |
| `uploader_id` | BIGINT | NOT NULL, FK users | 上传者 | 内部 |
| `title` | VARCHAR(255) | NOT NULL | 显示标题 | 公开（本班） |
| `storage_name` | VARCHAR(80) | NOT NULL | 服务端生成的文件名 | 敏感 |
| `original_ext` | VARCHAR(8) | NOT NULL | 原扩展名 | 内部 |
| `file_type` | ENUM('txt','md','pdf','docx','pptx') | NOT NULL | 文件类型 | 内部 |
| `byte_size` | BIGINT | NOT NULL | 文件大小 | 内部 |
| `page_count` | INT | NOT NULL DEFAULT 0 | PDF 页数/PPT 幻灯片数 | 内部 |
| `current_version` | INT | NOT NULL DEFAULT 1 | 当前版本号 | 内部 |
| `index_status` | ENUM('pending','indexing','ready','failed') | NOT NULL DEFAULT 'pending' | 索引状态 | 内部 |
| `index_error` | VARCHAR(512) | NULL | 失败原因（脱敏） | 内部 |
| `current_generation` | INT | NOT NULL DEFAULT 0 | 当前检索 generation | 内部 |
| `index_strategy` | VARCHAR(32) | NOT NULL DEFAULT 'auto' | 当前切分策略 | 内部 |
| `index_max_len` | INT | NOT NULL DEFAULT 800 | 当前切分最大长度 | 内部 |
| `index_overlap_ratio` | DECIMAL(4,3) | NOT NULL DEFAULT 0.000 | 当前切分重叠比例 | 内部 |
| `updated_at` | DATETIME | NOT NULL | 最近一次元数据/状态变更时间 | 内部 |
| `deleted_at` | DATETIME | NULL | 软删除时间 | 内部 |
| `created_at` | DATETIME | NOT NULL | 创建时间 | 内部 |
| `seed_key` | VARCHAR(64) | NULL, UNIQUE | 预置材料幂等键 | 内部 |

删除规则：软删除设置 `deleted_at`；彻底删除按副本清单清理。

### `material_versions`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 版本行 id | 内部 |
| `material_id` | BIGINT | NOT NULL, FK materials | 材料 | 内部 |
| `version` | INT | NOT NULL | 版本号，从 1 递增 | 内部 |
| `kind` | ENUM('upload','edit','replace','restore','seed') | NOT NULL | 版本来源 | 内部 |
| `body` | MEDIUMTEXT | NULL | txt/md 正文 | 敏感 |
| `storage_name` | VARCHAR(80) | NULL | 二进制文件存储名 | 敏感 |
| `original_filename` | VARCHAR(255) | NULL | 原文件名 | 个人信息（可能含姓名） |
| `byte_size` | BIGINT | NOT NULL | 版本大小 | 内部 |
| `editor_id` | BIGINT | NOT NULL, FK users | 编辑人 | 内部 |
| `change_note` | VARCHAR(200) | NULL | 修改说明 | 内部 |
| `created_at` | DATETIME | NOT NULL | 创建时间 | 内部 |

约束：`UNIQUE(material_id, version)`；只增不改。删除规则：随材料彻底删除。

### `knowledge_entries`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 知识条目 id | 内部 |
| `material_id` | BIGINT | NOT NULL, UNIQUE, FK materials | 材料 | 内部 |
| `class_id` | BIGINT | NOT NULL, FK classes | 班级 | 内部 |
| `body` | MEDIUMTEXT | NOT NULL | 当前版本原文或抽取文本 | 敏感 |
| `version` | INT | NOT NULL DEFAULT 1 | 对应材料版本 | 内部 |
| `page_table` | JSON | NULL | 页/幻灯片起止码点表 | 内部 |
| `created_at` | DATETIME | NOT NULL | 创建时间 | 内部 |

删除规则：随材料彻底删除。

### `knowledge_chunks`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 切片 id，同时是 Qdrant 点 id | 内部 |
| `class_id` | BIGINT | NOT NULL, FK classes, INDEX | 班级 | 内部 |
| `material_id` | BIGINT | NOT NULL, FK materials, INDEX | 材料 | 内部 |
| `knowledge_entry_id` | BIGINT | NOT NULL, FK knowledge_entries | 知识条目 | 内部 |
| `chunk_index` | INT | NOT NULL | 切片序号 | 内部 |
| `chunk_text` | MEDIUMTEXT | NOT NULL | 切片正文 | 敏感 |
| `start_offset` | INT | NOT NULL | 原文码点起点（含） | 内部 |
| `end_offset` | INT | NOT NULL | 原文码点终点（不含） | 内部 |
| `start_page` | INT | NULL | 起始页（PDF） | 内部 |
| `end_page` | INT | NULL | 结束页（PDF） | 内部 |
| `start_slide` | INT | NULL | 起始幻灯片（PPT） | 内部 |
| `end_slide` | INT | NULL | 结束幻灯片（PPT） | 内部 |
| `version` | INT | NOT NULL DEFAULT 1 | 对应材料版本 | 内部 |
| `generation` | INT | NOT NULL DEFAULT 0 | 索引 generation | 内部 |
| `index_status` | ENUM('pending','ready','failed') | NOT NULL | 切片状态 | 内部 |
| `strategy` | VARCHAR(32) | NOT NULL | 切分策略 | 内部 |
| `created_at` | DATETIME | NOT NULL | 创建时间 | 内部 |

约束：全文索引 `FULLTEXT(chunk_text) WITH PARSER ngram`；索引 `(material_id, generation, index_status)`。删除规则：重建时删旧 generation；彻底删除随材料清理。

## 标签、阅读与收藏

### `tags`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 标签 id | 内部 |
| `class_id` | BIGINT | NOT NULL, FK classes | 班级 | 内部 |
| `name` | VARCHAR(32) | NOT NULL | 标签名 | 公开（本班） |

约束：`UNIQUE(class_id, name)`。删除规则：材料彻底删除后，无关联的标签可保留。

### `material_tags`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `material_id` | BIGINT | PK 组成, FK materials | 材料 | 内部 |
| `tag_id` | BIGINT | PK 组成, FK tags | 标签 | 内部 |

删除规则：随材料彻底删除。

### `material_reads`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `user_id` | BIGINT | PK 组成, FK users | 用户 | 个人信息 |
| `material_id` | BIGINT | PK 组成, FK materials | 材料 | 内部 |
| `version` | INT | NOT NULL | 阅读时版本 | 内部 |
| `position` | INT | NOT NULL | 原文码点位置 | 个人信息 |
| `completed` | BOOLEAN | NOT NULL | 是否读完 | 个人信息 |
| `updated_at` | DATETIME | NOT NULL | 更新时间 | 个人信息 |

约束：`PRIMARY KEY(user_id, material_id)`。删除规则：随材料彻底删除；用户停用后续模块处理。

### `favorites`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `user_id` | BIGINT | PK 组成, FK users | 用户 | 个人信息 |
| `material_id` | BIGINT | PK 组成, FK materials | 材料 | 内部 |
| `created_at` | DATETIME | NOT NULL | 收藏时间 | 个人信息 |

约束：`PRIMARY KEY(user_id, material_id)`。删除规则：随材料彻底删除。

## 异步批改（第 8 课）

### `assignments`（扩展）

复用现有占位表，第 8 课补充以下列；本 change 只要求能创建一份已发布作业，不做编辑和截止。

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `published` | BOOLEAN | NOT NULL DEFAULT 0 | 是否已发布，只有已发布作业可提交 | 内部 |
| `created_by` | BIGINT | NULL, FK users | 创建教师 | 内部 |
| `created_at` | DATETIME | NULL | 创建时间 | 内部 |

迁移：已有数据库通过 `information_schema.COLUMNS` 检查后幂等 `ALTER TABLE` 补列，不能只改 `CREATE TABLE IF NOT EXISTS`；种子按 `class_id` 给 A/B 各一份 `published=1` 的作业。

删除规则：本 change 不提供删除接口；已有提交时不得物理删除。

### `submissions`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 提交 id | 内部 |
| `assignment_id` | BIGINT | NOT NULL, FK assignments, INDEX | 作业 | 内部 |
| `student_id` | BIGINT | NOT NULL, FK users | 提交学生 | 个人信息 |
| `class_id` | BIGINT | NOT NULL, FK classes | 会话班级 | 内部 |
| `body` | MEDIUMTEXT | NOT NULL | 提交正文 | 敏感 |
| `version` | INT | NOT NULL DEFAULT 1 | 内容版本，从 1 递增 | 内部 |
| `status` | ENUM('submitted','grading','graded') | NOT NULL DEFAULT 'submitted' | 提交状态 | 内部 |
| `created_at` | DATETIME | NOT NULL | 创建时间 | 内部 |
| `updated_at` | DATETIME | NOT NULL | 更新时间 | 内部 |

约束：`UNIQUE(assignment_id, student_id, version)`，`INDEX(class_id, student_id)`。`submissions` 按版本追加：每个版本一行，`id` 就是返回给前端的 `submission_id`；内容变化插入新行并返回新 id，旧行、旧任务和旧结果都保留。状态流转：创建为 `submitted`，worker 开始为 `grading`，成功为 `graded`；瞬时失败回 `submitted`，永久失败/dead 也回 `submitted`，失败原因只记在 `grade_tasks`。删除规则：保留；不提供删除接口。

### `grade_tasks`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 任务行 id | 内部 |
| `task_id` | CHAR(26) | NOT NULL, UNIQUE | 对外任务标识（ULID） | 内部 |
| `submission_id` | BIGINT | NOT NULL, FK submissions, INDEX | 提交版本行 | 内部 |
| `submission_version` | INT | NOT NULL | 任务对应的提交版本 | 内部 |
| `class_id` | BIGINT | NOT NULL, FK classes | 班级 | 内部 |
| `student_id` | BIGINT | NOT NULL, FK users | 学生 | 个人信息 |
| `status` | ENUM('pending','running','succeeded','failed','dead') | NOT NULL DEFAULT 'pending' | 任务状态 | 内部 |
| `attempts` | INT | NOT NULL DEFAULT 0 | 已执行次数 | 内部 |
| `max_attempts` | INT | NOT NULL DEFAULT 5 | 重试上限 | 内部 |
| `idempotency_key` | VARCHAR(128) | NOT NULL, UNIQUE | `grade:<submission_id>:<version>` | 内部 |
| `error` | VARCHAR(512) | NULL | 最后错误（脱敏） | 内部 |
| `next_run_at` | DATETIME | NULL | 下次可执行时间 | 内部 |
| `started_at` | DATETIME | NULL | 最近一次开始时间 | 内部 |
| `finished_at` | DATETIME | NULL | 终态时间 | 内部 |
| `created_at` | DATETIME | NOT NULL | 创建时间 | 内部 |
| `updated_at` | DATETIME | NOT NULL | 更新时间 | 内部 |

约束：`INDEX(status, next_run_at)`。删除规则：不自动删除；`dead` 任务保留用于排障，清理策略在实现时另行定义。

### `outbox_messages`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 发件箱行 id | 内部 |
| `message_id` | CHAR(26) | NOT NULL, UNIQUE | 消息标识（ULID） | 内部 |
| `idempotency_key` | VARCHAR(128) | NOT NULL, UNIQUE | 与任务相同的幂等键 | 内部 |
| `topic` | VARCHAR(64) | NOT NULL | 目标队列/主题 | 内部 |
| `payload` | JSON | NOT NULL | 消息体（task_id/submission_id/submission_version） | 内部 |
| `status` | ENUM('pending','published') | NOT NULL DEFAULT 'pending' | 投递状态 | 内部 |
| `attempts` | INT | NOT NULL DEFAULT 0 | 发布尝试次数 | 内部 |
| `next_attempt_at` | DATETIME | NULL | 下次重试时间 | 内部 |
| `created_at` | DATETIME | NOT NULL | 创建时间 | 内部 |
| `published_at` | DATETIME | NULL | 确认发布时间 | 内部 |

约束：`INDEX(status, next_attempt_at)`。删除规则：`pending` 不得删除；只允许清理已发布且超过运维保留期的行。

### `grade_results`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 结果行 id | 内部 |
| `submission_id` | BIGINT | NOT NULL, FK submissions, INDEX | 提交 | 内部 |
| `version` | INT | NOT NULL | 提交版本 | 内部 |
| `idempotency_key` | VARCHAR(128) | NOT NULL, UNIQUE | 幂等键 | 内部 |
| `score` | DECIMAL(5,2) | NOT NULL | 0–100 分 | 个人信息 |
| `feedback` | TEXT | NOT NULL | 评语 | 个人信息 |
| `task_id` | CHAR(26) | NOT NULL | 产出结果的任务 | 内部 |
| `graded_at` | DATETIME | NOT NULL | 完成时间 | 内部 |

约束：`UNIQUE(submission_id, version)`；结果写入使用 `INSERT IGNORE`/`ON DUPLICATE KEY UPDATE id=id`，重复投递保留首次分数/评语，不新增第二行。删除规则：随 submission 保留；不提供删除接口。

## 安全配置（第 9 课）

### `audit_logs`

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 审计行 id | 内部 |
| `occurred_at` | DATETIME(6) | NOT NULL | UTC 操作时间 | 内部 |
| `operator_id` | BIGINT | NULL, FK users | 操作人 id；系统事件为空 | 内部 |
| `operator_username` | VARCHAR(64) | NOT NULL | 操作人快照 | 个人信息 |
| `operator_role` | ENUM('teacher','student','system') | NOT NULL | 操作人角色 | 内部 |
| `class_id` | BIGINT | NULL, FK classes | 班级；系统事件为空 | 内部 |
| `operation` | VARCHAR(64) | NOT NULL | 操作类型，如 `config.change`、`skill.run`、`csrf.check` | 内部 |
| `object_type` | VARCHAR(32) | NOT NULL | 对象类型 | 内部 |
| `object_id` | VARCHAR(64) | NOT NULL | 对象标识 | 内部 |
| `result_status` | ENUM('success','failure','denied','accepted') | NOT NULL | 结果 | 内部 |
| `skill_key` | VARCHAR(64) | NULL | 技能标识 | 内部 |
| `duration_ms` | INT | NULL | 耗时 | 内部 |
| `usage_json` | JSON | NULL | 模型/token 用量元数据，不含正文/提示词/密钥 | 内部 |
| `error_code` | VARCHAR(64) | NULL | 错误码 | 内部 |
| `request_id` | VARCHAR(64) | NULL | 关联请求 id | 内部 |

索引：`(occurred_at)`、`(operator_id, occurred_at)`、`(skill_key, occurred_at)`、`(object_type, object_id)`。删除规则：保留；不提供删除接口，清理策略后续定义。

### `assistants`（扩展）

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `class_id` | BIGINT | NULL, FK classes, INDEX | 班级；旧占位行为空 | 内部 |
| `system_prompt` | TEXT | NULL | 教师可配置的助手提示词 | 敏感 |
| `enabled` | BOOLEAN | NOT NULL DEFAULT 1 | 是否启用 | 内部 |
| `updated_at` | DATETIME | NULL | 最近更新时间 | 内部 |

删除规则：本 change 不提供删除接口；已有引用时不得物理删除。

### `skills`（扩展）

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `skill_key` | VARCHAR(64) | NULL, UNIQUE | 稳定标识，如 `grade`、`ask` | 内部 |
| `description` | TEXT | NULL | 描述 | 内部 |
| `enabled` | BOOLEAN | NOT NULL DEFAULT 1 | 是否启用 | 内部 |
| `updated_at` | DATETIME | NULL | 最近更新时间 | 内部 |

删除规则：本 change 不提供删除接口；按 key 查询，旧占位行 key 为空不参与技能运行。

## 2.0 规约追加（活动 change，未实现）

以下表/列来自 `2026-12-05-add-*` 六个活动 change，代码尚未实现；迁移必须先扩后迁、保留旧数据，不能改写历史迁移。

### `class_invites`（class-membership）

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 邀请码 id | 内部 |
| `class_id` | BIGINT | NOT NULL, FK classes, INDEX | 目标班级 | 内部 |
| `code_hash` | CHAR(64) | NOT NULL, UNIQUE | 8 位随机码的 SHA-256；不存明文 | 敏感 |
| `created_by` | BIGINT | NOT NULL, FK users | 创建教师 | 内部 |
| `expires_at` | DATETIME | NOT NULL | 过期时间 | 内部 |
| `max_uses` | INT | NOT NULL | 使用次数上限 | 内部 |
| `used_count` | INT | NOT NULL DEFAULT 0 | 已用次数 | 内部 |
| `revoked_at` | DATETIME | NULL | 撤销时间 | 内部 |
| `created_at` | DATETIME | NOT NULL | 创建时间 | 内部 |

约束：注册在同一事务内创建用户并递增 `used_count`；撤销/过期/用完统一返回同一种失败，不区分原因。

### `users`（2.0 扩展）

追加 `display_name VARCHAR(120) NULL`、`must_change_password BOOLEAN NOT NULL DEFAULT 0`、`last_login_at DATETIME NULL`、`updated_at DATETIME NOT NULL`。初始口令/重置口令只以 bcrypt 哈希写入 `password_hash`，明文只在响应中出现一次，不入库、不写日志。

### `assistants` / `assistant_tags` / `assistant_skills`（class-assistant）

`assistants` 追加 `avatar VARCHAR(16)`（emoji，1–8 码点）、`greeting VARCHAR(500)`、`style ENUM('concise','detailed','socratic')`、`suggested_questions JSON`（0–5 条）。`system_prompt` 保留但由服务端按风格生成，公开接口不得返回。`assistant_tags(assistant_id,tag_id)` 与 `assistant_skills(assistant_id,skill_key)` 均为联合主键；技能 key 只允许 `summary`、`material_explain`、`quiz_draft`。删除助手级联删除关联行；跨班/禁用助手按同形 404。

### `conversations`（conversational-qa）

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 会话 id | 内部 |
| `class_id` | BIGINT | NOT NULL, FK classes | 会话班级 | 内部 |
| `user_id` | BIGINT | NOT NULL, FK users | 创建者；仅本人可见 | 个人信息 |
| `assistant_id` | BIGINT | NULL, FK assistants | 当前助手，删除时 SET NULL | 内部 |
| `title` | VARCHAR(100) | NOT NULL | 默认「新会话」 | 个人信息 |
| `scope_json` | JSON | NULL | `{material_ids?,tag?,unit_id?}` | 内部 |
| `created_at` / `updated_at` | DATETIME | NOT NULL | 时间 | 内部 |

索引：`(user_id,updated_at)`、`(class_id,updated_at)`。删除会话级联删除消息和反馈。

### `messages`（conversational-qa + qa-insights）

| 字段 | 类型 | 约束 | 说明 | 敏感 |
| --- | --- | --- | --- | --- |
| `id` | BIGINT | PK | 消息 id | 内部 |
| `conversation_id` | BIGINT | NOT NULL, FK conversations ON DELETE CASCADE | 会话 | 内部 |
| `class_id` / `user_id` | BIGINT | NOT NULL | 班级/会话本人 | 个人信息 |
| `role` | ENUM('user','assistant') | NOT NULL | 只由服务端写入 | 内部 |
| `content` | MEDIUMTEXT | NOT NULL | 问题或回答正文 | 敏感 |
| `citations_json` | JSON | NULL | 依据数组（material_id/version/start/end/excerpt/page/slide） | 内部 |
| `grounded` | BOOLEAN | NOT NULL DEFAULT 0 | 是否有依据 | 内部 |
| `citation_status` | ENUM('verified','unverified','none') | NOT NULL | 引用校验结果 | 内部 |
| `retrieval_query` | VARCHAR(2000) | NULL | 实际检索问题 | 内部 |
| `rewrite_status` | ENUM('none','rewritten','fallback') | NOT NULL | 追问改写状态 | 内部 |
| `scope_json` | JSON | NULL | 本条消息范围 | 内部 |
| `assistant_id` | BIGINT | NULL | 本轮助手快照 | 内部 |
| `reply_to_message_id` / `superseded_by` | BIGINT | NULL | 重生成关联 | 内部 |
| `question_normalized` | VARCHAR(512) | NULL | 未命中聚合用规范化问题 | 个人信息 |
| `question_hash` | CHAR(64) | NULL | 规范化问题的 SHA-256 | 内部 |
| `created_at` | DATETIME | NOT NULL | 创建时间 | 内部 |

索引：`(conversation_id,id)`、`(class_id,created_at)`、`(class_id,grounded,question_hash)`。`role=assistant` 只能由服务端在流结束后写入；客户端 `system` 消息不得入库。

### `message_feedback`（qa-insights）

`id BIGINT PK`、`message_id BIGINT NOT NULL FK messages ON DELETE CASCADE`、`class_id BIGINT NOT NULL`、`user_id BIGINT NOT NULL`、`rating ENUM('useful','unuseful') NOT NULL`、`created_at/updated_at DATETIME NOT NULL`。唯一键 `(message_id,user_id)`；仅消息所属会话本人可写，教师不可写；反馈不复制消息正文到审计。

### `handouts` / `handout_items`（course-teaching）

`handouts` 追加 `description TEXT NULL`、`position INT NOT NULL DEFAULT 0`、`status ENUM('draft','scheduled','published') NOT NULL DEFAULT 'draft'`、`publish_at DATETIME NULL`、`created_by BIGINT NULL`、`updated_at DATETIME NOT NULL`；索引 `(class_id,status,position)`。`handout_items`：`id`、`unit_id`、`class_id`、`item_type ENUM('material','quiz','assignment')`、`item_id`、`position`、`created_at`；唯一键 `(unit_id,item_type,item_id)`，索引 `(unit_id,position)`。未发布/定时未到的单元对学生按同形 404。

### `assignments` / `assignment_materials` / `submissions` / `grade_results` 扩展（course-teaching）

- `assignments` 追加 `instructions MEDIUMTEXT NULL`、`due_at DATETIME NULL`、`allow_late BOOLEAN NOT NULL DEFAULT 0`、`status ENUM('draft','scheduled','published','closed') NOT NULL DEFAULT 'draft'`、`publish_at DATETIME NULL`、`updated_at DATETIME NOT NULL`；保留既有 `published` 并在迁移中由 `status` 回填。
- `assignment_materials(assignment_id,material_id,class_id)`：主键 `(assignment_id,material_id)`，索引 `(material_id)`；材料必须同班且未删除。
- `submissions` 追加 `kind ENUM('text','file') NOT NULL DEFAULT 'text'`、`file_name VARCHAR(255) NULL`、`storage_name VARCHAR(80) NULL`、`byte_size BIGINT NULL`、`sha256 CHAR(64) NULL`、`late BOOLEAN NOT NULL DEFAULT 0`；文件提交时 `body` 可为空字符串，版本追加语义不变。
- `grade_results` 追加 `score_source ENUM('model','teacher') NOT NULL DEFAULT 'model'`、`revision INT NOT NULL DEFAULT 1`、`task_id CHAR(26) NULL`；唯一键保持 `(submission_id,version)`，教师评语复用 `feedback`。

### `quizzes` / `quiz_questions` / `quiz_attempts` / `wrong_items`（practice-insights）

- `quizzes`：`id`、`class_id`、`title VARCHAR(120)`、`description TEXT`、`status ENUM('draft','published')`、`published_at DATETIME NULL`、`created_by`、`created_at`、`updated_at`；索引 `(class_id,status,published_at)`。
- `quiz_questions`：`id`、`quiz_id`、`class_id`、`type ENUM('single','multiple','true_false','fill')`、`stem TEXT`、`options JSON`、`answer JSON`、`explanation TEXT`、`source_material_id`、`source_version`、`source_start`、`source_end`、`points INT`、`position INT`；唯一键 `(quiz_id,position)`。答案/解析只给教师和提交后的学生。
- `quiz_attempts`：`id`、`quiz_id`、`student_id`、`class_id`、`answers JSON`、`score DECIMAL(5,2)`、`detail JSON`、`idempotency_key VARCHAR(128)`、`created_at`；唯一键 `(student_id,quiz_id,idempotency_key)`。
- `wrong_items`：`id`、`student_id`、`class_id`、`question_id`、`wrong_count`、`correct_streak`、`mastered_at DATETIME NULL`、`last_attempt_at`；唯一键 `(student_id,question_id)`；连续答对两次置 `mastered_at`，答错重置 streak。

### `announcements` / `notifications`（practice-insights）

- `announcements`：`id`、`class_id`、`title VARCHAR(120)`、`body MEDIUMTEXT`、`status ENUM('draft','published')`、`published_at`、`created_by`、`created_at`、`updated_at`；索引 `(class_id,status,published_at)`。
- `notifications`：`id`、`class_id`、`user_id`、`type ENUM('assignment','grade','quiz','announcement','assignment_due')`、`object_id`、`dedupe_key VARCHAR(191)`、`created_at`、`read_at DATETIME NULL`；唯一键 `(user_id,dedupe_key)`，索引 `(user_id,read_at,created_at)`。通知生成失败不得回滚作业/批改主事务；截止提醒按 dedupe_key 幂等。

### 2.0 通用约束

- 所有新表带 `class_id`（`skills` 除外），写入班级只来自会话；跨班/不存在/他人私有统一同形 404。
- 会话、消息、反馈、错题、阅读进度、收藏只对本人可见；教师不得读学生原始会话；学情只返回聚合或本人数据。
- 所有 Cookie 写请求复用 security-hardening 的 CSRF/Origin 校验；Bearer 只给脚本；审计不写正文、提示词、答案或密钥。
- 删除/导出遵循 `docs/standards/07-data.md` 的副本清单；新表迁移先扩后迁，空库/旧库/重复执行都要验证。

## 占位表（本 change 不提供业务接口）

`handouts` 仍为占位；`assignments`、`assistants`、`skills` 已被第 8/9 课最小使用。后续模块扩展前必须先补数据字典、迁移和规约。

## 变更记录

### Phase3.2追加结构（已批准四技能合同）

`grade_results.score_source VARCHAR(16) NOT NULL DEFAULT 'model'`：model/teacher来源；`revision INT NOT NULL DEFAULT 1`：同submission/version人工CAS版本。`task_id CHAR(26)`扩为可空，只供未入队先人工创建结果；不伪造任务/outbox。旧结果默认回填model/revision=1，唯一键保持。

`assignment_hint_catalogs`：assignment_id BIGINT主键/FK、problem_key VARCHAR(128)、hints_json JSON（1..3个id/text，文本1..500码点）、reviewed_by BIGINT可空/FK(users)、reviewed_at DATETIME可空、content_source VARCHAR(32)、created_at/updated_at DATETIME。只有本班teacher审核者与非空审核时间的目录可读取；缺/未审核/结构非法目录不调用模型。content_source=synthetic_test明确标识隔离测试模拟审核；真实内容未审核不启用。本阶段无公网配置/审核接口，教师服务端维护目录并承担语义责任，不能由AI自动签署。

目录内容属内部教学数据，不含标准答案字段；正文和目录不进日志。目录由assignment_id关联作业归属，不接受客户端目录。受控目录不新增真实凭证字段。迁移追加于db/phase32.go，串行锁防止API/worker重复DDL；空库/旧库和重复执行另有测试记录。保留扩展schema回退，存在task_id=NULL时旧二进制不可盲目回退，不缩列、不删除人工结果。现阶段无作业删除API；未来删除须在对应合同中先处理目录外键及数据留存。

| 日期 | 变更 | 迁移 |
| --- | --- | --- |
| 2026-10-28 | 初版：现有表 + `2026-10-14-upgrade-material-library` 新增/修改 | `0001`、`0002` |
| 2026-11-05 | 第 8 课：新增 `submissions`、`grade_tasks`、`outbox_messages`、`grade_results`，扩展 `assignments` | `db.Migrate`（IF NOT EXISTS + ensureColumn） |
| 2026-11-17 | 第 9 课：`sessions.csrf_token`、`audit_logs`，扩展 `assistants`/`skills` | `db.Migrate`（IF NOT EXISTS + ensureColumn + ensureIndex） |
# Phase3.3 追加观测事实

`skill_observations`为内部运行聚合事实，不提供应用用户直接查询入口；原七列审计仍在`audit_logs`且教师本班过滤/学生403不变。SQL落audit/metrics/db包。

|字段|类型/约束|含义与敏感级别|
|---|---|---|
|logical_call_id|VARCHAR(64)，主键第1列|grade为task_id；guide/explain为服务端逻辑调用ID；内部受控关联，不作指标标签|
|event_kind|VARCHAR(16)，主键第2列|当前写terminal，唯一逻辑终态|
|skill_key|VARCHAR(16)，索引skill_key/result_status|仅grade/guide/explain，低基数内部元数据|
|result_status|VARCHAR(16)|success/failure/denied；accepted/pending/running不计终态|
|duration_ms|BIGINT NULL|grade逻辑创建至终态耗时；同步技能服务耗时；毫秒，不是HTTP入队耗时冒充模型耗时|
|created_at|DATETIME(6)，时间索引|UTC事实写入时间|

事实和对应七列审计同事务写入；唯一(logical_call_id,event_kind)在重投/重试/重启下防止重复。失败事务均回滚；原审计行不删。追加建表使用IF NOT EXISTS；应用回滚保留表及数据，不删历史卷。审计usage仅网关允许的token计数及服务端模型名，加受控关联元数据logical_call_id和event_kind=terminal，二者不作指标标签；usage_status为known/unknown/not_applicable，未知不填假0，未配置价格不推算费用。
