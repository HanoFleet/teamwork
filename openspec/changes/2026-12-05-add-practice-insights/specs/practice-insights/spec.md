# practice-insights Specification

## Purpose

规定练习与题目、学生作答与即时判分、错题本与掌握、公告与通知、教师学情、学生本人统计、首页待办、CSV 导出和生成练习草稿导入的行为，并固定答案保护、幂等与隐私边界。

## ADDED Requirements

### Requirement: 练习 CRUD 与发布

教师 SHALL 在本班创建、编辑、删除练习，字段含 title(1..120)、description、status(draft/published) 与 published_at；只有 draft 可编辑或删除，发布 MUST 校验至少 1 道题且总分大于 0，发布后题目不可变。学生列表和详情 MUST 只含本班 published 练习，draft 按 id MUST 返回 404；学生写 MUST 返回 403；非法字段 MUST 返回 400；跨班 MUST 返回 404。

#### Scenario: 创建草稿并在发布后可见

- **GIVEN** `teacher_a` 属于 A 班
- **WHEN** 调用 `POST /api/quizzes` 创建练习 Q1，加入一道有效题目后调用 `POST /api/quizzes/Q1/publish`，再由 `student_a1` 调用 `GET /api/quizzes`
- **THEN** 创建返回 201，状态为 draft；发布返回 200，状态为 published
- **AND** 学生列表出现 Q1，详情返回题干、选项和总分，不返回答案或解析

#### Scenario: 草稿对学生返回 404

- **GIVEN** A 班练习 Q1 仍为 draft
- **WHEN** `student_a1` 调用 `GET /api/quizzes` 和 `GET /api/quizzes/Q1`
- **THEN** 列表不出现 Q1，详情返回 404
- **AND** 响应不含 Q1 的标题、题干或选项

#### Scenario: 学生写练习被拒

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `POST /api/quizzes`、`PATCH /api/quizzes/{id}` 或 `DELETE /api/quizzes/{id}`
- **THEN** 每个响应都是 403 `forbidden`
- **AND** 练习与题目都不变化

#### Scenario: 非法练习字段被拒

- **GIVEN** `teacher_a` 已登录
- **WHEN** 提交空 title、121 字符 title 或发布 0 道题的练习
- **THEN** 响应为 400 `invalid_request`
- **AND** 不新增练习行，草稿状态不变

### Requirement: 题目 CRUD、四种题型与出处

教师 SHALL 为 draft 练习创建、修改、删除题目，type MUST 为 single、multiple、true_false、fill 之一；每题 MUST 有 1..2000 码点题干、正确答案、解析和出处（material_id、version、start_offset、end_offset）。single/true_false MUST 有且仅有 1 个正确项，multiple MUST 至少 2 个正确项，fill MUST 有 1..10 个可接受答案。选项重复、答案越界或出处跨班 MUST 返回 400，学生 MUST 返回 403，跨班练习 MUST 返回 404。

#### Scenario: 创建四种题型

- **GIVEN** `teacher_a` 有 A 班 draft 练习 Q1 和 A 班材料 M1
- **WHEN** 依次创建 single、multiple、true_false、fill 各一道题，均带题干、答案、解析和 M1 的版本与区间
- **THEN** 四个响应都是 201，type 与请求一致，出处指向 M1 的当前版本
- **AND** 题目按创建顺序出现在 Q1 详情，总分等于各题分值之和

#### Scenario: 答案与选项非法被拒

- **GIVEN** 教师已登录且 Q1 为 draft
- **WHEN** 提交 single 两个正确项、multiple 一个正确项、fill 零个答案、重复选项或答案索引越界
- **THEN** 每个响应都是 400 `invalid_request`
- **AND** 不新增题目，Q1 总分不变

#### Scenario: 出处跨班被拒

- **GIVEN** `teacher_a` 属于 A 班，B 班有材料 M2
- **WHEN** 创建题目时把出处指向 M2
- **THEN** 响应为 400 `invalid_request`
- **AND** 不新增题目，响应不泄露 M2 的标题或正文

#### Scenario: 学生写题目被拒

- **GIVEN** `student_a1` 已登录且 A 班 Q1 为 draft
- **WHEN** 调用 `POST /api/quizzes/Q1/questions`、`PATCH` 或 `DELETE`
- **THEN** 每个响应都是 403 `forbidden`
- **AND** 题目和答案都不变化

