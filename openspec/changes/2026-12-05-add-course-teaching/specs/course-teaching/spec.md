# course-teaching Specification

## Purpose

规定课程单元、条目编排、发布与学习路径，作业创建、提交、人工批改和成绩导出，并固定其与既有提交版本及 async-grading 202 入队合同的兼容边界。

## ADDED Requirements

### Requirement: 课程单元 CRUD

教师 SHALL 在本班创建、读取、修改和删除课程单元，字段含 title(1..120)、description(0..2000) 和 position(0..999)；删除 MUST 只删除单元与条目，不删除被引用的材料、练习或作业。学生写操作 MUST 返回 403，跨班或不存在单元 MUST 返回同形 404，非法字段 MUST 返回 400，数据库不可用 MUST 返回 503。

#### Scenario: 教师创建并读取单元

- **GIVEN** `teacher_a` 已登录且属于 A 班
- **WHEN** 调用 `POST /api/units`，body 含 title=第一单元 函数、description 和 position=0，随后调用 `GET /api/units/{id}`
- **THEN** 创建返回 201，响应含 id、title、description、position、status=draft
- **AND** 详情返回同一字段，`class_id` 为 A 班，响应不含其他班单元

#### Scenario: 非法单元字段被拒

- **GIVEN** `teacher_a` 已登录
- **WHEN** 提交空 title、121 字符 title、2001 字符 description 或 position=1000
- **THEN** 每个响应都是 400 `invalid_request`
- **AND** 不新增或修改 `handouts` 行

#### Scenario: 学生写单元被拒

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `POST /api/units`、`PATCH /api/units/{id}` 或 `DELETE /api/units/{id}`
- **THEN** 每个响应都是 403 `forbidden`
- **AND** 单元行、条目行和引用资源都不变化

#### Scenario: 跨班与不存在单元同形 404

- **GIVEN** `teacher_a` 属于 A 班，B 班存在单元 U2
- **WHEN** `teacher_a` 读取、修改或删除 U2，以及 id 为 999999 的单元
- **THEN** 每个响应都是 404，响应体和 `Content-Type` 相同
- **AND** 响应不含 B 班标题、说明或条目

### Requirement: 单元条目编排与顺序

教师 SHALL 通过 `PUT /api/units/{id}/items` 原子替换条目列表；每条 MUST 为 material、quiz 或 assignment，引用 MUST 同班且未删除，同一类型同一引用 MUST 最多出现一次，position MUST 为从 0 开始的连续整数。重复条目、非法类型或非连续顺序 MUST 返回 400；跨班引用或单元 MUST 返回 404；学生 MUST 返回 403。

#### Scenario: 编排三类条目并按顺序读取

- **GIVEN** A 班单元 U1 存在，A 班有材料 M1、练习 Q1 和作业 A1
- **WHEN** 教师调用 `PUT /api/units/U1/items`，依次提交 material M1、quiz Q1、assignment A1，position 为 0、1、2
- **THEN** 响应为 200，条目按 0、1、2 返回
- **AND** 再次 `GET /api/units/U1` 时顺序与请求一致，三类引用都可解析

#### Scenario: 重复条目或非法类型被拒

- **GIVEN** 教师已登录且 U1 存在
- **WHEN** 提交同一 material 两次、type=video、position 从 1 开始或 position 跳号
- **THEN** 每个响应都是 400 `invalid_request`
- **AND** 原有条目列表完全不变

#### Scenario: 跨班引用与跨班单元 404

- **GIVEN** `teacher_a` 属于 A 班，B 班有材料 M2，A 班有单元 U1
- **WHEN** 教师把 M2 编入 U1，或对 B 班单元 U2 提交条目
- **THEN** 两个响应都是 404，响应体与不存在资源相同
- **AND** 不新增 `handout_items` 行，不泄露 B 班材料标题

#### Scenario: 学生编排条目被拒

- **GIVEN** `student_a1` 已登录且 A 班单元 U1 存在
- **WHEN** 调用 `PUT /api/units/U1/items`
- **THEN** 响应为 403 `forbidden`
- **AND** 条目列表和顺序都不变化

### Requirement: 单元发布与定时发布

