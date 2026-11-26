# delivery-pipeline Delta（DRAFT_PENDING_APPROVAL / NOT_IMPLEMENTED）

## ADDED Requirements

### Requirement: 隔离启动与健康依赖

系统 SHALL Compose必须只以web映射宿主端口，MySQL/Qdrant配置实际健康检查，启动/切换前按完整ready准入；不得用业务脚本循环代替Compose依赖。 对应R043/R044/R045/R060。

#### Scenario: 干净目录启动
- **GIVEN** 获准A段的实施执行者仅操控本轮隔离资源，获准A段且合成环境变量齐备，独立目录/项目/网络/库/卷
- **WHEN** 按README执行docker compose up --build -d --wait
- **THEN** 命令0、MySQL/Qdrant/API/web就绪，ready200；仅web有ports，保存配置、时间、源SHA及镜像摘要

#### Scenario: 非法配置与探测参数
- **GIVEN** 实施执行者持有本轮故障及对照两个合成实例，新合成故障环境缺SESSION_SECRET且未开放端口；另有配置完整的合成对照实例
- **WHEN** 启动故障API，并分别向对照实例GET /health?x=1及POST /health
- **THEN** 故障进程非0且不监听、不泄露其他配置；对照非法query返回400、方法错误405，不回退默认凭据

### Requirement: 运行时依赖与既有降级兼容

系统 SHALL DB不可达时已认证业务新请求必须503且不执行写入；Qdrant故障保持keyword可用、vector/hybrid503。启动就绪门控不得变成运行时全局Qdrant总闸。 对应R044/R050。

#### Scenario: 停库拒流量及恢复
- **GIVEN** A班合成学生持有本轮本人提交及有效会话，A班合成会话有效，已运行实例及业务表计数已冻结
- **WHEN** 执行者仅停本轮DB，A班学生经web GET /api/materials、POST /api/submissions/{本人提交id}/grade、GET /live及/ready，再恢复DB
- **THEN** live200、ready503/db=false，业务503而非401且无业务写入；恢复后ready200及原授权业务成功，保存代理侧和服务端原件

#### Scenario: Qdrant故障保留keyword
- **GIVEN** A/B班合成学生各持本班会话，A/B有各自已索引材料，DB可用且本轮Qdrant不可达
- **WHEN** A班学生经web POST /api/search，以本班材料用词分别指定keyword/vector/hybrid，并GET /ready及/live
- **THEN** keyword200且仅本班命中，vector/hybrid503、ready503/qdrant=false、live200；恢复后向量可用，不访问Qdrant完成keyword

### Requirement: 运行制品与配置边界

系统 SHALL 运行层不得包含应用源码、构建工具或真实凭据；运行镜像与环境配置分离。扫描实际层、dist、日志和依赖，不自动迁移精确OCI例外。 对应R043/R060/R066。

#### Scenario: 检查实际镜像
- **GIVEN** 本轮获准构建执行者持有自己的合成构建环境，A段构建和原门禁已成功，所有口令仅忽略env/Secret注入
- **WHEN** 导出实际运行层/history及dist/log清单并执行安全扫描
- **THEN** 应用源码/构建工具/真实凭据检查0命中，完整security退出0；仅用户已批有效精确例外匹配，记录镜像成员SHA

#### Scenario: 镜像资源不存在
- **GIVEN** 只读交付校验执行者仅访问本轮镜像，指定的sha标签在本轮镜像清单中不存在
- **WHEN** 执行交付解析与docker image inspect
- **THEN** 命令非0，状态NOT_VERIFIED，不退回latest/其他项目镜像、不伪造digest

### Requirement: 同源CI门禁与构建晋级

系统 SHALL CI须执行与本地同一check/security，三组技术门禁成功后方可晋级镜像；不是仅配置存在。远程运行须另获B段授权。 对应R042/R047/R061。

#### Scenario: 目标SHA绿链
- **GIVEN** 本仓库获准B段的CI runner身份已就绪，B段获准，候选40位SHA已推送批准分支，具备只读run权限
- **WHEN** CI检出该SHA执行原make check/check-security/grade及构建
- **THEN** 实际各命令0，run/jobs/log归属相同SHA；失败步骤不得被continue-on-error抹去，保存原件

#### Scenario: 受控红提交不晋级
- **GIVEN** 测试执行者仅获本仓库专用红分支/PR权限，B段允许专用红测试分支/PR且未合入main
- **WHEN** 在专用分支提交临时httpapi文件zz_delivery_red_probe.go，以静态SQL文字触发原layer_check，再同位置移除并提交修复
- **THEN** 对应原门禁实际非0，构建晋级未发生；修复后新SHA重跑0，保留红/绿链而非仅self-test总体0