### Requirement: 学生作答与即时判分

已发布练习的题目接口 MUST NOT 返回答案、解析或出处正文；学生 `POST /api/quizzes/{id}/attempts` 提交 answers 后，服务端 MUST 在同一请求内判分并返回 score、逐题对错、正确答案、解析和出处链接。未提交前任何响应 MUST NOT 含 answer、explanation 或 source_text。相同 idempotency_key 重试 MUST 返回同一 attempt 和分数；非法题目、答案类型或缺失必答 MUST 返回 400；未发布/跨班 MUST 返回 404。

#### Scenario: 提交前不下发答案解析

- **GIVEN** A 班已发布练习 Q1 含单选、多选、判断和填空各一题
- **WHEN** `student_a1` 调用 `GET /api/quizzes/Q1` 和题目列表
- **THEN** 响应只含题干、选项、分值和题型
- **AND** 响应不含 answer、explanation、source_text 或可推导正确答案的字段

#### Scenario: 提交后立即判分并返回解析

- **GIVEN** `student_a1` 已登录且 Q1 已发布
- **WHEN** 提交一题正确、一题错误的 answers
- **THEN** 响应为 200，返回总分、逐题 correct 与得分
- **AND** 每道题返回正确答案、解析和可打开的出处链接，student 只能看到本次 attempt

#### Scenario: 相同幂等键重试复用 attempt

- **GIVEN** Q1 的一次作答已返回 attempt_id 与分数
- **WHEN** 使用相同 idempotency_key 再次提交相同 answers
- **THEN** 响应为 200，返回同一 attempt_id 和同一分数
- **AND** `quiz_attempts` 不新增第二行，练习统计不重复计数

#### Scenario: 非法答案被拒

- **GIVEN** Q1 已发布且学生已登录
- **WHEN** 提交未知题目 id、错误答案类型、缺失必答题或超出选项范围的答案
- **THEN** 响应为 400 `invalid_request`
- **AND** 不创建 attempt，不返回答案或解析

#### Scenario: 未发布与跨班练习 404

- **GIVEN** A 班有 draft 练习 Q1，B 班有已发布练习 Q2
- **WHEN** `student_a1` 分别提交 Q1、Q2 和 id 999999 的作答
- **THEN** 三个响应都是 404，响应体和 `Content-Type` 相同
- **AND** 响应不含题干、答案或解析

### Requirement: 错题本与连续两次掌握

答错的题 MUST 自动写入 `wrong_items`，同一学生同一题 MUST 只有一行并累计 wrong_count。复习重新作答正确时 SHALL 增加 correct_streak；连续两次正确 MUST 标记 mastered_at 并从默认错题本移除，之后再次答错 MUST 重置 streak 并恢复未掌握。学生 MUST 只能读写自己的错题，他人/跨班 MUST 返回 404；非法状态参数 MUST 返回 400。

#### Scenario: 答错自动进入错题本

- **GIVEN** `student_a1` 首次作答 Q1 且某题答错
- **WHEN** 提交答案并随后调用 `GET /api/wrong-items`
- **THEN** 该题出现在错题本，wrong_count=1，correct_streak=0，mastered_at 为空
- **AND** `wrong_items` 对该学生和题目只有一行

#### Scenario: 连续两次答对标记掌握

- **GIVEN** 某题已在错题本，correct_streak=0
- **WHEN** 学生在两次独立复习作答中都答对该题
- **THEN** 第一次后 streak=1，第二次后 streak=2
- **AND** mastered_at 非空，该题从默认错题本列表移除

#### Scenario: 掌握后再次答错重置

- **GIVEN** 某题已标记 mastered_at 且不在默认错题本
- **WHEN** 学生再次答错该题
- **THEN** mastered_at 清空，correct_streak=0，wrong_count 加一
- **AND** 该题重新出现在默认错题本列表

#### Scenario: 他人与跨班错题 404

- **GIVEN** A 班 `student_a1` 和 `student_a2` 各有错题，B 班也有错题
- **WHEN** A1 请求 A2 的错题 id 或 B 班错题 id
- **THEN** 两个响应都是 404，与不存在 id 相同
- **AND** 响应不含题干、答案或解析

### Requirement: 公告