单元 SHALL 有 draft、scheduled、published 状态。教师 SHALL 立即发布或设置未来 publish_at 定时发布；只有 published 且 publish_at 已到的单元 MUST 出现在本班学生列表和详情，其他状态按 id 访问 MUST 返回 404。非法状态迁移、过去时间或空 publish_at MUST 返回 400，学生发布 MUST 返回 403。

#### Scenario: 立即发布后学生可见

- **GIVEN** A 班单元 U1 为 draft，包含已发布材料 M1
- **WHEN** 教师调用 `POST /api/units/U1/publish`，随后 `student_a1` 调用 `GET /api/units`
- **THEN** 发布返回 200，U1 状态为 published
- **AND** 学生列表出现 U1，详情返回条目和完成度字段

#### Scenario: 定时未到学生不可见

- **GIVEN** A 班单元 U1 设置 publish_at 为未来时间
- **WHEN** 学生调用 `GET /api/units` 和 `GET /api/units/U1`
- **THEN** 列表不出现 U1，详情返回 404
- **AND** 教师仍能看到 U1 状态为 scheduled

#### Scenario: 过去时间与空时间被拒

- **GIVEN** 教师已登录且 U1 为 draft
- **WHEN** 发布时提交早于当前时间的 publish_at，或 status=scheduled 但 publish_at 为空
- **THEN** 响应为 400 `invalid_request`
- **AND** U1 状态仍为 draft，publish_at 为空

#### Scenario: 学生发布单元被拒

- **GIVEN** `student_a1` 已登录且 A 班单元 U1 为 draft
- **WHEN** 调用 `POST /api/units/U1/publish`
- **THEN** 响应为 403 `forbidden`
- **AND** U1 状态、publish_at 和条目都不变化

### Requirement: 学生学习路径与完成度

学生 SHALL 通过 `GET /api/units` 只看到本班已发布且发布时间的单元，按 position 排序；每个单元 MUST 返回材料已读数/总数、练习是否完成、作业是否提交和 0..100 完成度。完成度 MUST 按材料 40%、练习 30%、作业 30% 加权并四舍五入。未发布或跨班单元 MUST 返回同形 404。

#### Scenario: 学习路径只含已发布单元

- **GIVEN** A 班有已发布 U1、定时未到 U2 和 draft U3
- **WHEN** `student_a1` 调用 `GET /api/units`
- **THEN** 响应只含 U1，按 position 升序
- **AND** 响应不含 U2、U3 的标题或条目

#### Scenario: 完成度按固定权重计算

- **GIVEN** U1 含 4 份材料、1 个练习和 1 份作业，学生已读 2 份材料、已完成练习、未提交作业
- **WHEN** `student_a1` 调用 `GET /api/units/U1`
- **THEN** 返回 materials_read=2、materials_total=4、quiz_done=true、assignment_submitted=false
- **AND** completion 为 50，计算公式为 `round(40*2/4 + 30 + 0)`

#### Scenario: 跨班与不存在单元 404

- **GIVEN** `student_a1` 属于 A 班，B 班有已发布单元 U2
- **WHEN** 学生请求 `GET /api/units/U2` 和 id 为 999999 的单元
- **THEN** 两个响应都是 404，响应体与不存在 id 相同
- **AND** 响应不含 B 班标题、材料或完成度

### Requirement: 单元范围提问

`POST /api/units/{id}/ask` SHALL 只检索该单元 entries 中 type=material 且未删除的本班材料，回答 MUST 复用知识库检索与引用合同。没有单元内依据时 MUST 返回 200、空 citations 和固定文案，MUST NOT 使用单元外材料。空问题 MUST 返回 400，未发布/跨班/不存在单元 MUST 返回同形 404，检索依赖不可用 MUST 返回 503。

#### Scenario: 只使用单元内材料

- **GIVEN** A 班单元 U1 只含材料 M1，同班另有材料 M2 含词「单调递增」，M1 不含该词
- **WHEN** `student_a1` 对 U1 提问「什么是单调递增」
- **THEN** 响应为 200，citations 为空，正文为「资料中未找到相关内容」
- **AND** 响应不含 M2 的标题、摘录或引用