### Requirement: SHA标签摘要与运行实例关联

系统 SHALL 记录run→40位SHA→sha-<SHA>标签→digest→实例，不以APP_VERSION字符串代替镜像身份。最终发布需C段冻结。 对应R046/R048/R061。

#### Scenario: 身份链逐项一致
- **GIVEN** 获准发布执行者仅使用本轮批准制品与目标，B段CI绿色制品可用，标签规范获准，隔离部署目标明确
- **WHEN** 按digest部署并反查运行实例与CI制品
- **THEN** run head_sha、标签SHA、导出digest与运行imageID逐项一致；记录源清单及工具版本，不手改容器

#### Scenario: 拒绝身份不一致
- **GIVEN** 本轮部署校验执行者检查候选身份，部署候选标签指向与CI记录不同digest或SHA非法
- **WHEN** 执行部署前身份校验
- **THEN** 命令非0，候选不接流量，保留旧实例和卷；不通过改APP_VERSION修饰错误身份

### Requirement: 保护规则与授权分层

系统 SHALL main保护与必需检查及peer review必须实际可读并生效；管理员修改、推送、PR和镜像发布分别授权，403不证明保护关闭。 对应R042/R047/R061。

#### Scenario: 红PR实际受阻
- **GIVEN** 本仓库只读审计者与不能绕过保护的集成身份已指定，B段专用测试PR已授权且不允许绕过保护的集成身份已指定
- **WHEN** 核查main保护/rulesets、required checks和红PR可合并状态
- **THEN** 必需检查及peer review实际启用，红PR显示BLOCKED或同等受保护状态，保存响应/检查SHA；不实际合并红提交

#### Scenario: 远程无权限
- **GIVEN** 执行者仅有本仓库目标的只读身份，未获远程写授权，或只读GitHub API返回403/404不可区分资源
- **WHEN** 核查run与main保护
- **THEN** 保存脱敏状态/request-id，标NOT_VERIFIED；不猜测权限、不写保护/推送/合并，本地A段可独立继续

### Requirement: 另一机器验收与最终冻结

系统 SHALL 另一人/另一机器真实操作独立于内部自动化；C段制品必须等待3.2/3.3/3.5共同代码冻结，不以3.3受限签收代替。 对应R031/R045/R060。

#### Scenario: 独立机器四步
- **GIVEN** 另一位真实操作者在另一机器使用本轮A/B合成账号，C段及共同冻结SHA已获批准，另一机器/操作者真实就绪，仅合成数据
- **WHEN** 按README从零启动并执行登录、202、pending/running/succeeded、跨班404及SEC03/04
- **THEN** 三组绿，四步与403/无写入断言通过；记录机器/操作者/时间/版本原件，Codex不代署真人

#### Scenario: 冻结未满足
- **GIVEN** 本仓库发布负责人尚不能确认共同代码冻结，3.5代码尚未完成或3.2/3.3补验引入新代码，未有共同冻结SHA
- **WHEN** 申请最终制品晋级
- **THEN** C段BLOCKED，不把A/B准备制品标最终发布；源变化后按受影响范围重验且保留旧证据

### Requirement: 完整回归与按提交修复

系统 SHALL 交付改造不得改变既有四技能/授权/异步/降级/观测；故障必须回提交与流水线修复，不在运行容器手改。 对应R031/R042/R066。

#### Scenario: 回归及制品来源
- **GIVEN** 独立验收职责持有本轮A/B账号和隔离夹具，获准实施仅delivery-pipeline，当前业务仅合成数据
- **WHEN** 执行原完整BASE、Go、真实MySQL/Qdrant、Playwright、异步、33及16场景、strict/结构及新交付场景
- **THEN** 原全部必需技术门禁0并有源SHA/原件；S11外部缺项仍独立NOT_VERIFIED，不能伪称全课程/全66完成

#### Scenario: 发现运行故障
- **GIVEN** 本轮隔离部署的实施执行者已有故障与旧成功制品对照，受控隔离部署发生配置/制品错误，旧成功实例/卷可保留
- **WHEN** 提交修复并对新SHA重跑原门禁和交付链
- **THEN** 无手改容器、无删除旧卷、无真实凭据入库；新run/SHA/digest与恢复实例一致，保留首次失败与最终复验
