# teacher-grade-override delta draft

## ADDED Requirements

### Requirement: override整改合同
系统 SHALL 遵守本组边界：扩展grading.Result及数据库新追加迁移：score_source=model/teacher、revision正整数；不改既有submission version语义。拟PATCH /api/submissions/{id}/grade-result接收submission_version、base_revision、score（0..100）。事务锁定本班提交/结果，人工更新递增revision；worker结果提交同事务检查score_source，teacher则保留结果并完成任务。SQL只在grading/worker，不进httpapi。

#### Scenario: 迟到模型保留人工
- **GIVEN** A班提交版本1，模型任务running且教师已将分数改为88，revision=2
- **WHEN** 释放迟到模型结果score=10
- **THEN** grade_results仍1行、score=88、score_source=teacher、revision=2；任务succeeded，审计区分模型未覆盖

#### Scenario: 并发人工冲突
- **GIVEN** 同班两教师读取同一revision=1
- **WHEN** 并发PATCH该版本分数88与90，均带base_revision=1
- **THEN** 恰1请求200、1请求409 version_conflict，revision=2，最终分数等于成功请求

#### Scenario: 学生无权改分
- **GIVEN** A班学生拥有自己的提交
- **WHEN** 学生PATCH /api/submissions/{id}/grade-result分数88
- **THEN** 403 forbidden，结果与revision不变，审计denied

#### Scenario: 非法分数
- **GIVEN** A班教师持有本班提交
- **WHEN** PATCH score=101或-1
- **THEN** 400 invalid_request，结果不变

#### Scenario: 不存在或跨班
- **GIVEN** A班教师与B班提交存在
- **WHEN** 教师PATCH B班或不存在提交ID
- **THEN** 同形404，零新增结果

#### Scenario: 数据库失败回滚
- **GIVEN** 事务已更新结果但提交前注入数据库错误
- **WHEN** 教师合法改分
- **THEN** 503 unavailable，score/revision/成功审计均无部分提交


### Requirement: 空结果与模型先到的人工优先
系统 SHALL 对同版本使用submission行锁和revision比较；无结果revision为0，人工可先创建teacher结果revision=1，模型任务关联允许NULL。worker与教师按同一锁顺序提交；教师成功分数为最终分数。

#### Scenario: 人工先建结果
- **GIVEN** A班版本1无结果、模型任务running、教师base_revision=0
- **WHEN** 教师PATCH score=88后模型10返回
- **THEN** PATCH为200，结果仅1行score=88/source=teacher/revision=1；任务succeeded，反馈保持人工版本，审计含model_discarded

#### Scenario: 模型先提交
- **GIVEN** 模型先写入版本1结果10/source=model/revision=1
- **WHEN** 教师以base_revision=1改为88
- **THEN** 200，最终结果88/source=teacher/revision=2，模型重复投递不变更结果及revision

#### Scenario: 指定错误版本
- **GIVEN** A班教师持有版本1与revision=1
- **WHEN** 教师PATCH submission_version=2但该提交版本为1
- **THEN** 409 version_conflict，结果/任务/outbox不变
