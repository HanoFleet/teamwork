# 设计：课程教学

## Context

现有 `handouts` 只有 id、class_id、title；`assignments` 只有 title、published、created_by、created_at；`submissions` 已按 `(assignment_id, student_id, version)` 保存不可变版本，`grade_tasks`、`outbox_messages`、`grade_results` 已由 async-grading 固定 202、幂等键和 worker 确认语义。模块一将提供 `material_reads` 与材料版本，模块二的生成练习能力可被单元提问和练习复用。本设计只新增编排与教学数据，不改变材料、练习和作业各自的可见性。

## Decisions

### D01：单元只编排，不复制内容

- 选了什么：`handout_items` 只存 `item_type` 与 `item_id`，单元读取时联查材料、练习和作业的当前行；发布单元不改变被引用资源的发布状态。
- 放弃了什么：把材料正文、题目和作业说明复制进单元，或由单元统一覆盖子资源可见性。
- 代价由谁承担：教师需要分别发布单元内的练习和作业；学生看到一个单元卡片，但其中未发布的子项仍不可访问。

### D02：发布状态在读时按 publish_at 判定

- 选了什么：单元和作业保存 draft/scheduled/published/closed 与 publish_at；列表和详情统一用 `status='published' AND publish_at <= now` 判定学生可见，未满足即同形 404。
- 放弃了什么：后台定时任务在 publish_at 到达时改状态，或依赖客户端时间。
- 代价由谁承担：每次读取多一个时间条件；发布时刻由服务端时钟决定，运维必须保证容器时钟同步。

### D03：提交版本只追加，不覆盖

- 选了什么：复用 `submissions` 的不可变版本语义；内容相同（同一正文或同一文件 SHA-256）复用当前 submission_id/version，内容变化插入 version+1 并返回新 submission_id，旧行、旧任务和旧结果保留。
- 放弃了什么：原地更新 body、删除旧版本、在提交表上只保留最新一行。
- 代价由谁承担：数据库和文件存储随重提增长；查询当前版本必须按最高 version 过滤，列表与详情都要遵守。

### D04：人工批改使用独立 CAS 接口

- 选了什么：人工分数走 `PATCH /api/submissions/{id}/grade-result`，请求带 `base_revision`，事务锁 submission 与同版本结果，`score_source=teacher` 且 revision 加一；`POST /api/submissions/{id}/grade` 只保留给学生入队异步批改。
- 放弃了什么：让教师复用 202 入队接口打分，或用“后写覆盖”处理并发评分。
- 代价由谁承担：前端和测试需要区分“入队”和“人工改分”两个入口；并发教师必须重新读取 revision 后再提交，迟到模型结果由 worker 按 `score_source` 保留人工值。

### D05：CSV 由服务端流式生成并做公式转义

- 选了什么：成绩 CSV 在服务端按本班查询、稳定排序后流式写出，固定九列；以 `= + - @` 开头的单元格加前导单引号。
- 放弃了什么：把成绩拼进 JSON 再由前端导出，或把未转义的用户显示名直接写入 CSV。
- 代价由谁承担：服务端承担查询与编码；前端只负责下载，不再二次加工成绩。

## Interfaces

| 方法与路径 | 角色 | 成功 | 主要失败 |
| --- | --- | --- | --- |
| `GET/POST /api/units`，`GET/PATCH/DELETE /api/units/{id}` | 教师写；本班学生读已发布 | 200/201，含 title、description、position、status、publish_at | 400 字段非法；403 学生写；404 跨班/不存在；503 数据库不可用 |
| `PUT /api/units/{id}/items` | 本班教师 | 200，返回按 position 排序的条目 | 400 重复/非法类型/跳号；403 学生；404 跨班引用/单元；503 |
| `POST /api/units/{id}/publish` | 本班教师 | 200，published 或 scheduled | 400 过去时间/空 publish_at；403 学生；404 跨班/不存在；503 |
| `POST /api/units/{id}/ask` | 本班学生/教师 | 200，回答与 citations 只来自单元内材料 | 400 空问题；404 未发布/跨班/不存在；503 检索依赖不可用 |
| `GET/POST /api/assignments`，`GET/PATCH/DELETE /api/assignments/{id}` | 教师写；本班学生读已发布 | 200/201，含 instructions、material_ids、due_at、allow_late、status | 400 字段/材料非法；403 学生写；404 跨班/不存在；503 |
| `POST /api/assignments/{id}/publish` | 本班教师 | 200，published 或 scheduled，幂等 | 400 过去时间；403 学生；404 跨班/不存在；503 |
| `POST /api/assignments/{id}/submissions` | 本班学生本人 | 200/201，返回 submission_id、version、late、status；保持 async-grading 文本提交契约 | 400 空内容；403 迟交不允许；404 他人/跨班；413 超限；503 |
| `POST /api/assignments/{id}/submissions/file` | 本班学生本人 | 200/201，multipart 文件提交，返回文件元数据和版本 | 400 非法文件；403 迟交不允许；404 他人/跨班；413 超限；503 |
| `GET /api/assignments/{id}/submissions` | 本班教师 | 200，当前版本列表 | 403 学生；404 跨班/不存在；503 |
| `GET /api/submissions/{id}` | 本人或本班教师 | 200，提交正文/文件元数据和当前版本 | 403 非本人非教师；404 他人/跨班/不存在；503 |
| `GET /api/submissions/{id}/file` | 本人或本班教师 | 200，附件下载，`Content-Disposition: attachment` | 403 非本人非教师；404 他人/跨班/不存在；503 |
| `PATCH /api/submissions/{id}/grade-result` | 本班教师 | 200，score、feedback、score_source=teacher、revision | 400 非法分数/评语；403 学生；404 跨班/不存在；409 revision 冲突；503 |
| `GET /api/assignments/{id}/grades.csv` | 本班教师 | 200，UTF-8 CSV，九列稳定排序 | 403 学生；404 跨班/不存在；503 |
| `POST /api/submissions/{id}/grade` | 提交学生本人 | 202，task_id、status=pending、status_url | 400 内容非法；403 教师；404 其他学生/跨班/不存在；503 事务失败 |

