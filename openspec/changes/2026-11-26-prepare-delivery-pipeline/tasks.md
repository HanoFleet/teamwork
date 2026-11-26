# Tasks

A 段本地核验依据见 [交付报告](../../../reports/remediation-batch03/phase-3.4/phase-report.md) 和 [场景矩阵](../../../reports/remediation-batch03/phase-3.4/scenario-matrix.json)。候选制品部署源码为 `1c2b019`。B/C 的待办及证据缺口见 [交接清单](../../../reports/remediation-batch03/phase-3.4/pending-bc.md)。

## 0. A段本地技术准备与实现
- [x] A1 审定完整合同、D01–D09的分段原则和范围，仅为A段取得明确启动授权后注册确切四文件及结构规则。B/C具体目标、权限、凭据、机器及冻结可以仍待定并登记NOT_AUTHORIZED，不作为A注册/实施前置。verify: 用户对A及分段原则的批准、SHA差异、strict与两个结构检查0；B/C未授权动作保持禁止。
- [x] A2 冻结工具版本/digest/许可证与本轮资源所有权，合成env不入库。verify: 来源/资源/端口/卷清单及配置白名单断言。
- [x] A3 实现或复用健康依赖、启动门控及DB运行拒流量；保留keyword降级。verify: 场景1–4真实HTTP/DB/Qdrant/无写入与恢复原件。
- [x] A4 检查镜像运行层、源码/工具/凭据和缺失镜像失败路径。verify: 场景5–6；完整security0；新OCI例外不能擅自沿用。
## B. 远端交付链（各动作另需明确授权）
- [ ] B1 按批准分支/PR/检查名执行真实绿链与受控红链。verify: 场景7–8；实际run/jobs/log及红非0绿0，不仅self-test。
- [ ] B2 SHA/tag/digest/实例链和身份拒绝。verify: 场景9–10实际制品反查，错误候选不晋级。
- [ ] B3 保护规则及无权限证据。verify: 场景11–12；保护/rulesets/红PR受阻原件；403保持NOT_VERIFIED。
## C. 最终冻结与验收（不得前置为A门槛）
- [ ] C1 冻结3.2/3.3/3.5最终SHA并完成另一人/另一机器验收。verify: 场景13–14，原机器/人员/时间/版本及四步/SEC03/04原件，未冻结BLOCKED。
- [ ] C2 最终源完整回归及原合并门禁。verify: make check/check-security/grade、verify.py、Go/真实MySQL/Qdrant、Playwright、异步、33/16既有场景、OpenSpec1.15.0 strict与结构0；独立S11不虚报。
- [ ] C3 按提交修复与重走CI。verify: 场景15–16，首次失败/修复/新SHA/实例一致，无手改容器。
- [ ] C4 逐R审定与证据/资源收尾、用户签收。verify: 66项原完整要求逐一比对；R042七类规范、至少3份四字段评审且至少2份AI/脚本实际发现判定、三风险真实来源按有效SHA复用或补齐，不以模板充数；真实凭据命中按原轮换流程及旧值401脱敏证明处理；只停本轮并保留卷；无未经授权推送、合并、归档。

## 完成定义
原场景满足、用例通过、原门禁通过、文档同步及原件归档五项缺一不可。每任务完成对应verify后才勾选。本候选格式检查不代表功能或用户批准通过。
