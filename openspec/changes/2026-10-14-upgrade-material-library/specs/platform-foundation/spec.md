# platform-foundation Specification

## Purpose

规定本 change 所有能力共用的底座：六服务 Compose、可升级数据库、页面壳层、快捷搜索与统一反馈、索引与嵌入配置。日志、存活/就绪检查和优雅停机沿用已归档的 `2026-10-28-establish-platform-foundation`，本 change 不重写。

## MODIFIED Requirements

### Requirement: 可复现启动与配置外置

仓库 MUST 能用 Docker Compose 的 web、api、db、qdrant、rabbitmq、worker 六个服务启动；只有 web MUST 映射宿主端口，worker 与 RabbitMQ MUST 配置健康检查。`GET /live` MUST 在进程监听后 2 秒内返回 200。`.env.example` MUST 只写键名和占位值；`APP_VERSION`、`SHUTDOWN_TIMEOUT_SECONDS`、`SESSION_SECRET`、数据库口令、种子口令、RabbitMQ 口令和现有检索/批改配置 MUST 为必填，缺失或越界时 api MUST 非零退出且不监听端口，MUST NOT 使用默认密钥或默认版本。`SHUTDOWN_TIMEOUT_SECONDS` MUST 为 1 至 30 的整数。

#### Scenario: 干净克隆一条命令启动

- **GIVEN** 干净克隆的仓库、已按 `.env.example` 填好本机 `.env`、Docker Compose 可用
- **WHEN** 执行 `docker compose up --build -d --wait`
- **THEN** web、api、db、qdrant、rabbitmq、worker 六个服务都启动，api、db、qdrant、rabbitmq、worker healthy
- **AND** 只有 web 发布宿主端口
- **AND** 2 秒内 `GET /live` 返回 200 `{status:"ok",version,time}`，响应版本等于 `.env` 的 `APP_VERSION`

#### Scenario: 缺失或越界配置启动失败

- **GIVEN** 其他配置有效
- **WHEN** 删除 `APP_VERSION`，或把 `SHUTDOWN_TIMEOUT_SECONDS` 设为 `0` 或 `31`，启动 api
- **THEN** 进程非零退出且不监听端口
- **AND** 日志只指出配置键，不输出原始秘密值

#### Scenario: 端口只暴露 web

- **GIVEN** Compose 配置已渲染
- **WHEN** 查看 `docker compose config`
- **THEN** `db`、`qdrant`、`rabbitmq`、`worker`、`api` 都没有 `ports`
- **AND** `web` 有且只有一个宿主端口映射

#### Scenario: worker 与 RabbitMQ 健康检查

- **GIVEN** Compose 已启动
- **WHEN** 查看 `docker compose ps`，再停止 rabbitmq
- **THEN** rabbitmq 与 worker 都有健康检查状态
- **AND** rabbitmq 停止后 worker 健康检查变为 unhealthy
- **AND** web 与 `/live` 不受影响

### Requirement: 最小公开面与默认拒绝

公开接口 MUST 只有 `GET /live`、`GET /health`、`GET /ready`；本 change 与后续已登记 change MAY 新增经过评审的 `/api/*` 业务接口，未在本 change 或长期规约登记的 API MUST 返回 404。未登录访问受保护业务接口 MUST 返回 401；附件路径 MUST NOT 作为静态资源暴露。任何新增接口 MUST 复用现有认证、班级隔离和 CSRF/Origin 校验。

#### Scenario: 未登记 API 不存在

- **GIVEN** api 正在运行
- **WHEN** 请求 `GET /api/not-registered` 或 `GET /uploads/guessed.txt`
- **THEN** 两个响应都是 404
- **AND** 不返回材料、用户或前端 index

#### Scenario: 未登录业务接口仍是 401

- **GIVEN** 匿名客户端
- **WHEN** 请求 `GET /api/materials`
- **THEN** 响应 401 `unauthorized`
- **AND** 响应体不含材料标题或正文

#### Scenario: 已登记的新接口不被默认拒绝

- **GIVEN** 本 change 已在 `tasks.md` 与 delta 中登记 `GET /api/materials`、`GET /api/quick-search`
- **WHEN** 已登录教师请求这两个接口
- **THEN** 响应是 200 或该接口定义的业务错误，不是 404
- **AND** 请求 `GET /api/not-registered` 仍是 404

## ADDED Requirements

### Requirement: 版本化数据库迁移