#### Scenario: 单元内正常回答带引用

- **GIVEN** U1 的材料 M1 含「函数单调性」且已索引
- **WHEN** 学生对 U1 提问该词
- **THEN** 响应为 200，citations 至少一条且只指向 M1
- **AND** 引用的材料 id、版本和原文区间可打开 U1 内材料详情

#### Scenario: 空问题被拒

- **GIVEN** A 班已发布单元 U1 存在
- **WHEN** 学生提交空白或只含空白的问题
- **THEN** 响应为 400 `invalid_request`
- **AND** 不调用嵌入服务，不返回 citations

#### Scenario: 未发布与跨班单元 404

- **GIVEN** A 班有 draft 单元 U1，B 班有已发布单元 U2
- **WHEN** `student_a1` 分别向 U1、U2 和 id 999999 提问
- **THEN** 三个响应都是 404，响应体和 `Content-Type` 相同
- **AND** 响应不含单元标题、条目或材料内容

#### Scenario: 检索依赖不可用

- **GIVEN** 单元 U1 已发布，Qdrant 已停止
- **WHEN** 学生以 hybrid 模式对 U1 提问
- **THEN** 响应为 503 `unavailable`
- **AND** 不返回伪造的 citations 或答案，单元与材料不变

### Requirement: 作业创建与编辑

教师 SHALL 在本班创建和编辑作业，字段含 title(1..120)、instructions Markdown(0..20000)、material_ids、due_at 和 allow_late；关联材料 MUST 同班且未删除。学生写操作 MUST 返回 403，跨班/不存在作业 MUST 返回 404，非法字段或跨班材料 MUST 返回 400，数据库不可用 MUST 返回 503。已产生提交的作业 MUST NOT 删除。

#### Scenario: 教师创建作业

- **GIVEN** `teacher_a` 属于 A 班，A 班有材料 M1
- **WHEN** 调用 `POST /api/assignments`，提交 title、Markdown 说明、material_ids=[M1]、未来 due_at 和 allow_late=true
- **THEN** 创建返回 201，响应含 id、title、instructions、due_at、allow_late、status=draft
- **AND** 关联表只有 A 班 M1 一行，作业属于 A 班

#### Scenario: 非法字段与跨班材料被拒

- **GIVEN** `teacher_a` 已登录，B 班有材料 M2
- **WHEN** 提交空 title、20001 字符说明、过去 due_at，或 material_ids=[M2]
- **THEN** 每个响应都是 400 `invalid_request`
- **AND** 不新增作业或作业材料关联，不泄露 M2 标题

#### Scenario: 学生写作业被拒

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `POST /api/assignments`、`PATCH /api/assignments/{id}` 或 `DELETE /api/assignments/{id}`
- **THEN** 每个响应都是 403 `forbidden`
- **AND** 作业与关联材料都不变化

#### Scenario: 有提交的作业不能删除

- **GIVEN** A 班作业 A1 已有 `student_a1` 的 version 1 提交
- **WHEN** 教师调用 `DELETE /api/assignments/A1`
- **THEN** 响应为 400 `invalid_request`
- **AND** 作业、提交和版本记录都保留

### Requirement: 作业发布与可见性

作业 SHALL 有 draft、scheduled、published、closed 状态。教师 SHALL 立即发布或设置未来 publish_at；学生列表与详情 MUST 只含本班已发布且发布时间已到的作业，其他状态 MUST 返回 404。重复发布 MUST 幂等，返回同一状态且不重复产生发布事件。学生调用发布 MUST 返回 403，非法时间 MUST 返回 400。

#### Scenario: 发布后学生可见

- **GIVEN** A 班作业 A1 为 draft，due_at 在未来
- **WHEN** 教师发布 A1，随后 `student_a1` 调用 `GET /api/assignments` 和 `GET /api/assignments/A1`
- **THEN** 发布返回 200，状态为 published
- **AND** 学生列表出现 A1，详情返回说明、关联材料、due_at 和 allow_late

#### Scenario: 定时未到学生不可见

