# auth-upload Specification

## Purpose

规定登录、角色、材料上传入库、预置数据和 Compose/Web 发布行为。本 change 修改登录限流、上传格式与异步索引、六服务部署、预置数据夹具和 Web 视觉；未列出的既有条款继续有效。

## MODIFIED Requirements

### Requirement: 用户登录

教师与学生 MUST 能登录并获得服务端会话。未登录访问受保护接口 MUST 返回 401，响应体 MUST NOT 含材料标题、正文或磁盘路径。账号不存在、口令错误和限流 MUST 同状态码与响应体。登录成功 MUST 作废旧会话并换发新会话标识；登出 MUST 删除服务端会话行，使旧 Cookie 失效。失败次数 MUST 以 `(username,trusted_ip)` 持久化到 `login_failures`，API 重启 MUST NOT 清零。`trusted_ip` MUST 只取 Nginx 覆盖的 `X-Real-IP`，且仅当直接对端属于 `10.0.0.0/8`、`172.16.0.0/12`、`192.168.0.0/16`、`127.0.0.0/8` 时采用；否则 MUST 用连接地址。`X-Forwarded-For` 任何一段 MUST NOT 作为计数键。达到 `LOGIN_FAIL_THRESHOLD` 后锁定 `LOGIN_LOCK_MINUTES` 分钟；锁定期内即使口令正确 MUST 仍返回同形 401。锁定到期后 MUST 清除该键计数。

#### Scenario: 教师与学生登录成功

- **GIVEN** 数据库已按 README 完成种子初始化
- **WHEN** 使用 `teacher_a` 或 `student_a1` 的正确口令调用 `POST /api/login`
- **THEN** 响应状态为 200，并设置 `HttpOnly`、`SameSite=Lax` 的会话 Cookie
- **AND** `GET /api/me` 返回的 `role` 与 `class_name` 与该账号的预置身份一致

#### Scenario: 错误密码与不存在账号同形

- **GIVEN** `teacher_a` 存在，`no_such_user` 不存在
- **WHEN** 分别使用不存在的用户名、以及存在用户的错误口令调用 `POST /api/login`
- **THEN** 两次响应的状态码都是 401，响应体相同
- **AND** 都不包含「用户不存在」或「密码错误」这类可区分文案

#### Scenario: 未登录访问受保护接口

- **GIVEN** 客户端没有会话 Cookie，也没有 Bearer 令牌
- **WHEN** 调用 `GET /api/materials`
- **THEN** 响应状态为 401，`error=unauthorized`
- **AND** 响应体不含任一预置材料的标题或正文

#### Scenario: 登出后旧 Cookie 失效

- **GIVEN** 用户已登录并持有有效 Cookie
- **WHEN** 调用 `POST /api/logout`，再用登出前的 Cookie 调用 `GET /api/me`
- **THEN** 第二次响应状态为 401
- **AND** 服务端不再保留该会话行

#### Scenario: 限流响应与口令错误同形

- **GIVEN** 同一用户名和真实来源 IP 的失败次数达到 `LOGIN_FAIL_THRESHOLD`
- **WHEN** 再使用正确口令调用 `POST /api/login`
- **THEN** 响应仍为 401，响应体与口令错误时相同
- **AND** 不签发会话 Cookie

#### Scenario: 重启后仍锁定

- **GIVEN** `teacher_a` 连续失败 5 次，`login_failures` 中 `locked_until` 未过期
- **WHEN** 重启 api 后用正确口令登录
- **THEN** 响应仍为 401，响应体与错误口令相同
- **AND** `login_failures` 中该键仍存在，`fail_count` 没有清零

#### Scenario: 伪造代理头不能换身份

- **GIVEN** 攻击者从同一真实 IP 发起登录请求
- **WHEN** 每次失败都更换 `X-Forwarded-For` 的第一段，连续失败 5 次
- **THEN** 第 6 次使用正确口令仍返回 401
- **AND** `login_failures` 中只按真实 IP 累计，不出现伪造 IP 的行

#### Scenario: 锁定到期后可登录

