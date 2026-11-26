# Design

## 技术方案
扩展grading.Result及数据库新追加迁移：score_source=model/teacher、revision正整数；不改既有submission version语义。拟PATCH /api/submissions/{id}/grade-result接收submission_version、base_revision、score（0..100）。事务锁定本班提交/结果，人工更新递增revision；worker结果提交同事务检查score_source，teacher则保留结果并完成任务。SQL只在grading/worker，不进httpapi。

## 职责
角色一审定delta；开发侧实现与自测；测试侧独立夹具/脚本复测并留原始输出；同一Codex可分阶段执行但不算真人交叉评审。

## 依赖与边界
关联R037, R039。原任务前置条件、通过条件以R001-R066-status.json保留字段为准。gate拥有门禁接线；security拥有扫描/反例；delivery拥有镜像与CI；evidence拥有人类材料。R跨组只引用同一证据，不重复实现。guidance/mistakes/override拥有各自行为，observability仅消费其结果。material-library维持后续范围。

## 不做
本轮不修改代码/依赖/断言，不启动业务环境，不推送、不合并、不归档。无真实落库凭证需求不新增凭证表。生产/共享数据、轮换密钥、重写历史、外部通知与分支保护写入必须另有授权。

## 验收
按spec中的具体场景逐条执行并归档目标SHA、环境、命令、耗时、退出码及原始日志；未执行标NOT_VERIFIED。strict只校验规约格式，不能证明业务实现通过。


## 最终事务决策
教师接口只接受同班teacher，score为0..100整数，submission_version正整数，base_revision非负整数；匿名401，学生403；非法400；跨班/不存在404；版本或revision冲突409 version_conflict；数据库失败503。客户端class_id/user_id/role不采信。版本不匹配不跨版本更新。
无结果时GET返回空结果及revision=0；教师base_revision=0可创建teacher结果revision=1，task_id取该版本现有任务（未入队则NULL，追加迁移允许NULL）；不得伪造模型任务或outbox。现有model结果迁移为revision=1、source=model；人工成功修改递增一次。已有teacher结果再次修改也必须CAS。最终查询接口暴露score_source与revision，学生只读自己提交。
教师与worker写入均先锁submission整行，再锁同版本结果；所有权在锁定整行后校验。事务内写结果与成功审计，失败审计在回滚后单独记录。worker看到teacher则不改分、不改revision、不改feedback，仅将任务推进succeeded并记录model_discarded；model先完成则teacher随后覆盖。重复worker重投不递增revision，不改变人工结果。回滚时结果、任务终态和成功审计一起回滚，不允许部分提交。先保留任务重试原规则。

## Context
既有grade与检索服务为基础；本轮只编写合同，新增行为后续实现。


## Decisions
### D1: 复用授权边界
选了什么：会话角色与班级加逐资源授权。放弃了什么：客户端身份或内存后过滤。代价由谁承担：角色二实现、角色三检查SQL及向量请求。
### D2: 受控结果与一致性
选了什么：审核目录输出或事务CAS，检索复用原服务。放弃了什么：模型任意输出与后写覆盖。代价由谁承担：教师审核目录，开发维护迁移与测试。

## Interfaces
接口及错误码见spec；handler不写SQL；匿名401，非法400，跨班/不存在同形404；未登记方法不注册。

## Data Model
guide/explain仅新增服务端审核目录配置，禁止标准答案下发；override追加source/revision与可空task_id，结果唯一键保持submission/version；retrieval不改表。

## Migration Plan
本轮无迁移执行。后续override只扩字段、回填model/revision=1并保留回退；未确认回退前不缩列。其他能力不得触碰材料库迁移。

## Risks / Trade-offs
目录审核语义需教师负责；并发事务与审计原子性需数据库集成测试；真实模型与外部服务不是确定性行为测试的前置。前端继续Cookie与CSRF，不引入localStorage令牌。

## Phase3.2.1 项目内部复验执行方式

依据本轮用户明确授权P321-M01（reports/remediation-batch03/phase-3.2.1/acceptance-method.md），本轮单元7/8以Codex驱动的独立角色账号、认证上下文和自动化交叉复验执行项目内部验收。只调整执行形式，不改变任何技术断言、权限、隔离、负向路径或真实教学内容审核要求。不得署名真人或视为外部教师签收；用户最终签收未完成不得提前勾选。适用边界止于本轮执行结束，后续阶段及外部课程要求不自动继承。
