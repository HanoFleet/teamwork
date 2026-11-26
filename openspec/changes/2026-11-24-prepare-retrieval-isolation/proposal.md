# 检索隔离回归合同

## Why
R006/R027/R037/R039要求跨班知识为空，已有SQL与向量过滤，应复用并明确验收。

## What Changes
- 新增回归合同，不新增另一套检索逻辑。

## Impact
- Affected specs: retrieval-isolation-regression
- Affected code: 仅后续retrieval/qdrant回归测试；生产缺陷须先补design再修复。


## Out of Scope
- 不在3.1.1实现业务。
- 不调用收费模型或外部通知。
- 不改CI发布和索引缓存。

## Alternatives Considered
|方案|放弃原因|
|---|---|
|仅提示词限制|不能证明不泄露答案或并发人工优先|

## Capabilities
- retrieval-isolation-regression：R037/R039；检索另关联R006/R027。

## Capability–Scenario Map
|能力|范围|需求数|场景数|
|---|---|---|---|
|`retrieval-isolation-regression`|本change|1|6|

## Failure Path Coverage
参数非法400、无权限401/403、资源不存在404、依赖不可达503分别由Scenario约束；检索依赖按正式降级合同，不更改现有语义。

## Success Criteria
- 对应Scenario逐条通过并有数据库副作用断言。
- make check与make check-security退出0。
- 角色三复测、SHA和原始日志完整，任务才能勾选。