教师 SHALL 在本班创建、编辑、发布、删除公告，字段含 title(1..120)、body Markdown(0..20000)、published_at；学生 MUST 只读本班已发布公告，未发布公告按 id MUST 返回 404。学生写 MUST 返回 403，跨班 MUST 返回 404，非法字段 MUST 返回 400；删除公告 MUST 删除未读通知引用但保留历史已读记录。

#### Scenario: 发布公告后学生可见

- **GIVEN** `teacher_a` 属于 A 班
- **WHEN** 创建公告 N1 并发布，随后 `student_a1` 调用 `GET /api/announcements`
- **THEN** 创建返回 201，发布返回 200
- **AND** 学生列表出现 N1，详情返回 Markdown 正文和 published_at

#### Scenario: 草稿公告对学生 404

- **GIVEN** A 班公告 N1 仍为 draft
- **WHEN** 学生调用 `GET /api/announcements/N1`
- **THEN** 响应为 404
- **AND** 响应不含标题或正文，列表也不出现 N1

#### Scenario: 学生写公告被拒

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `POST /api/announcements`、`PATCH` 或 `DELETE`
- **THEN** 每个响应都是 403 `forbidden`
- **AND** 公告行和通知都不变化

#### Scenario: 非法公告字段被拒

- **GIVEN** `teacher_a` 已登录
- **WHEN** 提交空 title、121 字符 title 或 20001 字符正文
- **THEN** 响应为 400 `invalid_request`
- **AND** 不新增或修改公告行

### Requirement: 通知与未读数

作业发布、作业批改完成、练习发布和新公告 MUST 产生通知，通知 MUST 含 class_id、user_id、type、object_id、created_at、read_at。`GET /api/notifications` SHALL 只返回本人通知并按时间倒序；`GET /api/notifications/unread-count` MUST 返回本人未读数；标记已读 MUST 幂等；跨用户/跨班通知 MUST 返回 404；非法分页 MUST 返回 400。

#### Scenario: 四类事件产生通知

- **GIVEN** A 班有已发布作业、已批改提交、已发布练习和新公告
- **WHEN** 系统处理这四类事件，随后 `student_a1` 调用 `GET /api/notifications`
- **THEN** 列表含 assignment、grade、quiz、announcement 四类通知，按时间倒序
- **AND** 每条通知含 class_id、object_id、created_at 和 read_at

#### Scenario: 未读数只统计本人

- **GIVEN** `student_a1` 有 3 条未读通知，`student_a2` 有 5 条未读通知
- **WHEN** A1 调用 `GET /api/notifications/unread-count`
- **THEN** 响应返回 3
- **AND** 不包含 A2 的通知数量或标题

#### Scenario: 标记已读幂等

- **GIVEN** A1 有一条未读通知 N1
- **WHEN** 连续两次调用 `POST /api/notifications/N1/read`
- **THEN** 两次响应都是 200，read_at 已设置
- **AND** 未读数只减少一次，通知行不重复

#### Scenario: 他人通知 404

- **GIVEN** A1 与 A2 同班，N2 属于 A2
- **WHEN** A1 调用 `POST /api/notifications/N2/read` 或请求其详情
- **THEN** 响应为 404，与不存在 id 相同
- **AND** N2 的 read_at 和 A2 的未读数不变

### Requirement: 截止提醒幂等

系统 SHALL 对每份已发布且 allow_late=false 的作业，在截止前 REMINDER_MINUTES 分钟为未提交学生各生成一次通知；同一 user/assignment/deadline MUST 有唯一 dedupe_key，重复扫描 MUST NOT 重复插入或增加未读数。已提交、已关闭、截止后或未发布作业 MUST 不提醒；数据库不可用时扫描 MUST 记录失败并在下一轮重试，MUST NOT 部分提交。

#### Scenario: 截止前生成一条提醒

- **GIVEN** A 班作业 A1 已发布、allow_late=false，`student_a1` 未提交，当前时间进入截止前 REMINDER_MINUTES
- **WHEN** 提醒扫描运行
- **THEN** A1 的 dedupe_key 只为 A1 生成一条通知
- **AND** 通知类型为 assignment_due，object_id 为 A1，未读数加一

#### Scenario: 重复扫描不重复提醒

- **GIVEN** A1 的截止提醒已经生成
- **WHEN** 同一扫描再次运行，或进程重启后继续扫描
- **THEN** `notifications` 不新增同 dedupe_key 的行
- **AND** 学生未读数保持一次增量

#### Scenario: 已提交与不满足条件不提醒

