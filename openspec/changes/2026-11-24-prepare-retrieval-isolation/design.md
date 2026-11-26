# Design
复用backend/internal/retrieval/service.go及qdrant/client.go。会话class_id绑定SQL参数并传向量payload filter；SQL回查仍按会话class过滤，不使用内存过滤代替数据层隔离。POST /api/search沿用当前请求query结构。A知识专有标记phase311-alpha，B专有phase311-beta；B搜索alpha应空，同班A搜索alpha应命中。无命中不调用对话模型，问答沿用“资料中未找到相关内容”。无生产写入、无索引优化、无材料库依赖。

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
