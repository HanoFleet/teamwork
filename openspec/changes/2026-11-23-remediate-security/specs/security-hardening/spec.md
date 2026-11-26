# security-hardening

## ADDED Requirements

### Requirement: 配置写入的单次CSRF凭证
Cookie会话继续使用HttpOnly、SameSite=Lax；Bearer仅供curl/验收脚本，网页不保存Bearer。登录保持Origin校验且无需已登录CSRF；普通读取不消费凭证。现有会话csrf_token不是一次性值，不追认为合格。系统 SHALL 对Cookie认证的PATCH /api/skills/{key}及PATCH /api/assistants/{id}同时要求现有X-CSRF-Token、同源检查和X-CSRF-Nonce；其他既有写接口维持原会话token合同。Phase2.3按已授权合同实施。

#### Scenario: 签发与正常修改
- **GIVEN** A班教师有Cookie及会话token，grade存在
- **WHEN** 同源GET /api/csrf-nonce?method=PATCH&path=/api/skills/grade，随后携带返回nonce修改description
- **THEN** GET返回200，nonce为64位随机十六进制，expires_in=60；PATCH200，恰1次修改和success审计，与nonce消费同事务提交

#### Scenario: 重放与并发
- **GIVEN** 同一会话取得绑定PATCH和grade路径的nonce
- **WHEN** 连续2次或并发2次提交同一nonce
- **THEN** 恰1请求200且消费成功，另一请求403 csrf_invalid，配置只更新1次，拒绝审计denied；网络丢失响应后重试也403，客户端不得静默重用

#### Scenario: 缺令牌与跨站
- **GIVEN** 教师Cookie有效且配置基线已保存
- **WHEN** 缺X-CSRF-Nonce的实际PATCH，或跨origin带token/nonce请求配置修改
- **THEN** 403 csrf_invalid，配置字段及updated_at不变；Origin不等于一次性消费的证明

#### Scenario: 外页表单与SameSite
- **GIVEN** 教师Cookie已存在，另一站点可加载恶意HTML表单
- **WHEN** 浏览器向/api/skills/grade发送跨站POST表单，再同站异源fetch PATCH缺nonce
- **THEN** POST405且无业务变化，PATCH如Cookie被浏览器阻止则401、若携带有效Cookie则403；分别记录Cookie是否发送和拒绝原因，不能把405当作单次令牌验证；Cookie设置含HttpOnly和SameSite=Lax
- **AND** 浏览器跨源PATCH若先被CORS预检阻断，记录OPTIONS实际状态和PATCH未发出，不冒称PATCH403；独立HTTP客户端另发真实Cookie PATCH验证403和数据库不变，nonce重放仍须独立验证

#### Scenario: 绑定过期与签发授权
- **GIVEN** A1、教师与双班助手均存在，过期/错会话/错路径nonce已准备
- **WHEN** 匿名签发、非法method=GET签发、学生请求教师配置及跨班助手修改
- **THEN** 依次401、400 invalid_request、403 forbidden、与不存在ID同形404，模型调用0；过期60秒或错绑定nonce返回403且不消费其他有效nonce
- **AND** 签发GET本身缺会话CSRF头或跨站元数据403；每会话最多20个有效未消费nonce，第21次429 rate_limited且不新增有效值

#### Scenario: 事务失败
- **GIVEN** 教师持有正确nonce，提交配置事务时注入DB不可达
- **WHEN** 执行合法PATCH
- **THEN** 503 unavailable，配置与消费标志均回滚；恢复后该nonce未过期可成功1次；失败审计不含token/nonce

### Requirement: 完整标题浏览器安全处理
系统 SHALL 原样测试完整标题<script>alert(1)</script>，不缩短、不追加后缀替代。显示标题与存储文件名分离；上传file仍用安全lesson.md，独立title字段1..255码点承载原完整输入，未传title保留当前文件名派生兼容路径。title仅文本不用于存储路径，拒绝全空白/无效UTF8/多值输入，不修剪合法原值。Phase2.3实现该已授权字段。

#### Scenario: 完整标题上传渲染
- **GIVEN** 教师本班会话、合法lesson.md文件及title原完整输入存在
- **WHEN** 真实multipart上传file与title后打开/materials，截取网络响应、page.content和DOM
- **THEN** 上传201，DOM textContent严格等于原输入；HTML含&lt;script&gt;alert(1)&lt;/script&gt;；该材料节点不存在script子节点；无dialog且执行哨兵未变；保存截图、DOM/HTML、trace和无敏感网络摘要。JSON转义或无弹窗单独不算PASS

#### Scenario: 非法标题
- **GIVEN** 教师会话有正确CSRF字段
- **WHEN** 上传title为空或256码点
- **THEN** 400 invalid_request，materials/knowledge_entries/上传文件数不增；学生同请求403；不支持title时应记FAIL而非改测试输入

### Requirement: 全载体密钥扫描失败关闭
系统 SHALL 扫描当前已跟踪及未忽略源码、Git全部可达refs的完整tree/blob（含根提交、已删文件、md/example）、工作树与暂存区diff新增行、frontend/dist构建产物、隔离镜像所有层与运行日志。匹配SESSION_SECRET、DB/MYSQL/SEED口令、CHAT_API_KEY、EMBEDDING_API_KEY、RABBITMQ_DEFAULT_PASS及含凭据的RABBITMQ_URL、常见Bearer/API凭据模式；只豁免明确占位符或有范围/原因的虚构夹具，不跳过整个文档目录。每载体报告扫描数、覆盖和退出码；原值禁止输出。

