# Phase3.4 可复现部署与CI交付链候选

## Why
依据phase-3.1执行计划3.4及原R完整验收，建立可复现Compose、健康依赖、就绪流量、SHA镜像和CI/保护链。旧delivery草案只有5场景、漏R031且混入3.5的R055，未覆盖运行时流量与身份反证，本候选继任但不覆盖旧草案。

## What Changes
仅delivery-pipeline一个capability；8项需求、16条场景。R031、R042–R048、R050、R060、R061、R066共12项；R055仅后续H5引用环境，不属于本次业务实现。不重做双门禁、不改评分/提示/权限/检索/异步/观测语义，不开发H5、材料库或性能优化。

## Impact
候选四文件仅位于docs草案目录，未注册活动change，未授权实施。完整修改白名单及分段授权见phase-3.4-admission/directory-boundary.md。主规约platform-foundation和knowledge-retrieval继续有效，不直接改主spec迁就交付实现。

## 能力与场景表
|capability|范围|Requirements|Scenarios|
|---|---|---|---|
|`delivery-pipeline`|Phase3.4交付链|8|16|

## 非目标与替代方案
拒绝运行时以Qdrant完整ready总闸阻断keyword；该方案违反正式降级合同。如用户确需改变降级，须另审对应capability，本候选不实现。优先复用当前health与CI命令，只补交付缺口。

## 完成现象
本地A、远程B、最终C分别验收；外部无权限时不虚报整R PASS。完整制品须代码冻结和全部原门禁，另一人/另一机器材料与外部通知各自保留，不以配置文件或内部签收冒充运行证据。


## Out of Scope
- 不开发H5、材料库或性能优化。
- 不改变四技能、认证、检索与既有降级。
- 不在本轮执行远程写入、部署或保护修改。

## Alternatives Considered
|方案|结论及代价|
|---|---|
|运行时完整ready总闸|拒绝：违反Qdrant故障时keyword仍可用的正式合同|
|启动/切换完整就绪，运行按既有依赖矩阵|建议D01：需额外代理/业务对照证据，保留兼容性|

## Capabilities
仅新增delivery-pipeline交付能力，正式业务能力只读兼容。

## Capability–Scenario Map
|capability|范围|Requirements|Scenarios|
|---|---|---|---|
|`delivery-pipeline`|交付链|8|16|

## Failure Path Coverage
非法探测query400；远程无权限403；资源不存在404或CLI明确非0；DB/Qdrant不可达503。未执行不算PASS。

## Success Criteria
- A/B/C分别有实际命令、源SHA、退出码与原件，不跨授权动作。
- 源SHA、CI、标签、digest与实际实例身份逐项可反查，红提交不晋级。
- 原门禁和既有降级回归通过，外部/真人/冻结缺项独立保留。