- **GIVEN** `teacher_a` 的锁定时间已过
- **WHEN** 使用正确口令登录
- **THEN** 响应 200，签发新 Cookie
- **AND** 该 `(username,trusted_ip)` 的 `fail_count` 被清除

### Requirement: 角色权限

系统 MUST 只承认会话中的 `teacher` 与 `student` 两种角色。教师 MUST 可以上传、批量上传、重命名、打标签、编辑、替换、删除、恢复、彻底删除和重建索引本班材料。学生调用上述任一写接口 MUST 返回 403，且材料表、版本表、知识库表、标签表、切片表和上传目录都 MUST NOT 发生变化。学生 MUST 可以读取本班未删除材料、检索、问答、记录自己的进度和收藏。客户端自行声明的角色 MUST NOT 被采信。

#### Scenario: 学生上传被拒绝

- **GIVEN** `student_a1` 持有有效会话
- **WHEN** 调用 `POST /api/materials` 提交一份合法 `.md` 文件
- **THEN** 响应状态为 403，`error=forbidden`
- **AND** 材料表行数、版本表行数、知识库表行数和上传目录中的文件数与调用前相同

#### Scenario: 教师上传被允许

- **GIVEN** `teacher_a` 持有有效会话
- **WHEN** 上传一份非空 UTF-8 的 `.md` 或 `.txt`
- **THEN** 响应状态为 201，响应体含新材料的 id、标题、`version=1` 和 `index_status=pending`
- **AND** 本班列表能查到该标题

#### Scenario: 学生可以读取本班材料

- **GIVEN** `student_a1` 持有有效会话
- **WHEN** 请求本班材料列表、详情和原文件
- **THEN** 三个请求都成功
- **AND** 学生界面不提供上传入口；该限制不代替上面的 403

#### Scenario: 学生调用全部教师写接口被拒绝

- **GIVEN** `student_a1` 持有有效会话，本班材料 id=1
- **WHEN** 依次调用 batch、PATCH、DELETE、restore、purge、`PUT content`、`POST file` 和 reindex
- **THEN** 每个请求都返回 403 和 `{"error":"forbidden"}`
- **AND** 上述表和上传目录的计数与调用前相同

#### Scenario: 客户端声明角色无效

- **GIVEN** `student_a1` 持有有效会话
- **WHEN** 在请求体或 Header 中写入 `role=teacher`
- **THEN** 服务端仍按会话中的学生角色处理，写接口返回 403
- **AND** `GET /api/me` 返回的 `role` 仍是 `student`

### Requirement: 材料上传与知识库入库

上传成功时 MUST 写入原文件，并在同一事务插入 `materials`、`material_versions`(v1) 和 `knowledge_entries`。扩展名白名单 MUST 为 `.txt`、`.md`、`.pdf`、`.docx`、`.pptx`；扩展名 MUST 小写归一后匹配。`.txt`/`.md` MUST 是 UTF-8；PDF MUST 以 `%PDF-` 开头；DOCX/PPTX MUST 是合法 ZIP，条目 ≤2000、解压后 ≤100 MiB；加密、损坏或无文字 MUST 返回 400。PDF 抽取 MUST 在请求内完成，超时 10 秒、正文 ≤2,000,000 字符；DOCX 标题样式 MUST 转为 Markdown 标题，页或幻灯片边界 MUST 写入 `knowledge_entries.page_table`。单文件超 `MAX_UPLOAD_BYTES` 或批量总大小超 20 MiB MUST 返回 413。提交后 MUST 入队并返回 201；失败 MUST NOT 留下行或未关联文件；存储名 MUST 由服务端生成。

#### Scenario: 上传后知识库与列表可查

- **GIVEN** `teacher_a` 持有有效会话
- **WHEN** 上传一份含正文的合法 `.md`
- **THEN** 响应 201，含 `id`、`title`、`version=1` 和 `index_status=pending`
- **AND** 本班 `GET /api/materials` 出现新标题
- **AND** `GET /api/materials/{id}` 返回的正文与文件内容一致，且归属该教师的班级
- **AND** 响应不含磁盘绝对路径

#### Scenario: 非法扩展名不留残留

