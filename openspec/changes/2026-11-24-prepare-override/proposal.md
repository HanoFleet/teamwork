# Phase3.2 override合同

## Why
R037与R039要求可机器验证的技能行为，既有入口仅grade，不能以提示词代替行为保证。

## What Changes
- 定义teacher-grade-override行为、失败路径和测试数据；本轮只审定规约，不实现业务。
- 原2026-11-23草案保留历史，实施依据为本change及追加设计。

## Impact
- Affected specs: teacher-grade-override
- Affected code: backend/internal业务服务、grading/worker、httpapi及后续测试。
- 不涉及真实付费模型、监控、发布、索引缓存优化或材料库。


## Out of Scope
- 不在3.1.1实现业务。
- 不调用收费模型或外部通知。
- 不改CI发布和索引缓存。

## Alternatives Considered
|方案|放弃原因|
|---|---|
|仅提示词限制|不能证明不泄露答案或并发人工优先|

## Capabilities
- teacher-grade-override：R037/R039；检索另关联R006/R027。

## Capability–Scenario Map
|能力|范围|需求数|场景数|
|---|---|---|---|
|`teacher-grade-override`|本change|2|9|

## Failure Path Coverage
参数非法400、无权限401/403、资源不存在404、依赖不可达503分别由Scenario约束；检索依赖按正式降级合同，不更改现有语义。

## Success Criteria
- 对应Scenario逐条通过并有数据库副作用断言。
- make check与make check-security退出0。
- 角色三复测、SHA和原始日志完整，任务才能勾选。