#### Scenario: 虚构凭据历史与diff
- **GIVEN** 临时Git库仅含虚构凭据，根提交A加入md/example假值、B删除，工作树/暂存区另有假值
- **WHEN** 运行扫描器覆盖历史、源码及两类diff新增行
- **THEN** 每种命中退出1，输出键类型、路径/commit/行及计数，无假值原文；干净占位符库退出0；测试不使用真实密钥

#### Scenario: 读取与工具异常
- **GIVEN** 必要历史对象或构建/日志路径不可读、工具命令不存在
- **WHEN** 执行要求包含故障载体的扫描
- **THEN** 非0（合同exit2用于检查错误）；缺失范围标NOT_VERIFIED或BLOCKED，禁止0命中+exit0；不读取生产凭据来验证

#### Scenario: 日志与产物覆盖
- **GIVEN** frontend/dist、隔离镜像层和运行日志各含1个虚构标记凭据
- **WHEN** 逐载体扫描再用干净对照复测
- **THEN** 每污染载体exit1且命中计数>=1，对照exit0；真实密钥命中只暂停并交所有者，不自动轮换/重写历史

#### Scenario: 语法误报与精确例外隔离
- **GIVEN** R013/R029/R033原始73条候选有稳定C001到C073证据索引，源码/历史/产物均保留
- **WHEN** 开发侧按真实格式解码Python与JSON并逐条核对来源，测试侧用独立CLI临时仓库复测
- **THEN** 73条均有来源SHA256、规则/指纹、重复关系、分类、依据和复测；有效源码中的常量赋值/字典/参数、转义字符串、f-string固定凭据片段仍退出1，解析失败不跳过原文；空值及纯运行时变量表达式不作为静态凭据
- **AND** 例外只匹配已确认的scope/path/rule/值指纹且2026-12-23后失效，换路径/范围/值仍命中；新虚构凭据和读取失败分别退出1/2；未知风险继续阻断，禁止调用外部服务认证候选

#### Scenario: 原始候选与资产收口
- **GIVEN** 所有无风险例外有精确依据，镜像和日志来源SHA明确，原始73条结果未覆盖
- **WHEN** 重新扫描当前源码、完整可达历史、diff/暂存新增行、真实构建产物、日志和镜像全部层并执行现场Go/npm审计
- **THEN** 仅当所有范围成功、未决阻断数0且审计完成时资产子门禁退出0；任何剩余候选退出1、缺目标或工具失败退出2；完整HTTP双门禁仍留Phase2.3，不以本次资产通过替代

### Requirement: 现场依赖审计
系统 SHALL 使用Go1.26.11及govulncheck1.9.0实扫当前模块；npm对frontend和frontend/e2e各锁文件实扫，high/critical必须0。保存工具版本、目标SHA、go.sum/lock哈希及漏洞库更新时间。离线旧snapshot不能让当前门禁PASS。

#### Scenario: 现场成功与网络失败
- **GIVEN** 隔离工具已恢复且依赖锁定
- **WHEN** 先连接官方漏洞库并实际扫描，再在隔离工具中模拟库不可达
- **THEN** 成功时Go无通报且两npm高危/严重0才exit0；网络失败、工具缺失或扫描未完成必须非0，旧报告只作历史

## MODIFIED Requirements

### Requirement: CSRF 与同源校验

登录和 `GET /api/me` MUST 为当前会话发放会话绑定 CSRF token（不是单次消费凭证）；Cookie 认证的 POST/PUT/PATCH/DELETE MUST 带 `X-CSRF-Token`，缺失或不匹配 MUST 返回 403。Bearer 认证 MUST 免 token。Origin/Referer 存在且主机与请求 Host 不同 MUST 返回 403；登录同样校验 Origin。token MUST NOT 写入 URL、localStorage 或日志。

#### Scenario: 登录发放 token

- **GIVEN** `student_a1` 使用正确口令
- **WHEN** 调用 `POST /api/login`
- **THEN** 响应 200，`csrf_token` 为 64 位十六进制，Cookie 仍为 HttpOnly/SameSite=Lax
- **AND** 随后 `GET /api/me` 返回同一 `csrf_token`

#### Scenario: 无 token 被拒

- **GIVEN** 一个已登录的 Cookie 会话
- **WHEN** 不带 `X-CSRF-Token` 对该会话发 `PATCH /api/skills/grade`
- **THEN** 响应 403 `csrf_invalid`
- **AND** 技能数据和审计计数之外的业务数据不变

#### Scenario: 跨源 Origin 被拒

- **GIVEN** 一个有效 Cookie 和有效 CSRF token
- **WHEN** 请求带 `Origin: https://evil.example`
- **THEN** 响应 403，业务数据不变
- **AND** 审计表记录 `csrf.check` 的 denied 行

#### Scenario: Bearer 免 token

- **GIVEN** 教师通过登录获得 Bearer token
- **WHEN** 不带 `X-CSRF-Token`、只用 `Authorization: Bearer` 调用教师写接口
- **THEN** 请求不因 CSRF 被拒
- **AND** 仍按角色和班级规则判定

#### Scenario: 正确 token 放行

- **GIVEN** 教师有有效 Cookie、会话 CSRF token、同源 Origin 和本delta规定的有效单次nonce
- **WHEN** 带 `X-CSRF-Token` 调用 `PATCH /api/skills/grade`
- **THEN** 响应 200，技能字段更新
- **AND** 审计表出现 success 行


配置PATCH另须遵守本delta“配置写入的单次CSRF凭证”；非配置写接口维持原会话token保护。Origin与SameSite均不替代单次nonce。