服务启动时 MUST 按版本号升序执行 `backend/internal/db/migrations/` 中打包的 SQL 脚本。每个脚本 MUST 在 `schema_migrations(version,name,checksum,applied_at)` 中记录版本、文件名和 SHA-256；已记录版本 MUST 跳过，已有版本的文件校验和不一致时 MUST 启动失败。迁移 MUST 在监听端口前完成；失败时进程 MUST 以非零状态退出，MUST NOT 清空、重建或覆盖已有表。`0001_baseline.sql` MUST 固化当前 main 的全部 DDL：基础 `CREATE TABLE IF NOT EXISTS`、`ensureColumn`/`ensureIndex` 产生的列和索引、`csrf_nonces`、`assignment_hint_catalogs`、`skill_observations`，使旧库无需清空即可升级。

#### Scenario: 空库完成全部迁移

- **GIVEN** 一个空的 MySQL 8.0 数据库，`.env` 已按 `.env.example` 填好
- **WHEN** 启动 api 进程
- **THEN** `GET /health` 返回 200
- **AND** `schema_migrations` 含从 `0001` 到当前最新版本的连续记录
- **AND** `classes`、`users`、`sessions`、`materials`、`knowledge_entries`、`knowledge_chunks` 都存在

#### Scenario: 旧库升级保留数据

- **GIVEN** 一个当前 main 的数据库，含 1 个教师、2 个学生、1 份材料和已 ready 的切片
- **WHEN** 使用本 change 的 api 启动
- **THEN** 上述用户、材料和切片行数不变，正文和文件仍可下载
- **AND** `materials` 的新增列取默认值，`material_versions`、`tags`、`material_reads`、`favorites` 等新表存在
- **AND** 预置账号和预置材料没有重复插入

#### Scenario: 迁移失败时启动失败

- **GIVEN** `migrations/` 中新增一个语法错误的版本 N+1，且版本 1 至 N 已成功执行
- **WHEN** 启动 api
- **THEN** 进程以非零状态退出，不监听端口
- **AND** 错误日志包含失败版本号 N+1
- **AND** `schema_migrations` 仍只有 1 至 N，已有业务行数不变

#### Scenario: 校验和不一致拒绝启动

- **GIVEN** 版本 `0002` 已执行，之后有人修改了 `0002_*.sql` 的内容
- **WHEN** 启动 api
- **THEN** 进程以非零状态退出，日志指出 `0002` 校验和不一致
- **AND** 不执行 `0002` 之后的版本，不修改已有数据

#### Scenario: 重启不重复迁移

- **GIVEN** 数据库已完成全部迁移
- **WHEN** 连续启动 api 两次
- **THEN** 每个版本的 `applied_at` 不变，`schema_migrations` 行数不增加
- **AND** 种子用户和材料不重复，教师后来上传的材料仍在

#### Scenario: 基线包含增量 DDL

- **GIVEN** 当前 main 数据库含 `csrf_nonces`、`assignment_hint_catalogs`、`skill_observations`，以及 `ensureColumn`/`ensureIndex` 增加的列和索引
- **WHEN** 在空库执行 `0001_baseline.sql` 并与当前 main 的 `SHOW CREATE TABLE` 比对
- **THEN** 上述表和全部列、索引都存在
- **AND** 没有遗漏表、列或索引

### Requirement: 页面壳层与响应式导航

前端 MUST 把 `frontend/src/App.tsx` 拆为 `pages/` 与 `components/`，路由状态 MUST 进入 URL。桌面宽度大于等于 768px 时 MUST 显示左侧导航：首页 `/`、材料 `/materials`、问答 `/ask`、设置 `/settings`、作业 `/assignments`、任务审计 `/task-audit`，教师额外显示回收站 `/trash`。窄屏小于 768px 时 MUST 显示底部标签栏，最多 4 项：首页、材料、问答、设置。`/assignments` 与 `/task-audit` 是当前 main 已有路由，MUST 保留并可直接打开。直接打开 `/materials/{id}`、`/materials/{id}/edit`、`/materials/{id}/versions`、`/trash`、`/settings` MUST 返回 SPA 入口并在登录后渲染；未登录访问 MUST 回到登录页，且页面 MUST NOT 出现材料标题。北大红主色、浅色/深色主题和纯键盘操作 MUST 保留。

#### Scenario: 桌面导航

- **GIVEN** `teacher_a` 已登录，浏览器视口为 1440×900
- **WHEN** 打开 `/`
- **THEN** 左侧导航出现，首页、材料、问答、设置、作业、任务审计、回收站可点击
- **AND** 未实现的学习路径、练习、错题、通知、班级管理带有 `aria-disabled="true"`
- **AND** 按 Tab 可依次到达全部可用项，按 Enter 可打开

#### Scenario: 窄屏底栏

- **GIVEN** `student_a1` 已登录，浏览器视口为 390×844
- **WHEN** 打开 `/materials`
- **THEN** 底部标签栏显示首页、材料、问答、设置四项
- **AND** 不显示回收站和班级管理
- **AND** 内容区可滚动到最后一个材料，不被底栏遮挡

#### Scenario: 深层路由刷新

