# gate合同定稿

## Why
原审计R003 R012 R016 R025 R035 R036 R040 R041 R047 R059缺口仍未闭合；当前会话token可重复、XSS输入被截短、历史扫描可能漏检、双门禁未全动态运行。Phase2.1只定合同及恢复工具/隔离环境，不实现后续逻辑。

## What Changes
将docs中的同名草案提升为活动delta，新增补充合同，不直接覆盖主规约。正文每条SHALL明确角色/数据/操作/输出；R编号唯一。

## Out of Scope
- 不实施Phase2.2扫描器修复或Phase2.3集成。
- 不开发四技能、监控、压测或材料库。
- 不推送、不合并、不归档、不轮换真实凭据。

## Alternatives Considered
| 方案 | 取舍 |
|---|---|
| Origin等同一次性/静态等同HTTP | 拒绝，无法满足老师验收 |

## Capabilities
补充platform-foundation，不新增重复change身份。

## Capability–Scenario Map
| capability | 范围 | Requirements | Scenarios |
|---|---|---|---|
| `platform-foundation` | 合同及Compose代理恢复 | 4 | 7 |

## Failure Path Coverage
非法参数400、无权限403、资源不存在404、依赖不可达503均在场景中机器可判。扫描异常非0，nonce重放403。指标P95维持既有500ms，不调整。

## Success Criteria
- 单组、组合、仓库strict退出0。
- 结构与工程规范检查退出0。
- 后续任务未执行不得勾选或标业务PASS。

## R与场景映射
| Requirement / Scenario | 原R编号 | 当前验收层 |
|---|---|---|
| 双门禁执行集合 / 执行动作与分类 | R012 R016 R040 R047 R059 | 后续实现与复测，当前仅合同 |
| 双门禁执行集合 / 非法跨班用例真实失败 | R012 R016 R040 R047 R059 | 后续实现与复测，当前仅合同 |
| 双门禁执行集合 / 依赖故障 | R012 R016 R040 R047 R059 | 后续实现与复测，当前仅合同 |
| 测试资源所有权 / 运行前后隔离 | R003 R012 R033 R040 | 后续实现与复测，当前仅合同 |
| 真实红绿与修复链 / 红绿全过程 | R016 R025 R041 R059 | 后续实现与复测，当前仅合同 |
| Compose代理上游地址恢复 / 地址变化与拒连恢复 | R003 R012 | Phase3.1.4隔离故障注入与修复后全量回归 |
| Compose代理上游地址恢复 / API不可达不得伪装成功 | R003 R012 | Phase3.1.4真实HTTP与健康/业务一致性 |
