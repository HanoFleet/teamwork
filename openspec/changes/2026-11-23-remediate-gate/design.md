# Design

## Context
现Makefile调用check.sh/security_gate.py；部分仅做静态和case结构检查。Phase2.1定稿实际执行集合，不在本阶段接入HTTP反例或修改扫描器。

## Decisions
### Phase3.1.4: Compose上游地址恢复
固定proxy_pass地址在Nginx启动时解析；隔离IP漂移实验已证实DNS新地址200而代理连接旧地址502。仅将现有/api/和三个健康代理改为Docker内置DNS 127.0.0.11运行时解析，缓存1秒、resolver超时2秒；请求URI含query完整透传，现有授权与转发头不变。不新增路由，不增加业务重试，不扩大到外部DNS部署。上游不可用仍失败；恢复后无需重启web。历史故障缺少旧连接目标证据，仍UNRESOLVED，不将本实验当作旧事故根因证明。
### D1: 本地与CI复用入口
选了什么：保留两个make目标，运行器清单按静态/结构/HTTP/DB/浏览器/漏洞审计分类，输出每项断言数与退出码。check-security也实际执行安全反例，满足第10课；check仍带三反例常驻回归满足第9课。放弃了什么：两套测试标准或把load_cases视作动态测试。代价由谁承担：Phase2.3编排负责串联，共享函数/用例避免断言漂移。

### D2: 资源隔离与失败传播
选了什么：唯一Compose项目、随机localhost端口、专属四卷/网络和工具tag/cache，明确所有权清单；准备失败立即非0，不将跳过算成功。放弃了什么：固定全局tag删除、复用其他工作区.env/数据库。代价由谁承担：测试运行器维护创建/停止/归档，仅在授权后清理自己资源。

## Interfaces
make check及make check-security均从仓库根执行，本地与CI命令一致。每运行器返回exit0成功、exit1命中/断言失败、其他非0执行异常；顶层任何非0均阻断。结构检查可先失败，但完整成功必须包含HTTP/DB/浏览器实际断言。版本/环境及来源SHA在报告记录。

## Data Model
不新增业务表。报告记录R、运行ID、SHA、工具版本、类别、断言数、预期/实际、exit及日志hash；测试账号来自新隔离Seed，Cookie/令牌/口令和正文不写原始日志。CSRF nonce事务设计仅由security change拥有，本change引用其场景，不重复实现。

## Migration Plan
Phase2.1只恢复工具并验证独立环境；Phase2.2扫描器和后续Phase2.3 HTTP/门禁实现须另授权。现有Makefile及CI标准不在本阶段改写。红绿在独立副本完成，有修复SHA才算课程证据。

## Risks / Trade-offs
Docker启动或漏洞库不可用不代表逻辑通过。make dry-run只证明解析集合，不能用作动态门禁验收。原20条202与P95<500ms合同保持；tools/spec_check.py仅增加新活动change登记，不降低原规则。

### Phase3.1.3 原始证据格式例外
原因：Compose/stdout与浏览器DOM原件含工具产生的行尾空白，删除空白会改写原始证据。影响仅限reports/remediation-batch03/phase-3.1.3内的*.log、**/rendered.html、grade*/report.html；通过该目录.gitattributes保留原始字节并关闭其空白诊断，不豁免代码与测试。替代检查为证据SHA256清单、密钥扫描、其他文件git diff --check和原始退出码核对。新增证据适用期截至2026-12-24；冻结原件永久不改写，到期新增须重新审定。不改变门禁步骤、漏洞阈值或业务断言。

### Phase3.1.4 原始证据格式例外
同样为保留工具原件，在reports/remediation-batch03/phase-3.1.4内对*.log、**/rendered.html、grade*/report.html保留字节并关闭空白诊断；不覆盖代码/测试。替代检查为原件SHA256、日志暂存区字节比对、密钥扫描与其余文件git diff --check。新增证据适用期截至2026-12-24，冻结原件保留，后续新增到期重新审定。无需通过改写历史或弱化测试保留原始输出。