- **GIVEN** `teacher_a` 已登录，本班存在材料 id=1
- **WHEN** 直接打开 `/materials/1/versions` 并刷新页面
- **THEN** 响应为 200 的 SPA 入口，页面渲染版本页，不出现 404
- **AND** 未登录会话打开同一 URL 时进入登录页，DOM 不含材料标题

#### Scenario: 现有作业与任务审计路由保留

- **GIVEN** `student_a1` 已登录，A 班有已发布作业
- **WHEN** 直接打开 `/assignments`，再打开 `/task-audit`
- **THEN** `/assignments` 渲染现有作业页，`/task-audit` 渲染现有任务审计页
- **AND** 两个页面都显示「本阶段未开放」以外的现有内容
- **AND** 导航不把这两项标记为禁用

#### Scenario: 主题与键盘操作

- **GIVEN** 已登录用户
- **WHEN** 切换到深色主题，并只用键盘打开材料详情
- **THEN** `document.documentElement.dataset.theme` 为 `dark`，键盘焦点可见
- **AND** 刷新后主题保持；`localStorage` 只保存 `campusclaw-theme` 与 `campusclaw-view`，MUST NOT 含会话或 CSRF 令牌

### Requirement: 禁用占位与教师专属路由

只有尚未实现的学习路径、练习、错题、公告、通知、班级管理和学情统计 MUST 显示为禁用项，MUST NOT 注册路由，MUST NOT 请求后端；禁用项 MUST 带 `aria-disabled="true"`，键盘可以到达但不能激活。`/assignments`、`/task-audit` 以及材料、问答、设置 MUST 正常可用，MUST NOT 被禁用。教师专属路由 `/trash` 对学生 MUST 显示无权限提示，MUST NOT 请求回收站数据。

#### Scenario: 学生打开教师专属路由

- **GIVEN** `student_a1` 已登录
- **WHEN** 直接打开 `/trash`
- **THEN** 页面显示「无权限」提示，不显示回收站列表
- **AND** 网络面板没有成功的 `GET /api/trash` 请求；若发出请求，返回 403

#### Scenario: 未实现教学入口只是占位

- **GIVEN** `student_a1` 已登录，桌面视口
- **WHEN** 点击导航中的「练习」，或直接打开 `/practice`
- **THEN** 「练习」入口带 `aria-disabled="true"`，不跳转，不发请求
- **AND** `/practice` 不渲染业务页面，只显示「本阶段未开放」

#### Scenario: 作业入口不被禁用

- **GIVEN** `student_a1` 已登录，桌面视口
- **WHEN** 点击导航中的「作业」
- **THEN** 页面跳转到 `/assignments` 并渲染现有作业页
- **AND** 该入口没有 `aria-disabled="true"`，也不显示「本阶段未开放」

### Requirement: 全局搜索与统一反馈

Ctrl/⌘+K MUST 打开全局搜索。搜索范围 MUST 限于当前用户可见的已实现资源：材料标题、教师材料操作（打开、编辑、版本、删除）、学生材料操作（打开、收藏）和常用操作（切换主题、退出登录）；不返回其他 action。查询少于 1 个字符时 MUST NOT 请求后端；结果 MUST 最多 20 条，按标题匹配优先、更新时间降序。上下键 MUST 移动选中项，Enter MUST 执行，Esc MUST 关闭。不得返回其他班级材料或教师专属操作给学生。页面加载 MUST 显示 skeleton；空列表 MUST 显示下一步建议；400、401、404、409、413、503 MUST 显示错误码对应的文案；503 MUST 提供重试按钮。401 MUST 弹出重新登录，成功后 MUST 回到原路由；材料编辑器和提问框草稿 MUST 保存在 `localStorage` 的 `campusclaw.draft.*`，提交成功或用户明确放弃后 MUST 删除。

#### Scenario: 键盘搜索材料

- **GIVEN** A 班教师有标题含「函数」的材料，B 班有「B班-牛顿定律笔记」
- **WHEN** 按 Ctrl/⌘+K，输入「函数」，按方向键下再按 Enter
- **THEN** 打开对应材料详情
- **AND** 结果列表不含「牛顿定律」
- **AND** 请求 `GET /api/quick-search?q=函数` 的响应最多 20 条

#### Scenario: 学生看不到教师操作

- **GIVEN** `student_a1` 已登录
- **WHEN** 打开全局搜索并输入「删除」
- **THEN** 结果不含删除、编辑、版本恢复等教师操作
- **AND** 只含学生可用的打开、收藏和材料搜索

#### Scenario: 空结果给出下一步

- **GIVEN** 本班没有标题含「zzz」的材料
- **WHEN** 搜索「zzz」
- **THEN** 显示「没有找到匹配项」和「试试材料页的标签筛选」
- **AND** 不显示错误状态或重试按钮