所有写接口沿用 `security-hardening` 的 Cookie、CSRF 和 Origin 规则。按 id 访问先取整行，再核对 class_id 与归属；跨班、他人和不存在统一同形 404，响应体不包含标题、正文、分数或存储路径。

## Data Model

- `handouts` 追加：`description TEXT NULL`、`position INT NOT NULL DEFAULT 0`、`status ENUM('draft','scheduled','published') NOT NULL DEFAULT 'draft'`、`publish_at DATETIME NULL`、`created_by BIGINT NULL`、`updated_at DATETIME NOT NULL`；索引 `(class_id, status, position)`。
- `handout_items` 新建：`id`、`unit_id`、`class_id`、`item_type ENUM('material','quiz','assignment')`、`item_id`、`position INT`、`created_at`；唯一键 `(unit_id, item_type, item_id)`，索引 `(unit_id, position)`，外键指向 `handouts` 与 `classes`。
- `assignments` 追加：`instructions MEDIUMTEXT NULL`、`due_at DATETIME NULL`、`allow_late BOOLEAN NOT NULL DEFAULT 0`、`status ENUM('draft','scheduled','published','closed') NOT NULL DEFAULT 'draft'`、`publish_at DATETIME NULL`、`updated_at DATETIME NOT NULL`；保留既有 `published` 并在迁移中由 status 回填。
- `assignment_materials` 新建：`assignment_id`、`material_id`、`class_id`；主键 `(assignment_id, material_id)`，索引 `(material_id)`。
- `submissions` 追加：`kind ENUM('text','file') NOT NULL DEFAULT 'text'`、`file_name VARCHAR(255) NULL`、`storage_name VARCHAR(80) NULL`、`byte_size BIGINT NULL`、`sha256 CHAR(64) NULL`、`late BOOLEAN NOT NULL DEFAULT 0`；正文仍存 `body`，文件提交时 `body` 为空字符串。
- `grade_results` 追加：`score_source ENUM('model','teacher') NOT NULL DEFAULT 'model'`、`revision INT NOT NULL DEFAULT 1`、`task_id CHAR(26) NULL`；唯一键保持 `(submission_id, version)`，`(submission_id, version)` 与 submission 版本一一对应。

## Migration Plan

1. 先执行模块一的版本化迁移机制；本 change 只追加新版本 SQL，不修改已执行脚本。
2. 新建 `handout_items`、`assignment_materials`，追加 `handouts`、`assignments`、`submissions`、`grade_results` 列；已有 `handouts` 与 `assignments` 回填 `status='draft'`、`position=0`、`updated_at=created_at`。
3. 既有 `submissions` 回填 `kind='text'`、`late=0`；既有 `grade_results` 回填 `score_source='model'`、`revision=1`，`task_id` 保留原值。
4. 为 `handouts (class_id,status,position)`、`handout_items (unit_id,position)`、`assignments (class_id,status,publish_at)`、`submissions (class_id,student_id,assignment_id,version)` 建索引。
5. 回退只允许在停止写入口后进行：删除新增表与新增列；回退前导出 `handout_items`、`assignment_materials` 和文件提交元数据，避免丢失编排与版本对应关系。
6. 迁移幂等：重复执行不重复建表、不覆盖已有 status、due_at、提交正文或人工分数。

## Risks / Trade-offs

- 读时发布判定依赖服务端时钟；容器时钟漂移会让定时资源提前或延后可见，部署必须启用 NTP 或等价同步。
- 人工批改与 worker 结果并发写同一 `(submission_id, version)`；必须按 override 合同先锁 submission 再锁结果，worker 看到 `score_source=teacher` 时只推进任务、不覆盖分数。
- 文件提交需要与回滚/替换保持一致性；数据库事务提交前文件已落盘时，失败路径必须删除孤儿文件，成功路径必须保证下载接口只读当前版本。
- 学习路径逐单元计算完成度会产生 N+1 查询；实现应按班一次性聚合阅读、作答和提交，再按单元组装，避免学生列表放大查询。
- 单元范围提问若只在前端过滤材料，会泄露同班其他材料；服务端必须把 material_id 集合下推到检索层，并在回填正文时再次核对班级。
- CSV 的 feedback 和 display_name 来自用户输入，必须统一做公式前缀转义和 UTF-8 BOM 处理，避免表格软件执行公式或显示乱码。