- **GIVEN** A1 的 `student_a1` 已提交，`student_a2` 未提交，另有 closed 作业 A2
- **WHEN** 扫描运行
- **THEN** A1 只为 A2 生成提醒，A1 不生成
- **AND** A2 和未发布作业不生成任何提醒

### Requirement: 教师学情-学生

教师 SHALL 通过 `GET /api/stats/students` 读取本班每个学生的已读材料数、作业提交数/已批改数/平均分、练习平均分和最近活跃时间；MUST 只统计本班，按 username 稳定排序并支持分页。学生 MUST 返回 403；跨班 class_id MUST 被忽略；非法分页/时间 MUST 返回 400；数据库不可用 MUST 返回 503。

#### Scenario: 学生学情聚合正确

- **GIVEN** A 班有 `student_a1` 和 `student_a2`，两人有阅读、提交、批改和作答记录
- **WHEN** `teacher_a` 调用 `GET /api/stats/students`
- **THEN** 每行含 materials_read、assignments_submitted、assignments_graded、assignment_avg、quiz_avg、last_active_at
- **AND** 只含 A 班学生，按 username 升序，数值与业务表聚合一致

#### Scenario: 学生查学情被拒

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `GET /api/stats/students`
- **THEN** 响应为 403 `forbidden`
- **AND** 不返回任何学生统计

#### Scenario: 请求班级字段被忽略

- **GIVEN** `teacher_a` 属于 A 班，B 班有学生数据
- **WHEN** 调用 `GET /api/stats/students?class_id=B班id`
- **THEN** 响应仍只含 A 班学生
- **AND** 不出现 B 班用户名或统计值

### Requirement: 教师学情-材料与题目

教师 SHALL 通过 `GET /api/stats/materials` 读取每份材料的阅读学生数与本班学生数，通过 `GET /api/stats/questions` 读取每道题的作答人数、正确率和选项分布；MUST 只统计本班未删除材料和已发布练习。学生 MUST 返回 403；跨班参数 MUST 被忽略；非法分页 MUST 返回 400；数据库不可用 MUST 返回 503。

#### Scenario: 材料阅读与题目正确率

- **GIVEN** A 班有材料 M1、已发布练习 Q1，学生有阅读和作答记录
- **WHEN** 教师调用两个统计接口
- **THEN** 材料行含 read_students 与 class_students，题目行含 attempts、correct_rate 和选项分布
- **AND** 只包含 A 班未删除材料与 Q1 的题目，数值与原始记录一致

#### Scenario: 学生查材料与题目统计被拒

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `GET /api/stats/materials` 或 `GET /api/stats/questions`
- **THEN** 两个响应都是 403 `forbidden`
- **AND** 不返回材料阅读数、题目正确率或选项分布

### Requirement: 学生本人统计

学生 SHALL 通过 `GET /api/stats/me` 读取自己的练习平均分、作答次数、错题数、未掌握数、作业提交数/平均分和已读材料数；响应 MUST 只含本人数据。教师访问 MUST 返回 403；跨用户 user_id 参数 MUST 被忽略；数据库不可用 MUST 返回 503。

#### Scenario: 学生读取本人统计

- **GIVEN** `student_a1` 有作答、错题、提交和阅读记录
- **WHEN** 调用 `GET /api/stats/me`
- **THEN** 响应含 quiz_avg、attempt_count、wrong_count、unmastered_count、assignments_submitted、assignment_avg、materials_read
- **AND** 所有数值只来自 A1 本人记录

#### Scenario: 教师访问学生统计被拒

- **GIVEN** `teacher_a` 已登录
- **WHEN** 调用 `GET /api/stats/me`
- **THEN** 响应为 403 `forbidden`
- **AND** 不返回任何学生统计

### Requirement: 首页待办

学生 `GET /api/dashboard` SHALL 返回待交作业（按 due_at 升序）、未完成练习、待复习错题、最新公告和最近阅读；教师 SHALL 返回待批改提交、索引失败材料、最近未答上问题和学情概览，学情概览 MUST 含未交作业学生和最近未登录学生。所有列表 MUST 只含本班或本人数据并限制条数；学生访问教师视图 MUST 返回 403；非法视图参数 MUST 返回 400；数据库不可用 MUST 返回 503。

#### Scenario: 学生首页返回五类待办

