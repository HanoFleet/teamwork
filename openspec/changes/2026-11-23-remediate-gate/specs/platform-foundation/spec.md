# platform-foundation

## ADDED Requirements

### Requirement: Compose代理上游地址恢复
系统 SHALL 在Compose内通过Docker DNS解析api服务；API短暂不可用或地址变化后恢复时，现有代理接口必须无需人工重启web恢复，请求路径和query保持原值，不新增路由或放宽授权。

#### Scenario: 地址变化与拒连恢复
- **GIVEN** 独立双班Compose中web与api正常，教师已登录且旧API地址被移除
- **WHEN** 测试者在该项目网络将api切换到新地址，直接访问新地址健康接口200，连续执行2轮
- **THEN** 每轮新上游就绪后10秒内经web的/live、/health、/ready与教师/api/materials均200，匿名/api/materials仍401；web不重启，日志连接目标不再为旧地址

#### Scenario: API不可达不得伪装成功
- **GIVEN** 独立Compose与教师会话有效
- **WHEN** 测试者停止api，随后启动并等待api健康
- **THEN** 停止期间健康与业务代理均不返回200；恢复就绪后10秒内两类请求恢复200；失败不能返回缓存业务数据

### Requirement: 双门禁执行集合
系统 SHALL 保持make check和make check-security为本地与CI相同入口。check执行strict/结构/工程规范/分层/格式/vet、Go单元、全API及异步判据、三条HTTP注入与DB副作用及浏览器验证。check-security独立执行三反例安全子集（同运行器）、多载体密钥扫描与Go/两npm现场审计；共享同次隔离环境可复用但必须各有实际执行结果，不能只引用旧日志。

#### Scenario: 执行动作与分类
- **GIVEN** 隔离双班环境/浏览器已准备
- **WHEN** 分别执行两个make入口
- **THEN** 每项记录静态、结构、HTTP、DB、浏览器或依赖审计类别与断言数；HTTP/DB/浏览器子集断言数均>0，任一失败非0，全部执行成功才0；结构case存在不是动态通过

#### Scenario: 非法跨班用例真实失败
- **GIVEN** A1和B班材料存在且case缺expected字段
- **WHEN** 先执行缺字段case，再用完整跨班case发请求
- **THEN** 缺字段结构检查非0；真实请求404且与不存在同形、数据不变；学生写配置403，非法body400，数据库不可达503均实际HTTP和副作用断言

#### Scenario: 依赖故障
- **GIVEN** Docker或浏览器或漏洞库不可用
- **WHEN** 执行任一依赖该组件的make入口
- **THEN** 非0并列具体组件与BLOCKED/NOT_VERIFIED；不得跳过、退化静态或把网络失败视为无漏洞

### Requirement: 测试资源所有权
系统 SHALL 使用唯一项目名/随机localhost端口/专属4数据卷与网络，工具tag/cache也按运行ID隔离；禁止全局固定check镜像删除逻辑影响其他工作区。

#### Scenario: 运行前后隔离
- **GIVEN** 宿主已有其他容器/卷且本轮独立命名已登记
- **WHEN** 启动并结束本轮测试环境
- **THEN** 其他资源ID/卷引用不变；新数据仅在本轮4卷，db/qdrant不映射宿主；只允许停止本轮项目，保留证据后再按授权清理

### Requirement: 真实红绿与修复链
系统 SHALL 对两个入口分别保存同一破坏位置、红非0、真实修复完整SHA及绿0；fake-secret self-test总体0不替代顶层红过程。

#### Scenario: 红绿全过程
- **GIVEN** 独立副本保存基线SHA且仅有虚构数据
- **WHEN** 注入安全破坏后跑make，再以实际本地修复提交恢复重跑
- **THEN** 红为预期断言失败而非环境错误，绿执行集合完整且exit0，命令/环境/输入同口径；不推送、不改共享历史
