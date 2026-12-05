# 设计：练习与学情

## Context

现有系统只有材料、问答、作业/提交和异步批改，没有练习、题目、作答、错题、公告、通知和学情接口。模块三要求学生在提交后立即看到分数、正确答案、解析和出处，提交前这些字段不能进入浏览器；教师需要按班聚合学生、材料和题目，并导出 CSV；通知必须覆盖作业发布、批改完成、练习发布、公告和截止提醒，且同一提醒不能重复。统计直接读业务表，不新增汇总表。

## Decisions

### D01：学生题目 DTO 与判分分离

- 选了什么：学生题目接口只序列化题干、选项、分值、题型和出处标识，不序列化 `answer`、`explanation`、`source_text`；提交时由服务端读取完整题目、判分并在响应中返回答案与解析。
- 放弃了什么：把完整题目对象下发给前端隐藏，或让前端判分后回传分数。
- 代价由谁承担：服务端承担判分和响应组装；前端需要提交后才能渲染解析；所有新增题目字段必须经过显式 DTO 白名单。

### D02：连续两次答对才掌握

- 选了什么：`wrong_items` 以 `(student_id, question_id)` 唯一，答错累计 `wrong_count` 并清零 `correct_streak`；复习答对递增 streak，达到 2 写 `mastered_at` 并默认列表过滤，之后答错清空 `mastered_at`。
- 放弃了什么：一次答对即掌握、按时间衰减、按错题次数阈值自动掌握。
- 代价由谁承担：学生需要两次正确复习才能移出错题本；教师看到的是保守的未掌握数量。

### D03：通知在事件点扇出并用 dedupe_key 幂等

- 选了什么：作业发布、批改完成、练习发布、公告在事件事务内按目标学生写入 `notifications`，每条带 `dedupe_key` 唯一键；截止提醒由扫描器按 `user_id + assignment_id + deadline` 生成同一 key。
- 放弃了什么：读取时临时计算未读数、每次扫描无条件插入、只在前端去重。
- 代价由谁承担：事件点写放大；扫描器必须处理数据库失败并在下一轮重试；唯一键冲突按已存在处理。

### D04：学情直接聚合业务表

- 选了什么：教师学情、学生统计和首页待办直接查询 `material_reads`、`submissions`、`grade_results`、`quiz_attempts`、`wrong_items`、`messages` 等业务表，固定带会话班级或本人条件。
- 放弃了什么：另建 `stats_daily` 汇总表、事件驱动更新、缓存快照。
- 代价由谁承担：查询复杂度上升，需要为 `(class_id, student_id)`、`(class_id, created_at)` 等路径建索引；数据规模扩大后由数据库承担。

### D05：生成草稿先预览再确认，不自动发布

- 选了什么：生成练习技能输出 JSON 草稿，`dry_run=1` 逐题校验并返回 valid/invalid，`dry_run=0` 只创建有效题的 draft 练习；发布仍走练习发布校验。
- 放弃了什么：生成后直接发布、把无效题静默丢弃、让模型输出直接入库。
- 代价由谁承担：教师需要审阅草稿并手动发布；服务端需要维护题目 schema 校验和逐行原因。

## Interfaces

| 方法与路径 | 角色 | 成功 | 主要失败 |
| --- | --- | --- | --- |
| `GET/POST /api/quizzes`，`GET/PATCH/DELETE /api/quizzes/{id}` | 教师写；学生读已发布 | 200/201，含 title、description、status、总分 | 400 字段非法；403 学生写；404 draft/跨班；503 |
| `POST /api/quizzes/{id}/publish` | 本班教师 | 200，published | 400 无题/总分为 0；403 学生；404 跨班/不存在；503 |
| `GET/POST /api/quizzes/{id}/questions`，`PATCH/DELETE /api/questions/{id}` | 本班教师 | 200/201，题干、选项、分值、出处 | 400 题型/答案/选项/出处非法；403 学生；404 跨班；503 |
| `GET /api/quizzes/{id}` | 本班学生 | 200，题干、选项、分值，不含答案/解析 | 404 draft/跨班/不存在；503 |
| `POST /api/quizzes/{id}/attempts` | 本班学生 | 200，score、逐题 correct、answer、explanation、source | 400 答案非法；404 draft/跨班；503 |
| `GET /api/wrong-items`，`POST /api/wrong-items/{id}/review` | 本班学生本人 | 200，错题与掌握状态 | 400 状态非法；404 他人/跨班；503 |
| `GET/POST /api/announcements`，`PATCH/DELETE /api/announcements/{id}` | 教师写；学生读已发布 | 200/201 | 400 字段非法；403 学生写；404 draft/跨班；503 |
| `GET /api/notifications`，`GET /api/notifications/unread-count` | 本人 | 200，倒序通知或未读数 | 400 分页非法；401 未登录；503 |
| `POST /api/notifications/{id}/read` | 本人 | 200，幂等设置 read_at | 404 他人/跨班/不存在；503 |
| `GET /api/stats/students`，`GET /api/stats/materials`，`GET /api/stats/questions` | 本班教师 | 200，班级聚合 | 400 分页/时间非法；403 学生；503 |
| `GET /api/stats/me` | 本人学生 | 200，本人统计 | 403 教师；503 |
| `GET /api/dashboard` | 学生/教师 | 200，按角色返回待办 | 400 view 非法；403 学生教师视图；503 |
| `GET /api/stats/students.csv` | 本班教师 | 200，UTF-8 CSV 八列 | 403 学生；503 |
| `POST /api/quizzes/import?dry_run=1/0` | 本班教师 | 200，逐题 valid/invalid 或创建 draft | 400 超 100 题/题型/答案/出处非法；403 学生；503 生成服务不可用 |