- **GIVEN** `teacher_a` 持有有效会话
- **WHEN** 上传扩展名为 `.exe` 的文件，或文件名为 `notes.md.exe`
- **THEN** 响应状态为 400，`error=invalid_file`
- **AND** 材料表、版本表、知识库表和上传目录都没有新增记录或文件

#### Scenario: 超限与非法内容不留残留

- **GIVEN** `teacher_a` 持有有效会话
- **WHEN** 上传超过 `MAX_UPLOAD_BYTES` 的文件，或上传非 UTF-8 内容
- **THEN** 超限响应为 413，非法内容响应为 400
- **AND** 四张表和上传目录都没有新增残留

#### Scenario: 本班学生可见且其他班不可见

- **GIVEN** A 班教师刚上传一份材料，切片尚未 ready
- **WHEN** 同班学生刷新列表，其他班用户按 id 访问该材料
- **THEN** 同班学生能在列表中看到该标题并下载原文件
- **AND** 其他班用户得到 404

#### Scenario: 上传成功后本班可检索正文

- **GIVEN** 教师上传成功且该材料 `index_status=ready`
- **WHEN** 本班用户用原文中的词做 `keyword` 检索
- **THEN** `hits` 含该材料
- **AND** 其他班用户用同一词检索时 `hits` 不含该材料

#### Scenario: 扫描件被当场拒绝

- **GIVEN** `teacher_a` 持有有效会话，准备一份只有图片、没有可复制文字的 PDF
- **WHEN** 调用 `POST /api/materials`
- **THEN** 响应 400，`error=scanned_pdf`
- **AND** 材料、版本、知识库、文件和切片都没有新增

#### Scenario: 伪造文件头被拒绝

- **GIVEN** 一个扩展名为 `.pdf` 但内容不是以 `%PDF-` 开头的文件
- **WHEN** 教师上传该文件
- **THEN** 响应 400，`error=invalid_file`
- **AND** 上传目录没有新文件

#### Scenario: 加密或损坏的 Office 文件被拒绝

- **GIVEN** 一个不是 ZIP 的 `.docx`、ZIP 内 XML 损坏的 `.pptx`，或设置了打开口令的 `.docx`
- **WHEN** 教师上传该文件
- **THEN** 不是 ZIP 的返回 400 `error=invalid_archive`；XML 损坏的返回 400 `error=invalid_file`；加密的返回 400 `error=encrypted_office`
- **AND** 不执行 XML 解析，不留下文件和数据库行

#### Scenario: 加密 PDF 被拒绝

- **GIVEN** 一份设置了打开口令的 `.pdf`
- **WHEN** 教师上传该文件
- **THEN** 响应 400，`error=encrypted_pdf`
- **AND** 不写入材料、版本、知识库、文件或切片

#### Scenario: 事务失败不留残留

- **GIVEN** 上传流程已写完文件，但插入 `knowledge_entries` 时数据库返回错误
- **WHEN** 教师重试同一文件
- **THEN** 第一次响应 503，材料表、版本表和知识库表没有新行，上传目录没有遗留文件
- **AND** 重试成功后只产生一条材料和一条 v1 记录

#### Scenario: PDF 页码与 PPT 幻灯片号

- **GIVEN** 一份 3 页 PDF 和一份 4 张幻灯片的 PPTX
- **WHEN** 教师分别上传并等待索引 ready
- **THEN** `knowledge_entries.page_table` 记录每页或每张幻灯片的起止码点
- **AND** 检索命中的 PDF 带 `start_page/end_page`，PPT 带 `start_slide/end_slide`，值与原文位置一致

#### Scenario: DOCX 标题转为 Markdown

- **GIVEN** 一份含「第一章」标题样式的 `.docx`
- **WHEN** 教师上传并等待索引 ready
- **THEN** `knowledge_entries.body` 中该标题以 `# 第一章` 形式出现
- **AND** 详情 `outline` 能返回该标题的 `level=1` 和原文码点 `offset`
- **AND** 材料 `index_status=ready`

#### Scenario: 解压后超过 100 MiB 被拒绝

- **GIVEN** 一份 `.docx` 的 ZIP 条目总解压大小超过 100 MiB
- **WHEN** 教师上传该文件
- **THEN** 响应 400，`error=archive_too_large`
- **AND** 不写入文件、材料、版本或知识库行

