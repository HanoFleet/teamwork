# Phase3.3三技能观测与告警（待审定Delta）

## Why
原phase-3.1/batch03-execution-plan.md 3.3对应R017/R018/R020/R030/R051–R054/R062。旧2026-11-23-remediate-observability草案四文件存在，但未注册，且缺逻辑调用终态、重试去重与真实usage合同。本草案为其待批准继任版本，不是活动change或已批准合同。

## What Changes
仅增加skill-observability能力：grade/guide/explain三技能观测、七列终态审计衔接、低基数采集、至少三图和至少一次真实告警送达。ask保持既有检索，不计第四技能；不改变四技能行为、授权或33场景。不重做材料库、交付流水线、H5、压测或外部课程人工签收。

## Out of Scope
- 不改变四技能输出、授权、教师优先或原33条场景。
- 不实施材料库、H5、发布流水线或性能优化。
- 不冒充外部送达、真人签名或教学内容审核。

## Alternatives Considered
|方案|选择及依据|
|---|---|
|内存累计或accepted计成功|放弃；重启/重投会使终态事实失真，采用D01持久去重|
|本地ACK替代外部回执|放弃；只能证明内部端到端，外部验收独立保留|

## Capabilities
新增skill-observability；其余正式能力保持原合同。

## Capability–Scenario Map
|capability|范围|Requirements|Scenarios|
|---|---|---|---|
|`skill-observability`|本阶段观测|8|16|

## Failure Path Coverage
非法查询400、学生403、资源/技能不存在404、数据库不可达503，采集匿名/错凭据401；详见原16场景。

## Success Criteria
- 终态/七列审计、实际usage和持久去重满足原场景。
- 三图来自真实业务、队列和采集链路，100/2及零流量按原口径验证。
- 规则及授权通知按原5分钟/1%/60秒验证；内部与外部送达分别记录，完整验收不因内部ACK而通过。

## 能力与场景表
|capability|Requirements|Scenarios|
|---|---|---|
|skill-observability|8|16|

## Impact
拟注册活动change名称2026-11-25-prepare-skill-observability（待用户批准后）；代码落点/审核边界见reports/remediation-batch03/phase-3.3-admission/directory-boundary.md。当前主规约仅auth-upload、knowledge-retrieval、platform-foundation、async-grading、security-hardening，不存在skill-observability主规约；旧草案“复用既有skill-observability”的措辞不能当其已存在证据。现有security/async主规约与四活动Delta共同作为兼容约束，新增accepted/终态审计不删除原行、不改变教师优先。

本轮只形成草案。design中的D01–D05是新增实现口径建议，须明确批准；通知渠道、接收负责人及外发授权缺失时不得称送达PASS。strict只证明格式，不代表批准、运行或验收。

## 本轮正式登记（2026-11-25）
依用户Phase3.3原授权及补充授权，将本四文件注册活动change；历史草案不覆盖。唯一任务依赖调整为通知配置从0.1整体实施前置移至真实发送/送达验收前置。内部Webhook实际接收获授权，外部目标尚未指定；完整验收仍条件状态。旧“只形成草案/待批准”文字为来源沿革，当前登记以本节和design补充授权为准，不宣称实现完成。