所有按 id 访问先取整行，再核对班级与归属；跨班、他人和不存在统一同形 404。成绩、统计和通知响应不得包含口令哈希、token、其他班数据或未授权的学生正文。

## Data Model

- `quizzes`：`id`、`class_id`、`title VARCHAR(120)`、`description TEXT`、`status ENUM('draft','published')`、`published_at DATETIME NULL`、`created_by`、`created_at`、`updated_at`；索引 `(class_id,status,published_at)`。
- `quiz_questions`：`id`、`quiz_id`、`class_id`、`type ENUM('single','multiple','true_false','fill')`、`stem TEXT`、`options JSON`、`answer JSON`、`explanation TEXT`、`source_material_id`、`source_version INT`、`source_start INT`、`source_end INT`、`points INT`、`position INT`；索引 `(quiz_id,position)`，唯一键 `(quiz_id,position)`。
- `quiz_attempts`：`id`、`quiz_id`、`student_id`、`class_id`、`answers JSON`、`score DECIMAL(5,2)`、`detail JSON`、`idempotency_key VARCHAR(128)`、`created_at`；唯一键 `(student_id,quiz_id,idempotency_key)`，索引 `(quiz_id,student_id,created_at)`。
- `wrong_items`：`id`、`student_id`、`class_id`、`question_id`、`wrong_count INT`、`correct_streak INT`、`mastered_at DATETIME NULL`、`last_attempt_at DATETIME`；唯一键 `(student_id,question_id)`，索引 `(class_id,student_id,mastered_at)`。
- `announcements`：`id`、`class_id`、`title VARCHAR(120)`、`body MEDIUMTEXT`、`status ENUM('draft','published')`、`published_at DATETIME NULL`、`created_by`、`created_at`、`updated_at`；索引 `(class_id,status,published_at)`。
- `notifications`：`id`、`class_id`、`user_id`、`type ENUM('assignment','grade','quiz','announcement','assignment_due')`、`object_id BIGINT`、`dedupe_key VARCHAR(191)`、`created_at`、`read_at DATETIME NULL`；唯一键 `(user_id,dedupe_key)`，索引 `(user_id,read_at,created_at)`。

判分固定规则：single/true_false 全对得分，multiple 必须与正确集合完全一致才得分，fill 对每个空做去首尾空白和大小写不敏感的精确匹配；未作答按错误处理；总分按题目 points 求和，正确率按 attempts 中得分大于 0 的题目比例统计。

## Migration Plan

1. 在模块一的版本化迁移机制下新增一版 SQL，创建 `quizzes`、`quiz_questions`、`quiz_attempts`、`wrong_items`、`announcements`、`notifications` 六张表。
2. 为 `quizzes (class_id,status,published_at)`、`quiz_questions (quiz_id,position)`、`quiz_attempts (quiz_id,student_id,created_at)`、`wrong_items (class_id,student_id,mastered_at)`、`announcements (class_id,status,published_at)`、`notifications (user_id,read_at,created_at)` 建索引。
3. 唯一键先建后放量：`quiz_attempts (student_id,quiz_id,idempotency_key)`、`wrong_items (student_id,question_id)`、`notifications (user_id,dedupe_key)` 必须在上线前存在，不能靠应用层先查后写。
4. 不新增学情汇总表；统计查询随本 change 上线，已有业务表数据自然进入统计，不需要回填。
5. 回退时先停练习、公告和提醒写入，再删除六张表；回退前导出通知 dedupe_key 与错题掌握记录，避免重复提醒或掌握状态丢失。

## Risks / Trade-offs

- 答案保护依赖 DTO 白名单；任何复用完整题目结构体的 handler、日志或错误响应都会泄露 answer，需要单元测试和响应字段断言双重覆盖。
- 多选与填空的判分规则一旦上线就成为成绩口径；改规则必须新版本化或显式重算，不能静默修改历史 attempt。
- 通知扇出在班级人数多时会产生批量写入；必须分批插入并处理唯一键冲突，避免单个事务过大。
- 截止提醒扫描与作业截止时间必须使用同一服务端时钟；重复扫描和进程重启都依赖 `dedupe_key` 唯一约束兜底。
- 学情查询涉及多表聚合，缺少索引会拖慢首页；必须固定班/人条件并限制返回条数，不能先拉全表再前端过滤。
- CSV 的 display_name 来自用户输入，必须做公式前缀转义；统计响应和 CSV 都要排除口令哈希、token 和其他班数据。