#### Scenario: 抽取正文超过 2,000,000 字符被拒绝

- **GIVEN** 一份抽取后正文超过 2,000,000 字符的 PDF
- **WHEN** 教师上传该文件
- **THEN** 响应 400，`error=extract_too_large`
- **AND** 不写入文件、材料、版本或知识库行

#### Scenario: PDF 抽取超过 10 秒被拒绝

- **GIVEN** `pdftotext` 处理某 PDF 超过 10 秒
- **WHEN** 教师上传该文件
- **THEN** 响应 400，`error=extract_timeout`
- **AND** 子进程被终止，不留下文件和数据库行

#### Scenario: 批量总大小超过 20 MiB 返回 413

- **GIVEN** `teacher_a` 已登录，单文件都未超过 `MAX_UPLOAD_BYTES`
- **WHEN** 批量提交的文件总大小超过 20 MiB
- **THEN** 响应 413，`error=payload_too_large`
- **AND** 材料表、版本表和上传目录都没有新增

### Requirement: 预置核心数据

系统 MUST 建立班级、用户、讲义、作业、助手、技能六类表，以及材料、知识库和会话表。初始化 MUST 写入班级 A 与 B、用户 `teacher_a`、`student_a1`、`student_b1`，以及标题可区分的两班材料。种子 MUST 幂等：重复启动不得复制用户或材料，也不得覆盖启动之后新上传的内容。种子口令 MUST 来自环境变量并以 bcrypt 存储。`teacher_b` MUST NOT 是生产种子或 `db.Seed` 输出，只是测试夹具：由测试脚本在 B 班用 `INSERT ... SELECT` 复制 `teacher_a` 的 bcrypt 哈希创建，测试结束删除其会话和用户。

#### Scenario: 种子数据满足双班与用户

- **GIVEN** 按 README 完成首次启动
- **WHEN** 查询数据库
- **THEN** 存在班级 A 与 B
- **AND** `teacher_a` 是 A 班教师，`student_a1` 是 A 班学生，`student_b1` 是 B 班学生
- **AND** 用户口令字段是 bcrypt 哈希，不是配置中的明文

#### Scenario: 两班材料标题可区分

- **GIVEN** 种子初始化完成
- **WHEN** 分别以 A 班和 B 班用户搜索预置标题
- **THEN** A 班能查到「A班-函数单调性讲义」，查不到「B班-牛顿定律笔记」
- **AND** B 班能查到「B班-牛顿定律笔记」，查不到「A班-函数单调性讲义」

#### Scenario: 六类核心表已创建

- **GIVEN** 初始化结束
- **WHEN** 查看表清单
- **THEN** `classes`、`users`、`handouts`、`assignments`、`assistants`、`skills` 都存在
- **AND** 材料、知识库和会话表也存在

#### Scenario: 重复启动不复制种子

- **GIVEN** api 已启动并写入种子
- **WHEN** api 进程再次启动
- **THEN** `users` 仍只有上述三个预置账号各一行
- **AND** 两个预置材料的标题和正文不被改写，教师后来上传的材料仍然还在

#### Scenario: teacher_b 夹具按需创建

- **GIVEN** 干净 Compose 已完成种子初始化
- **WHEN** 查询 `users`，再运行测试夹具创建 `teacher_b`
- **THEN** 初始查询没有 `teacher_b`
- **AND** 夹具创建后 `teacher_b` 是 B 班教师，口令哈希与 `teacher_a` 相同
- **AND** 测试结束后该用户及其会话被删除，种子表恢复三个账号

#### Scenario: teacher_b 夹具执行跨班检查

- **GIVEN** 测试夹具已创建 `teacher_b` 并登录
- **WHEN** 请求 A 班材料 id=1
- **THEN** 响应 404，与不存在 id 的响应相同
- **AND** `teacher_b` 的本班列表正常返回 B 班材料

### Requirement: Docker Compose 部署与健康检查