- **GIVEN** A 班作业 A1 设置未来 publish_at
- **WHEN** 学生调用列表和详情
- **THEN** 列表不出现 A1，详情返回 404
- **AND** 教师仍能看到 A1 和其定时状态

#### Scenario: 重复发布幂等

- **GIVEN** A1 已经 published
- **WHEN** 教师再次调用发布接口
- **THEN** 响应为 200，状态仍为 published
- **AND** 同一作业的发布通知只有一条，不新增第二条发布事件或通知

#### Scenario: 学生发布与非法时间被拒

- **GIVEN** `student_a1` 已登录，A 班 draft 作业 A1 存在
- **WHEN** 学生调用发布接口，或教师用早于当前时间的 publish_at 发布
- **THEN** 学生响应为 403 `forbidden`，教师响应为 400 `invalid_request`
- **AND** A1 状态和 publish_at 都不变化

### Requirement: 学生提交与重提

本班学生 SHALL 复用 `POST /api/assignments/{id}/submissions` 提交 1 至 20000 字符文本，或通过 `POST /api/assignments/{id}/submissions/file` 提交一个 `.txt/.md/.pdf/.docx` 文件，文件不超过 MAX_UPLOAD_BYTES。截止前可重提；内容相同 MUST 复用当前 submission_id/version，内容变化 MUST 追加新 version 和新 submission_id，旧版本保留。截止后 allow_late=false MUST 返回 403，allow_late=true SHALL 接受并标记 late=true；空内容或非法文件 MUST 返回 400/413，他人或跨班作业 MUST 返回 404。

#### Scenario: 学生文本提交

- **GIVEN** `student_a1` 已登录，A 班作业 A1 已发布且允许迟交
- **WHEN** 提交 1000 字符正文
- **THEN** 响应为 201，返回 `submission_id`、version=1、status=submitted、late=false
- **AND** `submissions` 只新增一行，body 与提交内容一致，class_id 为 A 班

#### Scenario: 学生文件提交

- **GIVEN** `student_a1` 已登录，A 班作业 A1 已发布
- **WHEN** 通过 `POST /api/assignments/{id}/submissions/file` 上传一个合法的 `.pdf` 文件
- **THEN** 响应为 201，返回文件原名、字节数和 version=1
- **AND** 响应不含服务端存储路径，文件只在受保护的提交下载接口可读

#### Scenario: 内容变化追加版本

- **GIVEN** `student_a1` 已有 A1 的 version 1，内容为文本 X
- **WHEN** 提交不同内容 Y
- **THEN** 响应返回新的 `submission_id`、version=2，旧 version 1 仍保留
- **AND** `submissions` 新增一行，`(assignment_id, student_id, version)` 唯一约束保持

#### Scenario: 相同内容复用版本

- **GIVEN** `student_a1` 已有 A1 的 version 1，内容为 X
- **WHEN** 再次提交完全相同的 X
- **THEN** 响应为 200，返回同一 `submission_id` 和 version=1
- **AND** 不新增 version 2，不新增 grade_task 或 outbox

#### Scenario: 截止后迟交被拒

- **GIVEN** A1 的 due_at 已过且 allow_late=false
- **WHEN** `student_a1` 提交新内容
- **THEN** 响应为 403 `late_submission_forbidden`
- **AND** 不新增提交或版本，旧提交保留

#### Scenario: 空内容与非法文件被拒

- **GIVEN** A1 已发布且截止前
- **WHEN** 提交空正文、仅空白正文、`.exe` 文件或超过 MAX_UPLOAD_BYTES 的文件
- **THEN** 空内容与非法扩展名返回 400，超限文件返回 413
- **AND** 不新增 submission、文件或 grade_task

#### Scenario: 他人与跨班作业 404

- **GIVEN** `student_a1` 已登录，`student_a2` 和 B 班各有已发布作业
- **WHEN** A1 向 A2 的作业提交，或向 B 班作业提交
- **THEN** 两个响应都是 404，与不存在作业 id 相同
- **AND** 不新增 submission 或文件，响应不含对方标题

### Requirement: 教师提交列表与详情

