# 增加课程教学

## Why

模块三需要把材料、练习和作业真正组织成可发布的课程单元，并让学生按单元看到学习路径和完成度；现有 `handouts`、`assignments`、`submissions` 只是占位表或仅支持自动批改，缺少条目编排、定时发布、单元范围提问、文件提交、教师人工评分和成绩导出。把单元、作业与提交合同独立成 `course-teaching`，可以在复用既有班级隔离和 async-grading 202 入队链路的前提下补齐教学闭环。

## What Changes

- 新增课程单元 CRUD、条目编排、立即/定时发布和未发布 404。
- 新增学生学习路径：单元卡片、材料已读数、练习完成、作业提交和固定权重完成度。
- 新增单元范围提问，检索只使用该单元内未删除材料。
- 新增作业 CRUD、发布/定时发布，字段含 Markdown 说明、关联材料、截止时间、是否允许迟交。
- 新增学生文本/文件提交与重提，严格复用 async-grading 的 submission version 追加语义。
- 新增教师提交列表/详情、分数与评语、revision CAS 人工批改、成绩 CSV。
- 保持 `POST /api/submissions/{id}/grade` 的 202/task_id/outbox/幂等合同不变，教师不能替学生入队。

## Out of Scope

- 不做在线富文本编辑器、附件预览器、批注或学生互评。
- 不做跨班共享单元、联合教学、课程模板市场或学分体系。
- 不做自动排课、日历同步、邮件/短信提醒或外部 LMS 集成。
- 不做单元级权限覆盖；单元内材料、练习和作业仍各自按发布状态和原可见性显示。
- 不做前端页面实现；本 change 只固定 HTTP、数据模型和失败语义。

## Alternatives Considered

| 方案 | 放弃原因 |
| --- | --- |
| 单元直接复制或内嵌材料、练习和作业内容 | 会产生第二份正文和答案，材料版本、练习统计与作业提交无法回溯到唯一来源 |
| 学生重提覆盖原 submission 行 | 旧分数、旧任务和旧版本会丢失，与 async-grading 的 version/task_id 幂等合同冲突 |
| 人工评分复用 `POST /api/submissions/{id}/grade` | 该路径是学生入队异步批改，教师调用会违反“教师不能替学生入队”，也无法表达 revision CAS |
| 定时发布由后台定时任务改状态 | 进程重启或漏跑会让发布时刻不可判定；读时按 publish_at 判断更简单且可测试 |

## Capabilities

### New Capabilities

- `course-teaching`：课程单元、条目编排、发布、学习路径、单元提问、作业、提交、人工批改和成绩导出。

### Modified Capabilities

- 无；本 change 不修改 `async-grading`、`auth-upload` 或 `knowledge-retrieval` 的既有 Requirement，只在 `course-teaching` 内引用其合同。

## Capability–Scenario Map

| 能力 | 范围 | 需求数 | 场景数 |
| --- | --- | --- | --- |
| `course-teaching` | 单元、路径、作业、提交、批改、导出、入队兼容 | 12 | 53 |

## Failure Path Coverage

- 400：非法单元/作业字段、重复条目、非连续 position、空问题、非法分数/评语、非法发布时间、空提交、非法文件扩展名、有提交作业删除。
- 403：学生写单元/作业/发布、学生改分、教师替学生入队、迟交且不允许迟交、学生导出成绩。
- 404：跨班或不存在单元、条目引用、作业、提交、他人提交和未发布资源，统一同形 404。
- 503：数据库、Qdrant 或入队事务不可用；无部分 submission/task/outbox 或结果写入。
- 409：人工批改 base_revision 过期，返回当前 revision。
- 413：提交文件超过 MAX_UPLOAD_BYTES。

## Success Criteria

- `openspec validate 2026-12-05-add-course-teaching --strict` 和 `spec_check.py` 的结构检查通过，Capability–Scenario Map 为 12 条需求、53 个场景。
- 学生只能看到已发布且已到发布时间的单元和作业，未发布资源按 id 访问返回同形 404。
- 内容变化重提产生新的 version 和 submission_id，旧版本、旧任务和旧结果全部保留；相同内容复用当前版本。
- 人工评分在并发 `base_revision` 下恰好一个成功、一个 409，迟到模型结果不覆盖教师分数。
- `POST /api/submissions/{id}/grade` 的 202/task_id/outbox/幂等场景逐条通过，教师和其他学生分别得到 403 与同形 404。
- 成绩 CSV 列、排序、UTF-8 和公式前缀转义可被自动化断言。