标准启动方式 MUST 是 Docker Compose 的 web、api、db、qdrant、rabbitmq、worker 六个服务。只有 web MUST 映射宿主端口；db、qdrant、rabbitmq、worker MUST NOT 映射宿主端口。worker MUST 有健康检查，RabbitMQ MUST 有健康检查；worker MUST 在 RabbitMQ 健康后启动。`GET /live` MUST 不要求登录，且 MUST NOT 访问 MySQL、Qdrant、RabbitMQ、嵌入或对话网关。`GET /health` MUST 不要求登录，检查 MySQL ping、Qdrant 可达和嵌入配置；全部通过返回 200，任一失败返回 503。数据库不可用时，业务接口 MUST 返回 503，而不是 401。`docker compose down` 之后再 `up`（不带 `-v`）MUST 保留已上传的数据、版本和 RabbitMQ 持久消息。api 镜像 MUST 包含 `pdftotext`。

#### Scenario: Compose 启动后可访问

- **GIVEN** 已从 `.env.example` 复制并填好变量
- **WHEN** 执行 `docker compose up --build -d --wait`
- **THEN** web、api、db、qdrant、rabbitmq、worker 六个服务都启动
- **AND** 浏览器可以打开 web 端口上的登录页
- **AND** 未登录 `GET /live` 返回 200 且响应体表示进程存活
- **AND** `GET /health` 返回 200 `{status:"ready"}`

#### Scenario: 数据库端口不对外

- **GIVEN** Compose 配置已生效
- **WHEN** 查看 `docker compose config` 并在宿主上连接 MySQL、Qdrant、RabbitMQ 和 worker 默认端口
- **THEN** db、qdrant、rabbitmq 和 worker 服务都没有 `ports` 映射
- **AND** api 容器环境中没有 MySQL 管理员口令

#### Scenario: 数据库停止时健康检查与业务接口分离

- **GIVEN** web 和 api 正在运行
- **WHEN** 停止 db 容器后访问 `/live`、`/health` 和 `GET /api/materials`
- **THEN** `/live` 仍返回 200
- **AND** `/health` 返回 503，`checks.db=false`
- **AND** 材料接口返回 503，而不是 401

#### Scenario: 重建容器后数据仍在

- **GIVEN** 教师已上传一份材料并产生版本和阅读进度
- **WHEN** 执行 `docker compose down` 再 `docker compose up -d`，且不使用 `-v`
- **THEN** 同一账号再次登录后仍能在列表中看到该材料
- **AND** 材料的版本和阅读进度仍在

#### Scenario: api 镜像包含 PDF 抽取工具

- **GIVEN** Compose 已启动
- **WHEN** 执行 `docker compose exec api pdftotext -v`
- **THEN** 命令以 0 退出并输出版本信息
- **AND** 上传 PDF 的路径可以完成抽取

#### Scenario: worker 与 RabbitMQ 健康检查

- **GIVEN** Compose 已启动
- **WHEN** 查看 `docker compose ps`，再停止 rabbitmq
- **THEN** rabbitmq 与 worker 都有健康检查状态
- **AND** rabbitmq 停止后 worker 健康检查变为 unhealthy
- **AND** web 的登录页和 `/live` 不受影响

#### Scenario: 停止 worker 批改任务不丢

- **GIVEN** worker 已停止，RabbitMQ 与数据库正常
- **WHEN** 学生提交并请求批改，再启动 worker
- **THEN** 批改请求返回 202，任务保持 pending
- **AND** worker 启动后消费消息并变为 succeeded，无需重新提交

#### Scenario: RabbitMQ 停止时批改任务保持 pending

- **GIVEN** RabbitMQ 已停止，api 与数据库正常
- **WHEN** 学生请求批改，再启动 RabbitMQ
- **THEN** 请求返回 202，任务和 outbox 保持 pending
- **AND** RabbitMQ 恢复后 outbox 自动补投，worker 最终完成批改

### Requirement: Web 行为与安全