本班教师 SHALL 读取该作业全部学生的当前版本提交列表与单份详情，字段含学生、version、提交时间、late、status；同班学生 MUST 只能读取自己的提交。文件提交 SHALL 通过受保护的下载接口返回，MUST NOT 暴露存储路径。列表 MUST 只含本班；跨班、其他学生或不存在 id MUST 返回同形 404；未发布作业的提交对教师可见但学生不可访问；数据库不可用 MUST 返回 503。

#### Scenario: 教师看到全部学生提交

- **GIVEN** A 班作业 A1 有 `student_a1` 和 `student_a2` 的提交
- **WHEN** `teacher_a` 调用 `GET /api/assignments/A1/submissions`
- **THEN** 响应为 200，列表含两名学生及其 version、时间、late、status
- **AND** 每个学生只返回当前最高 version，旧版本不在列表重复出现

#### Scenario: 文件提交下载鉴权

- **GIVEN** A 班提交 S1 为 `student_a1` 的 `.pdf` 文件提交，A2 与 B 班教师也存在
- **WHEN** A1 和 `teacher_a` 请求 `GET /api/submissions/S1/file`，A2 与 B 班教师请求同一路径
- **THEN** A1 与 `teacher_a` 返回 200，`Content-Disposition` 为 attachment
- **AND** 响应不含 storage_name 或磁盘路径；A2 与 B 班教师返回同形 404

#### Scenario: 学生只能读取自己的提交

- **GIVEN** A1 有 A1 和 A2 两名学生的提交
- **WHEN** `student_a1` 调用自己的提交详情，再请求 `student_a2` 的 submission_id
- **THEN** 自己的详情返回 200
- **AND** 请求 A2 的提交返回 404，与不存在 id 相同，不含 A2 正文

#### Scenario: 跨班作业与不存在作业 404

- **GIVEN** `teacher_a` 属于 A 班，B 班作业 A2 存在
- **WHEN** 教师请求 A2 的提交列表，或 id 为 999999 的作业
- **THEN** 两个响应都是 404，响应体与不存在 id 相同
- **AND** 响应不含 B 班学生、正文或分数

#### Scenario: 数据库不可用

- **GIVEN** MySQL 已停止
- **WHEN** 教师请求本班作业提交列表
- **THEN** 响应为 503 `unavailable`
- **AND** 不返回缓存或伪造的提交数据

### Requirement: 人工批改与 revision CAS

教师 SHALL 通过 `PATCH /api/submissions/{id}/grade-result` 写 score(0..100 整数)、feedback(1..2000) 与 base_revision；服务端 MUST 在同一事务锁 submission 与同版本结果，revision 匹配才更新并把 revision 加一，score_source=teacher。过期 base_revision MUST 返回 409 `version_conflict` 与当前 revision；非法分数/评语 MUST 返回 400；学生 MUST 返回 403；跨班/不存在 MUST 返回 404；数据库失败 MUST 返回 503 且无部分写入。

#### Scenario: 首次人工批改成功

- **GIVEN** A 班提交 S1 的 version 1 没有结果，当前 revision=0
- **WHEN** `teacher_a` 调用 `PATCH /api/submissions/S1/grade-result`，提交 base_revision=0、score=88、feedback=步骤清楚
- **THEN** 响应为 200，返回 score=88、score_source=teacher、revision=1
- **AND** 同版本结果只有一行；若该版本已有模型任务，任务状态推进为 succeeded 但不覆盖人工分数

#### Scenario: 并发批改只有一个成功

- **GIVEN** 同一提交 version 1 当前 revision=1，两名教师都读到 revision=1
- **WHEN** 两人并发提交 base_revision=1、分数分别为 88 和 90
- **THEN** 恰好一个响应为 200，另一个为 409 `version_conflict`
- **AND** 最终分数等于成功请求，revision=2，失败请求不写入

#### Scenario: 学生改分被拒

- **GIVEN** `student_a1` 拥有自己的提交 S1
- **WHEN** 学生调用 `PATCH /api/submissions/S1/grade-result` 提交 score=100
- **THEN** 响应为 403 `forbidden`
- **AND** 结果、revision 和任务状态都不变化

#### Scenario: 跨班与不存在提交 404

