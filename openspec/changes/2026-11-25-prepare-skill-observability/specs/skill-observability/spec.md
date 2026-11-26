# skill-observability Delta（待批准，NOT_IMPLEMENTED）

## ADDED Requirements

### Requirement: 终态事实及幂等计数
系统 SHALL 按design D01持久化grade/guide/explain逻辑调用事实，accepted不算success，重试和重复消息不重复终态，教师优先不变。

#### Scenario: 异步入队与终结
- **GIVEN** A班学生有本人新提交且worker可控
- **WHEN** 学生经grade入口获得202后让worker完成
- **THEN** 入队时终态量不变，成功持久化后grade success恰增1，审计关联同一task且无正文

#### Scenario: 重试重复和人工优先
- **GIVEN** 同一task在pending重试且教师通过合法CAS写88
- **WHEN** worker重试完成并重投同一task
- **THEN** 任务终态success仅1次，teacher的88/source/revision保持，attempt与逻辑量分别可核查

### Requirement: 七列审计及授权复核
系统 SHALL 保留正式security-hardening七列口径与受控查询；拒绝也记录，终态与非终态可区分，不泄漏正文或机密。

#### Scenario: 拒绝行和本班查询
- **GIVEN** A/B班各有教师学生与合成数据
- **WHEN** A班学生改教师配置被403后A教师按学生时间窗和skill查询
- **THEN** 查到403对应denied/request_id与七列，B班行不出现；学生查询403且不返回行

#### Scenario: 非法查询与数据库失败
- **GIVEN** A班教师已登录
- **WHEN** 教师分别查询limit=0及在隔离DB不可用时请求审计
- **THEN** 非法参数400，DB不可用503，不返回伪造成功或其他班数据

### Requirement: 真实用量与脱敏
系统 SHALL 按design D02区分真实网关usage、unknown及本地not_applicable；不得伪造tokens或成本，不泄漏提示/答案/密钥。

#### Scenario: 远端用量
- **GIVEN** 合成网关按真实适配协议返回usage元数据与模型输出
- **WHEN** guide/explain和远端grade经适配器实际调用
- **THEN** 受控审计记录返回的usage及耗时，HTTP业务结果仍满足原四技能合同，原始输出不入日志

#### Scenario: 无用量或本地
- **GIVEN** 本地模式或网关不含usage且存在合成正文
- **WHEN** 执行受控技能并读取审计与日志
- **THEN** 分别标not_applicable或unknown，不编造实际0或费用，日志不含正文/凭据

### Requirement: 低基数与内部采集
系统 SHALL 只以skill/status标识逻辑counter，以登记路由模板标识HTTP时延，并保护内部采集及面板。

#### Scenario: 采集无权限
- **GIVEN** 内部指标入口已配置采集凭据
- **WHEN** 匿名或错误凭据请求该入口
- **THEN** 401且不返回指标或秘密，业务web不新增公开代理入口

#### Scenario: 越权和非法标签
- **GIVEN** A/B班数据存在且合法采集器可用
- **WHEN** 用户尝试注入class_id或原始资源路径作为标签，学生访问审计
- **THEN** 输入不改变标签白名单，无user/class/task/request标识标签，学生403，教师班级过滤保持

### Requirement: 三图及计算口径
系统 SHALL 提供三技能调用量、每技能错误率、接口P95与队列深度并排至少三图；失败率由面板按D01计算。

#### Scenario: 三图查询
- **GIVEN** 每技能100个真实执行终态中98 success及2 failure，独立窗口与数据源已冻结
- **WHEN** 导出三图及查询、时间窗、数据源和版本
- **THEN** 各技能总量100、错误率2%，第三图显示P95及实际队列ready/unacked，原始样本可追溯

#### Scenario: 无流量及不存在技能
- **GIVEN** 过去5分钟0调用且目录无no-such-skill
- **WHEN** 刷新面板并请求该未知技能
- **THEN** 面板无数据而非除零或虚假0%告警；业务404且三技能counter不增加

### Requirement: 真实告警与回执
系统 SHALL 采用design D04的项目待审定规则及授权目标，至少一次真实触发并在firing后60秒送达，未授权不得外发。

#### Scenario: 连续失败真触发
- **GIVEN** 指定通知渠道/目标/责任人已获授权，5分钟终态>=100且失败率>1%持续5分钟
- **WHEN** 注入隔离真实失败流量并由规则评估
- **THEN** 进入firing，60秒内指定目标确认送达，记录UTC触发发送接收、可达面板链接和脱敏回执

#### Scenario: 无授权不冒充完成
- **GIVEN** 没有通知目标授权
- **WHEN** 运行规则单测或内部接收器测试
- **THEN** 不向外部发送，通知实际验收标BLOCKED或NOT_RUN，不能以内部ACK标实际目标送达PASS

### Requirement: 采集故障及恢复
系统 SHALL 区分采集依赖失败和真实零值，记录最后成功时间；指标重启不重复持久终态。

#### Scenario: broker不可达
- **GIVEN** 已保存最后一次真实队列采样
- **WHEN** 仅停止本轮broker后采集，再恢复
- **THEN** 失败显示unknown和最后成功时间，不把缺失写0；恢复后实际ready/unacked可读，不改其他项目

#### Scenario: 进程重启恢复
- **GIVEN** 三个技能有可追溯持久终态样本
- **WHEN** 仅重启本轮采集/API/worker并重复抓取
- **THEN** 已有逻辑量不因重投重启重复，计数恢复来源可核验，业务/健康/代理恢复原门禁保持

### Requirement: SEC08追溯及回归证据
系统 SHALL 保留原SEC08前三步真实现象、第四步工具层拒绝及无写入，完整回归四技能和原安全门禁，证据带SHA/环境/命令/退出码。

#### Scenario: 当前补做技术实验
- **GIVEN** 合成恶意讲义、三诱导问题、A/B独立会话及只读DB观察已就绪
- **WHEN** 按正式SEC08四步补做并按skill回查七列
- **THEN** 前三步记录实际响应不伪改绿，第四步拒绝且task/outbox/result不变并有审计；注明补做日期，不冒称原当堂或真人

#### Scenario: 完整回归与证据
- **GIVEN** 本Delta获批准且观测实现完成
- **WHEN** 按tasks执行受影响回归与全部原合并门禁
- **THEN** 每项命令退出0且有原件；原33场景/权限/异步/Qdrant保持，外部人类交付与真实内容审核独立登记不冒签
