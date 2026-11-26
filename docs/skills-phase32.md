# Phase3.2四技能接口与目录运维

依据：2026-11-24-prepare-guidance / prepare-mistakes / prepare-override / prepare-retrieval-isolation四活动change；16份合同保持99b7b4c批准版本。行为验收及真实退出码见reports/remediation-batch03/phase-3.2/，本文不替代验收记录。

## 入口与权限

网页沿用HttpOnly Cookie、CSRF；现有curl验收方式沿用Bearer。角色、用户和班级只取服务端会话，客户端身份字段不产生授权。现有教师技能配置接口的角色校验及一次性nonce规则不变。未登记方法/路径保持默认拒绝。

|接口|输入/输出|主要失败|
|---|---|---|
|POST /api/skills/guide/run|assignment_id、question；返回hints数组1..3项，每项1..500码点；仅本班已发布作业的审核目录提示|匿名401；非法问题400；跨班/不存在404；无审核目录409 context_unavailable；模型依赖503 unavailable；模型结构非法503 invalid_model_output|
|POST /api/skills/explain/run|submission_id、question；只读当前学生本人本班提交正文/版本，返回explanation 1..1000码点|匿名401；非法问题400；跨班/他人/不存在同形404；无目录409；模型失败或输出非法503|
|GET /api/submissions/{id}/grade-result|教师本班、学生仅本人；无结果result=null / revision=0；有结果包含score_source和revision|匿名401；跨班/他人/不存在同形404；数据库503|
|PATCH /api/submissions/{id}/grade-result|本班教师；整数submission_version、base_revision、score(0..100)；返回事务内结果|学生403及denied审计；非法400；跨班/不存在404；版本或revision冲突409 version_conflict；数据库失败503且无部分成功写入|

guide/explain的问题长度1..2000 Unicode码点。问题和提交正文为不可信外部数据；模型只能选择服务端允许的hint_id。所有额外字段、未知/重复ID、自由文本、空列表及无效JSON拒绝，不回显模型原文、不重试。模型调用deadline为2秒。成功响应只由服务端审核目录生成。二者不写submission、task、outbox、grade_result四张业务表。

人工结果优先：同一submission/version先锁提交，再锁结果；教师成功递增revision，结果与成功审计同事务。模型迟到、重复投递或执行失败均不得覆盖教师成绩/反馈/revision；已存在教师结果时任务完成并记录model_discarded。无任务的人工先评分允许task_id=NULL，不伪造任务/outbox。

## 教学目录及U02审核责任

新增assignment_hint_catalogs，存储problem_key、1..3项hint JSON、reviewed_by/reviewed_at、content_source。该表不接受客户端配置，现阶段没有新增目录编辑/审核API。只有本班teacher身份且reviewed_at存在的合法目录能被业务读取；未审核、学生审核、跨班教师审核均返回409并不调用模型。

真实内容启用前，由负责该班的教师逐题确认problem_key、提示内容和顺序：允许移项、等式两边同操作、检查计算过程；禁止最终变量值、标准答案字段及完整解答。教师需对具体文本签收，服务端维护方在受控运维流程中保存对应真实审核人/时间/来源；技术校验仅证明结构、身份和范围，不能自动证明数学语义无答案。内容修改后应撤销审核状态，完成重新审核后才能启用。发现审核目录含答案时，先停止该题目录服务并修正；不采用模型黑名单替代内容审核。

本轮只在专属测试数据库导入冻结synthetic_test目录并模拟审核元数据；没有给真实作业附加目录，没有真实教师内容签收。未产生的真实内容保持待审核，属于启用这些内容的前置条件。任何新真实实例不能继承合成夹具的批准。

## 数据迁移及回退

迁移仅扩展：score_source默认model、revision默认1，旧模型结果回填；task_id允许NULL；新增目录表。API/worker初始化使用数据库级命名锁协调，迁移可重复执行。新增数据字典条目见docs/data-dictionary.md。

回退保留扩展schema及数据，不缩列。存在NULL task_id教师结果后，不能盲目回退到不兼容NULL读取的旧二进制；回退前需验证兼容读取并保留教师结果。大体量真实库DDL耗时需在其发布流程单独评估，本轮合成迁移不代表生产容量验证。不得删除既有卷或将历史成绩重置以回退。

## 验收边界

检索继续使用原服务：SQL参数绑定和Qdrant请求filter均按会话班级，正式向量失败/混合降级行为不变。无命中问答固定返回无依据提示，对话模型调用0。无新增前端业务页面；批准合同要求的业务入口为上述既有技能路由/API，教师配置页仍消费服务端技能目录。

独立自动化客户端/数据不等于独立真人交叉评审。OpenSpec任务由角色三复现后按原流程勾选；本轮不会自动勾选或归档。后续真实教学内容审核、正式发布、监控与其他阶段任务仍按原授权流程处理。