#### Scenario: 503 重试与草稿保留

- **GIVEN** 教师正在 `/materials/1/edit` 编辑正文，草稿已写入 `localStorage`
- **WHEN** 保存请求返回 503
- **THEN** 页面显示「服务暂时不可用」和重试按钮，编辑器内容不变
- **AND** 刷新页面后草稿仍在；保存成功后该草稿键被删除

#### Scenario: 401 重新登录回到原页

- **GIVEN** 会话过期，教师停留在 `/materials/1/versions`
- **WHEN** 页面收到 401
- **THEN** 弹出重新登录，登录成功后回到 `/materials/1/versions`
- **AND** 登录页和返回后的页面都不显示其他班材料

### Requirement: 索引与嵌入配置

`EMBEDDING_DIM` MUST 是必填环境变量，取值为 1 至 4096 的整数；缺失、非整数或越界 MUST 使 api 启动失败，MUST NOT 回退到 256。Qdrant 集合名 MUST 为 `campusclaw_<EMBEDDING_DIM>`。本地嵌入 MUST 输出该维度；外部嵌入返回的向量长度不等于该值时，材料 MUST 标记为 `failed`，`index_error` 为 `embedding_dim_mismatch`，MUST NOT 写入任何 ready 切片。`MAX_UPLOAD_BYTES` MUST 保持 1 至 16777216 的整数校验。固定上限 MUST 为：单次批量 20 个文件、请求总大小 20 MiB、PDF 抽取 10 秒、抽取正文 2,000,000 字符、压缩包 2000 个条目、解压后 100 MiB、列表默认 20 条且最多 100 条。

#### Scenario: 维度跟随配置

- **GIVEN** `EMBEDDING_DIM=768`，嵌入使用本地实现
- **WHEN** 上传并索引一份材料
- **THEN** Qdrant 集合名为 `campusclaw_768`，写入向量长度为 768
- **AND** 检索返回 200

#### Scenario: 缺少维度拒绝启动

- **GIVEN** `.env` 未设置 `EMBEDDING_DIM`
- **WHEN** 启动 api
- **THEN** 进程以非零状态退出，日志包含 `EMBEDDING_DIM`
- **AND** 不监听端口，不写 Qdrant

#### Scenario: 维度不匹配不静默写入

- **GIVEN** Qdrant 已有 `campusclaw_256`，配置为 `EMBEDDING_DIM=768`，外部嵌入返回 256 维向量
- **WHEN** 教师上传材料
- **THEN** 材料 `index_status=failed`，`index_error=embedding_dim_mismatch`
- **AND** `knowledge_chunks` 没有该材料的 ready 行，`campusclaw_768` 中没有该材料向量

#### Scenario: 批量与分页上限

- **GIVEN** 教师一次选择 21 个文件
- **WHEN** 调用批量上传
- **THEN** 返回 400 `too_many_files`
- **AND** 材料表、版本表和上传目录都不新增
- **AND** 20 个文件的同一请求被接受

### Requirement: 快捷搜索后端接口

`GET /api/quick-search` MUST 要求登录并只使用会话班级；`q` 去除首尾空白后 MUST 为 1 至 100 个字符，空值 MUST 返回 400 `invalid_request`。响应 MUST 为 `{items:[{type,id,title,path}]}`，最多 20 条；材料按标题前缀匹配优先于子串匹配，同分按 `updated_at DESC, id DESC`；action 只含当前角色可执行的材料操作和通用操作。已删除、跨班材料 MUST NOT 出现。数据库不可用 MUST 返回 503 `unavailable`。

#### Scenario: 本班材料与操作按前缀优先返回

- **GIVEN** A 班教师有标题「函数讲义」和「第一章函数」，B 班有「函数B班」
- **WHEN** 请求 `GET /api/quick-search?q=函数`
- **THEN** 响应 200，items 最多 20 条，「函数讲义」排在「第一章函数」之前
- **AND** items 不含「函数B班」
- **AND** action 只含教师可执行的操作

#### Scenario: 未登录返回 401

- **GIVEN** 请求没有会话 Cookie 和 Bearer 令牌
- **WHEN** 请求 `GET /api/quick-search?q=函数`
- **THEN** 响应 401 `unauthorized`
- **AND** 响应体不含任何材料标题

#### Scenario: 数据库不可用返回 503

- **GIVEN** MySQL 已停止，api 仍在运行
- **WHEN** 已登录教师请求 `GET /api/quick-search?q=函数`
- **THEN** 响应 503 `unavailable`
- **AND** 不返回缓存或伪造的材料列表

#### Scenario: 空查询返回 400

- **GIVEN** 已登录用户
- **WHEN** 请求 `GET /api/quick-search?q=` 或 `q=%20%20`
- **THEN** 响应 400 `invalid_request`
- **AND** 不查询材料表