- **GIVEN** `teacher_a` 属于 A 班，B 班提交 S2 存在
- **WHEN** 教师批改 S2，或 id 为 999999 的提交
- **THEN** 两个响应都是 404，响应体与不存在 id 相同
- **AND** 不新增或修改任何结果行

#### Scenario: 数据库失败无部分写入

- **GIVEN** 教师持有合法提交并提交合法分数，数据库在更新结果后、事务提交前失败
- **WHEN** 调用批改接口
- **THEN** 响应为 503 `unavailable`
- **AND** score、revision、成功审计都没有部分提交，任务状态保持原值

### Requirement: 成绩 CSV 导出

教师 SHALL 通过 `GET /api/assignments/{id}/grades.csv` 导出本班该作业成绩，列 MUST 含 student_id、username、display_name、version、score、score_source、feedback、graded_at、late；CSV MUST 为 UTF-8、按 username 稳定排序，并对以 `= + - @` 开头的单元格加前导单引号。学生 MUST 返回 403；跨班/不存在作业 MUST 返回 404；数据库不可用 MUST 返回 503。

#### Scenario: 导出成绩列与排序

- **GIVEN** A 班作业 A1 有 `student_a2` 和 `student_a1` 的已批改提交
- **WHEN** `teacher_a` 调用 `GET /api/assignments/A1/grades.csv`
- **THEN** 响应为 200，`Content-Type` 为 `text/csv`
- **AND** 首行是九个约定列，数据按 username 升序
- **AND** 每行含对应分数、评语、来源、批改时间和迟交标记

#### Scenario: 学生导出被拒

- **GIVEN** `student_a1` 已登录且 A1 存在
- **WHEN** 调用 `GET /api/assignments/A1/grades.csv`
- **THEN** 响应为 403 `forbidden`
- **AND** 不返回 CSV 或任何学生成绩

#### Scenario: 公式前缀被转义

- **GIVEN** 某学生 display_name 为 `=SUM(1,1)`，已批改
- **WHEN** 教师导出成绩 CSV
- **THEN** 对应单元格以单引号开头，即 `'=SUM(1,1)`
- **AND** 其他列内容和行数不变

### Requirement: 与 async-grading 入队合同兼容

课程作业提交 MUST 复用 async-grading 的 `POST /api/submissions/{id}/grade` 202 契约：仅提交本人可入队，响应 MUST 含 task_id、status、status_url 且不含分数；同一 submission/version 重复请求 MUST 复用同一 task_id 和唯一 outbox 行；事务失败 MUST 无 submission/task/outbox 残留；教师 MUST NOT 替学生入队并返回 403，其他学生 MUST 返回同形 404。

#### Scenario: 学生入队返回 202

- **GIVEN** `student_a1` 有 A 班作业的 version 1 提交
- **WHEN** 调用 `POST /api/submissions/{id}/grade`
- **THEN** 响应为 202，含 task_id、status=pending、status_url
- **AND** 响应不含 score、feedback 或模型输出

#### Scenario: 重复入队幂等

- **GIVEN** 同一提交 version 已有 pending 任务
- **WHEN** 再次调用批改入队
- **THEN** 返回同一 task_id 和 pending 状态
- **AND** `grade_tasks` 与 `outbox_messages` 各只有一行

#### Scenario: 教师不能替学生入队

- **GIVEN** `teacher_a` 已登录且有本班学生提交
- **WHEN** 教师调用 `POST /api/submissions/{id}/grade`
- **THEN** 响应为 403 `forbidden`
- **AND** 不新增 task、outbox 或 result

#### Scenario: 其他学生入队被拒

- **GIVEN** `student_a1` 与 `student_a2` 同班，A2 有提交 S2
- **WHEN** A1 调用 `POST /api/submissions/S2/grade`
- **THEN** 响应为 404，与不存在 submission id 相同
- **AND** 不新增 task、outbox 或 result，不返回 S2 正文

#### Scenario: 事务失败无孤儿记录

- **GIVEN** 合法提交可入队，数据库在写 outbox 时失败
- **WHEN** 调用批改入队
- **THEN** 响应为 503 `unavailable`
- **AND** submission 版本、grade_task 和 outbox 都没有新增行
