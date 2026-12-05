# 任务

## 0. 基线与答案边界

- [ ] 0.1 确认 `auth-upload`、`knowledge-retrieval`、`async-grading` 的现行合同，登记 practice-insights 不修改长期 spec。verify: `openspec validate 2026-12-05-add-practice-insights --strict` 退出 0，长期 spec 无改动。
- [ ] 0.2 在 `CHANGE_RULES` 登记 `practice-insights`、锚点 `400/403/404/503` 与 `min_tasks=8`，由共享文件维护者在主线程完成。verify: `python3 scripts/spec_check.py` 输出包含 `practice-insights` 且数量与 Capability–Scenario Map 一致。
- [ ] 0.3 固化学生题目 DTO 白名单，禁止序列化 answer、explanation、source_text。verify: 单元测试断言学生题目响应不含这三个字段。

## 1. 练习与题目

- [ ] 1.1 执行 additive 迁移，创建 `quizzes`、`quiz_questions`、`quiz_attempts`、`wrong_items`、`announcements`、`notifications` 六张表与索引。verify: 空库与已有库各执行一次迁移，重复执行不报错。
- [ ] 1.2 实现练习 CRUD、draft/published 状态和发布校验。verify: 学生写 403、draft 404、非法字段 400、发布 0 题 400。
- [ ] 1.3 实现四种题型题目 CRUD、选项/答案/出处校验和发布后不可变。verify: `go test ./internal/teaching/...` 覆盖 single、multiple、true_false、fill 与跨班出处。
- [ ] 1.4 实现学生题目读取只返回题干、选项、分值和题型。verify: 提交前响应不含答案、解析和出处正文。

## 2. 作答、判分与错题

- [ ] 2.1 实现 `POST /api/quizzes/{id}/attempts` 服务端判分、逐题 detail、幂等键和总分。verify: 相同幂等键复用 attempt，错误答案不新增 attempt。
- [ ] 2.2 实现提交后返回正确答案、解析和可打开出处链接。verify: 提交响应字段与题目出处版本、区间一致。
- [ ] 2.3 实现 `wrong_items` 自动收录、wrong_count、correct_streak 和连续两次掌握。verify: 两次正确后 mastered_at 非空并移出默认列表，再次答错恢复。
- [ ] 2.4 实现错题本人隔离、教师端接口 403、他人/跨班 404 和非法状态 400。verify: 三类隔离断言与不存在 id 同形。

## 3. 公告、通知与提醒

- [ ] 3.1 实现公告 CRUD、发布/草稿可见性和删除时清理未读通知引用。verify: draft 学生 404、学生写 403、已读历史保留。
- [ ] 3.2 实现四类事件通知扇出、通知列表、未读数和已读幂等。verify: 四类事件各产生一条通知，标记已读两次未读数只减一次。
- [ ] 3.3 实现截止提醒扫描器与 `dedupe_key` 唯一约束。verify: 重复扫描不新增通知，已提交/closed/未发布作业不提醒。
- [ ] 3.4 实现通知依赖数据库失败的重试与无部分提交。verify: 注入写失败后通知与未读数不变，下一轮可重试。

## 4. 学情、待办与导出

- [ ] 4.1 实现教师学生学情聚合，固定班条件、username 排序和分页。verify: 数值与业务表一致，跨班 class_id 被忽略，学生 403。
- [ ] 4.2 实现材料阅读数与题目作答数/正确率/选项分布。verify: 只统计本班未删除材料和已发布练习，学生 403。
- [ ] 4.3 实现学生本人统计和教师访问 403。verify: `GET /api/stats/me` 只含本人数据，user_id 参数被忽略。
- [ ] 4.4 实现学生/教师首页待办及学生访问教师视图 403。verify: 学生五类列表按 due_at 排序，教师四类列表只含本班。
- [ ] 4.5 实现学生学情 CSV 八列、稳定排序和公式前缀转义。verify: `=1+1` 输出 `'=1+1`，学生 403，响应无口令哈希或 token。

## 5. 生成练习与验收

- [ ] 5.1 实现生成练习草稿 JSON 校验器，逐题返回 valid/invalid 与原因。verify: 未知题型、答案越界、出处跨班均为 invalid，预览不写库。
- [ ] 5.2 实现 `dry_run=0` 只创建 valid 题的 draft 练习，超 100 题 400，生成服务不可用 503。verify: 数据库无部分练习或题目，invalid 行被跳过。
- [ ] 5.3 将 45 个场景转为 `apitest/cases/practice-insights/` 用例并接入 `make check`。verify: 每条场景有 HTTP 状态、数据库副作用和隐私断言。
- [ ] 5.4 归档答案保护、错题掌握、提醒幂等、学情和 CSV 的原始证据。verify: `make check`、`make check-security` 和 `openspec validate --strict` 退出 0。

## 完成定义

13 条 Requirement 的 45 个 Scenario 全部通过；学生题目响应在提交前不含答案、解析和出处正文，提交后返回分数与解析；连续两次答对掌握、再次答错恢复；四类通知与截止提醒幂等；教师学情与学生统计只含本班/本人数据，CSV 转义正确；`make check`、`make check-security` 和 `openspec validate --strict` 退出 0。
