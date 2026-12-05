# 任务

## 0. 基线与合同

- [ ] 0.1 阅读 `async-grading`、`auth-upload`、`knowledge-retrieval` 和 `teacher-grade-override` 的现行合同，确认 course-teaching 不修改长期 spec。verify: `openspec validate 2026-12-05-add-course-teaching --strict` 退出 0，长期 spec 无改动。
- [ ] 0.2 在 `CHANGE_RULES` 登记 `course-teaching`、锚点 `202/task_id/outbox/409/503` 与 `min_tasks=8`，由共享文件维护者在主线程完成。verify: `python3 scripts/spec_check.py` 输出包含 `course-teaching` 且数量与 Capability–Scenario Map 一致。
- [ ] 0.3 固化单元、条目、作业、提交、人工批改的请求/响应字段与错误码，先写 handler 层接口测试骨架。verify: `go test ./internal/httpapi/...` 覆盖所有路径注册与 404 默认拒绝。

## 1. 单元与学习路径

- [ ] 1.1 执行 additive 迁移：新增 `handout_items`、`assignment_materials`，追加 `handouts`、`assignments`、`submissions`、`grade_results` 列并回填。verify: 空库与已有库各执行一次迁移，旧 `handouts`/`assignments`/`submissions` 仍可读取。
- [ ] 1.2 实现单元 CRUD、班级/角色校验和删除只删编排。verify: `go test ./internal/teaching/...` 覆盖 400、学生 403、跨班 404、503。
- [ ] 1.3 实现 `PUT /api/units/{id}/items` 原子替换、类型/重复/连续 position 校验。verify: 单元详情顺序与请求一致，失败时原条目不变。
- [ ] 1.4 实现立即发布与定时发布，读时按 `publish_at <= now` 判定可见。verify: 定时未到的学生列表不含该单元，按 id 返回同形 404。
- [ ] 1.5 实现 `/api/units` 学习路径与 40/30/30 完成度聚合。verify: 2/4 材料、练习完成、作业未交的单元 completion=50。

## 2. 单元提问

- [ ] 2.1 实现 `POST /api/units/{id}/ask`，把单元内未删除材料 id 集合下推到检索层。verify: 同班单元外材料的独有词不产生 citation，单元内词可返回引用。
- [ ] 2.2 实现空问题 400、未发布/跨班 404 和 Qdrant 不可用 503。verify: 三类失败均无伪造 citations，材料与单元不变。

## 3. 作业与提交

- [ ] 3.1 实现作业 CRUD、关联材料同班校验和有提交作业禁止删除。verify: 跨班材料 400、学生 403、有提交删除 400。
- [ ] 3.2 实现作业发布/定时发布与重复发布幂等，发布事件只写一次。verify: 重复发布返回同一状态和同一事件 id，学生列表只在可见时出现。
- [ ] 3.3 实现文本提交与文件提交，校验扩展名、大小和文件头，文件走受保护下载。verify: 空内容 400、`.exe` 400、超限 413，响应不含存储路径。
- [ ] 3.4 实现相同内容复用当前版本、内容变化追加 version+1 和新 submission_id。verify: `submissions` 行数、旧版本保留和唯一约束断言通过。
- [ ] 3.5 实现截止后迟交策略、`late=true` 标记和他人/跨班 404。verify: allow_late=false 返回 403 且无新行，allow_late=true 标记 late。

## 4. 教师查看与批改

- [ ] 4.1 实现教师提交列表/详情只返回本班当前版本，学生只能读自己的提交。verify: 同班他人提交与不存在 id 同形 404，不泄露正文。
- [ ] 4.2 实现 `PATCH /api/submissions/{id}/grade-result` 的 submission/结果双锁与 revision CAS。verify: base_revision=0 创建 revision=1，过期 base_revision 返回 409 和当前 revision。
- [ ] 4.3 实现人工分数优先：worker 看到 `score_source=teacher` 只推进任务，不覆盖 score、feedback 和 revision。verify: 迟到模型结果不改变人工分数，重复投递不递增 revision。
- [ ] 4.4 实现成绩 CSV 九列、稳定排序、UTF-8 和公式前缀转义。verify: `=SUM(1,1)` 输出为 `'=SUM(1,1)`，学生 403、跨班 404。

## 5. async-grading 兼容与验收

- [ ] 5.1 保持 `POST /api/submissions/{id}/grade` 202/task_id/status_url/outbox 合同，教师 403，其他学生同形 404。verify: 重复入队同一 task_id，`grade_tasks` 与 `outbox_messages` 各一行。
- [ ] 5.2 覆盖入队事务失败 503，断言 submission 版本、task、outbox 无孤儿记录。verify: 注入 outbox 写失败后三张表行数不变。
- [ ] 5.3 将 53 个场景转为 `apitest/cases/course-teaching/` 用例并接入 `make check`。verify: 每条场景有 HTTP 状态、数据库副作用和隔离断言。
- [ ] 5.4 归档迁移、并发 CAS、文件提交和 CSV 的原始证据。verify: `make check`、`make check-security` 和 `openspec validate --strict` 退出 0。

## 完成定义

12 条 Requirement 的 53 个 Scenario 全部通过；单元/作业/提交的跨班、他人、未发布路径均返回同形 404，学生写与迟交返回 403，字段/版本/事务错误返回 400/409/503；提交版本只追加不覆盖，人工分数与 202 入队链路互不覆盖；`make check`、`make check-security` 和 `openspec validate --strict` 退出 0。