前端 MUST 提供登录页和材料页。刷新后身份 MUST 以 `GET /api/me` 为准。收到 401 时 MUST 回到登录页。上传入口是否显示 MUST 只取决于 `/api/me` 的角色。材料正文 MUST 以 Markdown 渲染，且材料中的脚本 MUST NOT 被执行。网页端 MUST 只依赖 `HttpOnly` Cookie 维持会话，MUST NOT 把令牌写入 `localStorage` 或 `sessionStorage`。`POST /api/login` MAY 返回 Bearer 令牌供 curl 和验收脚本使用，但前端 MUST NOT 读取或保存该字段。正式页面 MUST NOT 包含演示用的 `class_id: 999` 或客户端伪造的 `system` 消息。响应 MUST 设置 CSP：`default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'`。

#### Scenario: 刷新后以服务端会话恢复身份

- **GIVEN** 已登录用户刷新材料页
- **WHEN** 页面加载
- **THEN** 页面调用 `GET /api/me`
- **AND** 不读取 localStorage 中的角色来决定上传入口

#### Scenario: 401 回到登录页

- **GIVEN** 会话已失效
- **WHEN** 材料页收到 401
- **THEN** 页面进入登录页
- **AND** 不继续展示材料标题

#### Scenario: Markdown 不执行脚本

- **GIVEN** 材料正文包含 `<script>alert(1)</script>`
- **WHEN** 打开材料详情
- **THEN** 详情区把它显示为文本
- **AND** 浏览器不执行该脚本

#### Scenario: 网页不保存令牌

- **GIVEN** 用户通过网页登录成功
- **WHEN** 检查浏览器 `localStorage` 和 `sessionStorage`
- **THEN** 不存在 `campusclaw_token` 或任何 Bearer 令牌
- **AND** 只允许存在 `campusclaw-theme`、`campusclaw-view` 和 `campusclaw.draft.*` 键

#### Scenario: 脚本仍可用 Bearer

- **GIVEN** 验收脚本调用 `POST /api/login`
- **WHEN** 响应返回 `token`
- **THEN** 脚本可以带 `Authorization: Bearer <token>` 调用 `GET /api/me`
- **AND** 网页端代码没有读取该字段

#### Scenario: 正式页面无伪造字段

- **GIVEN** 前端已构建
- **WHEN** 检查构建产物和源码
- **THEN** 不存在 `class_id: 999` 和客户端构造的 `system` 消息
- **AND** `verify.py` 仍可以使用这些测试输入，但它们不进入正式页面

#### Scenario: 安全响应头

- **GIVEN** web 服务已启动
- **WHEN** 请求任意页面
- **THEN** 响应含上面规定的 CSP 和 `X-Content-Type-Options: nosniff`
- **AND** 响应不含服务器版本或框架版本

### Requirement: Web 视觉与交互

材料页 MUST 使用北大红色作为主色，并提供浅色与深色主题、列表与网格两种视图、仅限本班的搜索、Command 或 Ctrl 加 K 的命令面板、教师上传进度，以及操作结果提示。现有 `/assignments` 作业页和 `/task-audit` 任务审计页 MUST 保留，不得被材料库页面替换或禁用。布局在窄屏上 MUST 仍可完成登录、查看、上传和打开现有作业页。

#### Scenario: 本班搜索不返回其他班

- **GIVEN** A 班用户已登录，B 班有标题含「牛顿定律」的材料
- **WHEN** 在搜索框输入「牛顿定律」
- **THEN** 列表为空或不含该标题
- **AND** 请求打到带会话班级过滤的列表接口

#### Scenario: 主题、视图和命令面板可用

- **GIVEN** 已登录用户
- **WHEN** 切换深色主题、切换网格视图，并按下 Command+K 或 Ctrl+K
- **THEN** 主题和视图发生变化
- **AND** 命令面板打开，且其中不包含切换到其他班级的命令

#### Scenario: 教师看到上传进度

- **GIVEN** `teacher_a` 已登录
- **WHEN** 选择一份合法文件上传
- **THEN** 页面显示该文件的上传进度
- **AND** 成功或失败都有可见提示

#### Scenario: 现有作业与任务审计入口保留

- **GIVEN** 已登录用户
- **WHEN** 打开 `/assignments` 和 `/task-audit`
- **THEN** 两个现有页面都正常渲染
- **AND** 主题、导航和窄屏布局仍可用
- **AND** 不显示「本阶段未开放」