- **GIVEN** `student_a1` 有未交作业、未完成练习、错题、公告和阅读记录
- **WHEN** 调用 `GET /api/dashboard`
- **THEN** 响应含 pending_assignments、unfinished_quizzes、wrong_items、latest_announcements、recent_reads
- **AND** 待交作业按 due_at 升序，每个列表条数受上限约束且只含本人数据

#### Scenario: 教师首页返回教学待办

- **GIVEN** `teacher_a` 有本班待批改提交、索引失败材料、未答上问题和学生学情
- **WHEN** 调用 `GET /api/dashboard`
- **THEN** 响应含 pending_grades、failed_materials、unanswered_questions、class_overview
- **AND** 只含 A 班数据，索引失败材料带失败原因

#### Scenario: 学生访问教师视图 403

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `GET /api/dashboard?view=teacher`
- **THEN** 响应为 403 `forbidden`
- **AND** 不返回待批改提交、索引失败材料或其他学生信息

### Requirement: CSV 导出与隐私

教师 SHALL 通过 `GET /api/stats/students.csv` 导出本班学生学情，列 MUST 含 username、display_name、materials_read、assignments_submitted、assignments_graded、assignment_avg、quiz_avg、last_active_at；CSV MUST 为 UTF-8、稳定排序，并对以 `= + - @` 开头的单元格加前导单引号。学生 MUST 返回 403；跨班参数 MUST 被忽略；响应 MUST NOT 含口令哈希、token 或其他班数据；数据库不可用 MUST 返回 503。

#### Scenario: CSV 列与排序正确

- **GIVEN** A 班有两名学生且有阅读、提交、批改和作答记录
- **WHEN** `teacher_a` 调用 `GET /api/stats/students.csv`
- **THEN** 响应为 200，`Content-Type` 为 `text/csv`
- **AND** 首行是八个约定列，数据按 username 升序，每行数值与统计接口一致

#### Scenario: 公式前缀被转义

- **GIVEN** 某学生 display_name 为 `=1+1`
- **WHEN** 教师导出学生学情 CSV
- **THEN** 对应单元格以单引号开头，即 `'=1+1`
- **AND** 其他列与行数不变

#### Scenario: 学生导出被拒且无隐私泄露

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `GET /api/stats/students.csv`
- **THEN** 响应为 403 `forbidden`
- **AND** 不返回 CSV、口令哈希、token 或其他学生数据

### Requirement: 生成练习草稿导入

教师 SHALL 能调用生成练习技能获得 JSON 草稿，并通过 `POST /api/quizzes/import?dry_run=1` 预览；草稿 MUST 校验题型、选项、答案、解析和出处，逐题标记 valid/invalid 与原因，预览 MUST NOT 写库。确认导入 SHALL 创建 draft 练习和题目，invalid 行跳过；发布 SHALL 复用练习发布的题目与总分校验，发布前学生按 id MUST 返回 404。超过 100 题、未知题型、答案越界或出处跨班 MUST 返回 400；生成服务不可用 MUST 返回 503 且不创建草稿。

#### Scenario: 预览逐题校验且不写库

- **GIVEN** `teacher_a` 已登录，JSON 草稿含一道合法题、一道未知题型和一道出处跨班题
- **WHEN** 调用 `POST /api/quizzes/import?dry_run=1`
- **THEN** 响应为 200，三题分别标记 valid、invalid、invalid 并给出原因
- **AND** `quizzes`、`quiz_questions` 不新增行

#### Scenario: 确认导入只创建有效题

- **GIVEN** 同一草稿已预览，包含 2 道合法题和 1 道非法题
- **WHEN** 调用 `POST /api/quizzes/import?dry_run=0`
- **THEN** 响应为 200，创建一个 draft 练习和 2 道题
- **AND** 非法题被跳过并逐题返回原因，总分只累计有效题

#### Scenario: 超量或非法草稿被拒

- **GIVEN** 教师已登录
- **WHEN** 导入 101 道题、未知题型、答案索引越界或出处跨班
- **THEN** 响应为 400 `invalid_request`
- **AND** 不创建练习或题目，不返回部分成功

#### Scenario: 生成服务不可用

- **GIVEN** 生成练习技能依赖的模型网关不可达
- **WHEN** 教师请求生成练习草稿
- **THEN** 响应为 503 `unavailable`
- **AND** 不创建 draft 练习或题目，不返回伪造草稿
