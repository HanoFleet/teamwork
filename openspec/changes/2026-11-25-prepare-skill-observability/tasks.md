# Tasks (technical verification recorded; external delivery and signoff remain pending)

## 0. 审定与运行准备
- [x] 0.1 用户审定proposal/design/spec及D01–D05，批准完整目录表；登记3.3自动化内部复验授权及内部Webhook测试接收方案。通知渠道/目标/接收负责人/凭证不再作为整体功能实施前置，仅作为真实告警发送及送达验收前置；内部技术实施不等待外部通知配置。verify: 批准记录、四文件SHA与scope清单逐项对应。
- [x] 0.2 批准后注册活动change并在scripts/spec_check.py登记专属结构规则（不得删旧检查），固定制品版本/digest/许可证；新隔离项目/账号/DB/卷/端口与原资源快照。verify: strict、结构、来源审计和只对本轮资源的所有权清单。

## 1. 终态、审计及用量
- [x] 1.1 R017/R018/R020：实现审计安全查询/拒绝/七列及实际usage，复用正式security合同。verify: cd backend && go test ./internal/...；拟python scripts/verify_observability.py --case audit（脚本在实施时建立）。
- [x] 1.2 追加观测事实迁移/数据字典与逻辑调用去重，accepted/attempt/终态区分，保持教师优先和事务锁序。verify: 空/旧合成库重复迁移；拟python scripts/verify_observability.py --case terminal；真实DB/AMQP重投及重启断言。

## 2. 采集、面板与告警
- [x] 2.1 R051/R052：受保护采集、低基数、实际broker ready/unacked与最后成功时间。verify: Go metrics合同测试；拟python scripts/verify_observability.py --case collection。
- [x] 2.2 R051/R052：三图、窗口/查询/数据源/版本，三技能各100终态/2失败及零流量。verify: 拟python scripts/verify_observability.py --case dashboards；导出真实查询JSON和截图，不能静态填数字。
- [ ] 2.3 R053/R054/R062：规则、无流量、实际授权目标连续失败触发及60秒送达。verify: promtool check rules monitoring/alerts.yml；promtool test rules tests/observability/alert-rules.test.yml；拟python scripts/verify_observability.py --case alert；原始目标回执及接收确认。内部Webhook须实际收到请求并核验事件、标识、时间与恢复行为，保存独立内部端到端证据；缺外部通知配置/回执时外部送达仍NOT_VERIFIED或BLOCKED，本项不得因内部ACK而整体勾选。

## 3. 完成验收
- [x] 3.1 R030：当前日期SEC08四步技术补做和七列回查，前三步实录、第四步拒写无残留。verify: python scripts/sec08_experiment.py（先审阅现有入口），新审计/副作用断言；外部人员材料独立保留。
- [ ] 3.2 全16场景映射及角色职责复验；本轮P321例外不自动延续。verify: 独立复验记录或本阶段新的内部方法批准，技术断言不变。
- [x] 3.3 全回归及原门禁，逐R独立更新，不自动关闭R035/R036。verify: make check；make check-security；make grade；python scripts/verify.py；Go全包/真实MySQL/Qdrant；全量Playwright；独立异步；OpenSpec1.15.0 strict；python scripts/spec_check.py；python scripts/standards_check.py；最终服务健康/代理恢复。
- [ ] 3.4 证据带SHA/环境/命令/耗时/exit、首次失败和最终原件；仅停本轮服务并保留全部卷；用户最终签收。verify: 场景→用例→命令→证据全表与资源收尾；无推送/合并/归档或后续自动启动。

拟脚本/配置目前不存在，不能在本轮说已执行。采用等价采集方案须先审定对应命令与证明，不能跳过规则/送达验收。任务仅在对应verify真实通过和完成规定复验后勾选。

## 完成定义
场景满足、用例通过、原门禁通过、文档同步、验证原件归档五项缺一不可。内部技术验收与完整验收、外部真实送达分别记录；缺真实外部回执不得把完整阶段或送达任务判PASS。

## 本轮任务依赖调整（2026-11-25用户补充授权）
仅移动0.1通知配置的前置依赖至2.3真实发送/送达验收；保留所有技术标准、阈值和16条场景原断言。0.2资源/工具及隔离检查仍是运行前置。内部技术实施准入、完整验收、外部送达分别记录。任务复验后才勾选。

## 2026-11-26受限内部技术签收登记

- [x] 3.5 登记用户对15条PASS技术成果及现有证据的受限内部签收。verify: reports/remediation-batch03/phase-3.3-signoff/version-verification.json与user-approval.md；ZIP/SHA及431成员核验通过。

本项不改变原3.4整体完成定义；2.3、3.2及3.4继续未勾。内部签收APPROVED_LIMITED_SCOPE，完整Phase3.3仍CONDITIONAL_NOT_PASS。原“拟脚本目前不存在”描述仅为草案准备时点，现有实现与验证以delivery/report.md及本签收登记为准。
