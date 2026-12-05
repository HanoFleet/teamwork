# 设计：2026-10-14-upgrade-material-library

## Context

当前 main 是六服务 Docker Compose：浏览器 → Nginx（web）→ Go（api）→ MySQL（db）与 Qdrant（qdrant）；异步批改由 RabbitMQ 和独立 worker 执行，提交走 outbox 和 202 契约。`backend/internal/db/db.go` 用 `CREATE TABLE IF NOT EXISTS` 加 `ensureColumn`/`ensureIndex` 演进；`backend/internal/httpapi/materials.go` 在上传请求里同步调用 `retrieval.IndexMaterial`；`backend/internal/retrieval/index.go` 重建时先删旧切片再写新切片；`knowledge_chunks.start_offset/end_offset` 相对预处理后的文本；前端 `frontend/src/App.tsx` 是 668 行单体，`localStorage` 只保存 `campusclaw-theme`、`campusclaw-view`，会话使用 HttpOnly Cookie，CSRF token 只放内存；`/assignments`、`/task-audit` 已有页面。本 change 不重做认证、问答协议和异步批改，只扩展材料库和它依赖的底座。

## Goals / Non-Goals

**Goals:**

- 常见教学文件可以安全抽取并快速返回上传结果，索引状态可观察、可重试。
- 材料可重命名、打标签、删除/恢复、编辑/替换，并保留可比较、可恢复的追加式版本历史。
- 检索和引用能定位到当前或历史版本的原文区间；重建期间旧索引继续可用。
- 学生拥有私有阅读进度、完成状态、收藏和最近阅读；教师拥有回收站和材料管理能力。
- 数据库、前端壳层、CSRF 复用和安全修复可以被现有 `verify.py`、Go 测试和 Playwright 复现。

**Non-Goals:**

见 `proposal.md` 的“本次不做”。会话问答、班级教学、邀请码注册、超级管理员和新的批改功能都不在本 change。

## 1. 选型

| 领域 | 选择 | 理由 | 放弃的候选 |
| --- | --- | --- | --- |
| 数据库升级 | `schema_migrations` 加编号 SQL | 可复现、可记录版本和校验和，旧库无需清空 | 继续 `CREATE TABLE IF NOT EXISTS` 加手工 `ALTER` |
| 文件抽取 | 请求内同步抽取，PDF 用 `pdftotext`，Office 用 `archive/zip` + `encoding/xml` | 失败能当场告诉教师，符合“上传要么全有要么全无” | 抽取也放后台；引入 LibreOffice 或第三方解析库 |
| 材料索引执行 | 进程内队列 + MySQL 状态 | 单实例 Compose 足够，重启可补排，不引入新依赖 | Redis、复用 RabbitMQ 的批改队列 |
| 异步批改 | 保留 RabbitMQ、outbox 和独立 worker | 第 8 课的 202、重试、死信和幂等语义已经验收，本 change 不改 | 把材料索引和批改塞进同一队列 |
| 重建策略 | 新 generation 先建后换 | 重建期间旧索引可用，失败不影响旧数据 | 先删后建；停机重建 |
| 原文坐标 | Unicode 码点下标 | 与 Go `[]rune` 和前端 `Array.from` 一致，emoji 不错位 | UTF-8 字节偏移；UTF-16 偏移 |
| 版本历史 | `material_versions` 追加写入 | 旧引用、恢复和审计都可解释 | 覆盖式更新；只存当前版本 |
| 并发控制 | `base_version` 乐观锁 | 不需要长事务和锁表，冲突时给教师看差异 | 悲观行锁；最后写入者覆盖 |
| 前端框架 | React + Vite，保留现有依赖，只加 `diff` | 不扩大包体和主题适配面 | 引入 UI 框架、富文本编辑器 |
| 会话与 CSRF | HttpOnly Cookie；token 放内存；配置接口用一次性 nonce | 防 XSS 读取；复用 security-hardening 的校验 | 把 token 写 localStorage；所有写接口都用 nonce |

## 2. 分层与依赖方向

```text
backend/internal/
  db/
    migrate.go              迁移执行器：排序、校验和、记录、启动失败
    migrations/
      0001_baseline.sql     当前 main 全部 DDL
      0002_material_library.sql
  extract/                  txt/md/pdf/docx/pptx 抽取与文件头校验
  indexer/                  材料索引队列、状态机、重启补排
  library/                  版本、回收站、标签、阅读、收藏
  httpapi/                  参数校验、权限映射、响应形状、CSRF/Origin 复用
  retrieval/                切片、三种检索、RRF、出处
  materials/                扩展名、标题、文本校验（保留）
  auth/                     会话、JWT、登录限流（计数改由 db 支撑）
```

依赖方向：

- `httpapi` 只依赖 `library`、`indexer`、`retrieval`、`db` 的接口，不直接写业务规则。
- `indexer` 依赖 `extract`、`retrieval`、`db`；`retrieval` 不反向依赖 `indexer`。
- `extract` 不依赖数据库和 HTTP，只接收字节流并返回文本、页码表和错误。
- `db` 只负责连接、迁移和种子，不依赖上层业务包。
- 材料索引器只处理 `materials.index_status` 和材料 generation；异步批改的 `grading`、outbox、RabbitMQ 和 worker 保持原分层，二者不共享队列和状态机。
- 所有访问控制放在 `httpapi` 和 `library` 的服务端校验；前端隐藏按钮不构成授权。

## 3. 关键取舍

### 取舍 1：编号迁移，而不是启动时拼接 DDL

- **选了什么**：`0001_baseline.sql` 固化当前 main 的全部表结构，后续每个版本一个文件；`schema_migrations` 记录版本、文件名、SHA-256 和 `applied_at`。
- **放弃了什么**：继续在 `db.Migrate` 里追加 `CREATE TABLE IF NOT EXISTS` 和临时 `ALTER`。
- **代价由谁承担**：开发者首次要把现有 DDL 整理成基线，并在 CI/验收里多跑一次“空库 + 旧库”升级；收益是任何环境都能复现升级路径。

### 取舍 2：抽取同步、材料索引异步，批改队列不变

- **选了什么**：上传请求完成大小、扩展名、文件头、ZIP 安全校验、文字抽取、页码表，以及文件、`materials`、`material_versions`、`knowledge_entries` 的事务写入；提交后把 material id 放进进程内队列，立即返回 201；材料索引 worker 每批 32 条调用嵌入。异步批改继续走 RabbitMQ、outbox 和独立 worker。
- **放弃了什么**：把抽取也放进后台；把材料索引塞进 RabbitMQ 批改队列。
- **代价由谁承担**：上传请求仍受 PDF 抽取 10 秒上限约束；材料索引只支持单实例。收益是扫描件、加密、损坏文件当场失败且无残留，批改链路的 202 和幂等语义不被扰动。

### 取舍 3：先建后换，而不是先删后建

- **选了什么**：`knowledge_chunks` 增加 `generation`；新 generation 全部 ready 后，在一个事务里切换 `materials.current_generation` 并删除旧切片，事务提交后再删除旧向量。
- **放弃了什么**：重建时先删旧切片和旧向量，再写新切片。
- **代价由谁承担**：开发者和验收要覆盖“重建期间检索仍可用”“失败只清理新 generation”；收益是重建不打断学生检索，也不会因为中途失败把材料变成不可用。

### 取舍 4：原文码点坐标和显式页码/幻灯片字段

- **选了什么**：`start_offset/end_offset` 一律是当前版本正文的 Unicode 码点下标，`start` 含、`end` 不含；PDF 引用带 `start_page/end_page`，PPT 引用带 `start_slide/end_slide`；引用同时保存 `version` 和 `excerpt`。
- **放弃了什么**：沿用相对预处理文本的偏移；使用 UTF-8 字节或 UTF-16 偏移；只用一个 `page`/`slide` 字段混合表示。
- **代价由谁承担**：切片和页码逻辑要维护映射，开发者多写单测；收益是 emoji、中文、PDF 页码和 PPT 幻灯片都能稳定高亮，旧引用也能解释。

### 取舍 5：追加式版本和乐观并发

- **选了什么**：每次编辑、替换、恢复都追加 `material_versions` 一行；保存和恢复携带 `base_version`，不是最新时返回 409 和最新内容；文本 409 带最新 `body`，二进制 409 带 `latest_file_url`。
- **放弃了什么**：最后写入者覆盖；悲观行锁；只保留当前版本。
- **代价由谁承担**：存储随版本增长，教师偶尔要处理冲突；收益是历史可比较、可恢复，旧引用不会因为一次编辑而失去依据。

### 取舍 6：软删除和回收站

- **选了什么**：`DELETE` 写 `deleted_at`，学生列表、详情、文件、检索和问答立即排除；教师通过回收站分页查看、恢复或彻底删除；恢复保留版本、标签、进度和收藏；只有已删除材料允许彻底删除。
- **放弃了什么**：硬删除；定时自动清理；单独的回收站表。
- **代价由谁承担**：数据库和上传卷会保留已删除材料，直到教师彻底删除；收益是误删可恢复，删除语义在所有读路径一致。

### 取舍 7：前端壳层拆分，但保留现有作业页

- **选了什么**：`App.tsx` 拆为 `pages/` 和 `components/`，路由进入 URL，桌面左栏/窄屏底栏，全局搜索只搜已实现资源，统一 skeleton/空状态/503 重试/草稿保留；运行时只新增 `diff`。`/assignments` 和 `/task-audit` 保留现有页面，只有未实现的学习路径、练习、错题、通知、班级管理和学情统计显示禁用占位。
- **放弃了什么**：引入 UI 框架、富文本编辑器、独立状态管理库；把现有作业页替换成占位。
- **代价由谁承担**：开发者要自己写可访问的导航、对话框和差异视图；收益是依赖少、主题和验收面可控，第 8 课页面不回退。

### 取舍 8：网页只依赖 Cookie，CSRF token 只放内存

- **选了什么**：网页端所有请求带 `credentials: "include"`，不读写 `localStorage` 令牌；CSRF token 从 `POST /api/login` 或 `GET /api/me` 取到后只放内存，Cookie 写请求带 `X-CSRF-Token`；技能/助手配置额外用 `GET /api/csrf-nonce` 换取一次性 `X-CSRF-Nonce`。
- **放弃了什么**：继续把 Bearer 或 CSRF token 存进 `localStorage`；所有写接口都使用 nonce。
- **代价由谁承担**：前端刷新后要重新获取 CSRF token；收益是 XSS 不能直接读走长期令牌，普通材料写接口也不需要两次请求。

## 4. 接口契约

所有接口默认要求登录，班级只来自会话。错误体统一为 `{"error":"<code>"}`；409 统一为 `{error:"version_conflict",current_version,body?}`，文本编辑带最新 `body`，二进制替换不带 `body`、改带 `latest_file_url`。按 id 的资源先整行读出，再校验班级和归属。

请求约定：单文件上传和替换使用 multipart 字段 `file`，替换另带 `change_note`、`base_version`；批量使用可重复的 `files` 和可选的 `client_ids`（JSON 字符串数组，长度必须等于 files，重复值允许，items 按 files 顺序返回；长度不匹配返回 400 `invalid_request` 且不写入）；请求总大小超过 20 MiB 返回 413 且不写入任何文件，单文件超过 `MAX_UPLOAD_BYTES` 只让该项 `ok=false,error=payload_too_large`；单文件遇到临时数据库/队列错误时该项 `ok=false,error=unavailable`，同批其他文件不受影响。恢复使用 JSON `{base_version}`。

| 方法与路径 | 权限 | 成功 | 主要失败 |
| --- | --- | --- | --- |
| `POST /api/materials` | 本班教师 | 201 `{id,title,version:1,index_status:"pending"}` | 400 文件/抽取；413 超限；403 学生；503 依赖 |
| `POST /api/materials/batch` | 本班教师 | 201 `{items:[{client_id,ok,id?,title?,version?,index_status?,error?}]}` | 400 `no_files`/`too_many_files`；413；403 |
| `GET /api/materials` | 已登录 | 200 `{items,page,page_size,total}`，items 含 `read` | 400 `invalid_pagination`；401；503 |
| `GET /api/materials/{id}` | 已登录 | 200 标题、正文、版本、状态、标签、大纲 | 404（跨班/删除/不存在同形） |
| `GET /api/materials/{id}/file` | 已登录 | 200 附件 | 404 |
| `PATCH /api/materials/{id}` | 本班教师 | 200 | 400 `invalid_request`/`invalid_tag`；403；404 |
| `DELETE /api/materials/{id}` | 本班教师 | 204，进入回收站 | 403；404 |
| `POST /api/materials/{id}/restore` | 本班教师 | 200 | 403；404；409 `version_conflict`/`not_deleted` |
| `DELETE /api/materials/{id}/purge` | 本班教师 | 204 | 403；404；409 `not_deleted` |
| `GET /api/trash?page=&page_size=` | 本班教师 | 200 `{items,page,page_size,total}` | 400 `invalid_pagination`；403 |
| `PUT /api/materials/{id}/content` | 本班教师 | 200 `{version,index_status}` | 400 `not_editable`；403；404；409；413 |
| `POST /api/materials/{id}/file` | 本班教师 | 200 `{version,index_status}` | 400/413；403；404；409 `version_conflict` |
| `GET /api/materials/{id}/versions` | 本班教师 | 200 `{versions:[...]}` | 403；404 |
| `GET /api/materials/{id}/versions/{v}` | 本班教师 | 200 `{version,kind,body?,file_url?,change_note}` | 403；404 |
| `GET /api/materials/{id}/versions/{v}/file` | 本班教师 | 200 附件 | 400 `not_replaceable`；403；404 |
| `POST /api/materials/{id}/versions/{v}/restore` | 本班教师 | 200 `{version}` | 403；404；409 |
| `POST /api/materials/{id}/reindex` | 本班教师 | 202 `{index_status:"pending"}` | 400 `invalid_query`；403；404 |
| `PUT /api/materials/{id}/progress` | 本班学生/教师 | 204 | 400；404；409 |
| `GET /api/materials/{id}/progress` | 当前用户 | 200 `{version,position,completed,stale?}` | 404 |
| `PUT/DELETE /api/materials/{id}/favorite` | 当前用户 | 204 | 404 |
| `GET /api/favorites` | 当前用户 | 200 `{items}` | 401 |
| `GET /api/recent` | 当前用户 | 200 `{items}`，最多 5 条 | 401 |
| `GET /api/quick-search?q=` | 已登录 | 200 `{items}`，最多 20 条 | 400；401；503 |

`/live`、`/health`、`/ready` 由已归档的 `2026-10-28-establish-platform-foundation` 提供，本 change 不修改。`GET /api/materials/{id}/file` 返回 `current_version` 的存储文件；`.txt/.md` 编辑后没有新存储文件时仍返回 v1 上传原文件，当前正文用详情或版本接口读取。

现有 `POST /api/search`、`POST /api/ask`、`POST /api/materials/{id}/reindex` 的路径保持不变；`/api/search` 增加可选的 `scope` 对象 `{material_ids?: number[], tag?: string}`，两者同时出现取交集，`material_ids` 必须属于会话班级，否则同形 404。reindex 请求体为 `{strategy?,max_len?,overlap_ratio?}`，默认 `auto`，非法参数 400 `invalid_query`。

### CSRF 与 Origin 复用规则

- 所有 Cookie 认证的 `POST/PUT/PATCH/DELETE` MUST 带 `X-CSRF-Token`，值必须等于会话行的 `csrf_token`；缺失或不匹配返回 403 `csrf_invalid`。Bearer 认证免 token。
- `Origin` 或 `Referer` 存在时，主机必须与请求 `Host` 相同；不同返回 403。登录同样校验 Origin。`Sec-Fetch-Site: cross-site` 视为跨源。
- `X-CSRF-Nonce` 只用于 `PATCH /api/skills/{key}` 和 `PATCH /api/assistants/{id}`：先带 `X-CSRF-Token` 调 `GET /api/csrf-nonce?method=PATCH&path=<目标路径>` 换取一次性 nonce，再用 `X-CSRF-Nonce` 提交；nonce 60 秒过期、单次消费。
- 本 change 新增的材料上传、批量、PATCH、删除、恢复、purge、content、file、reindex、progress、favorite 等写接口一律使用普通 `X-CSRF-Token`，不使用 `X-CSRF-Nonce`。新接口不得绕过 `requireUser` 的统一校验。

### 响应形状

- `GET /api/trash`：`{items:[{id,title,deleted_at,current_version}],page,page_size,total}`，按 `deleted_at DESC, id DESC`；`page_size` 默认 20、最大 100，非法 400 `invalid_pagination`。
- `GET /api/favorites`：`{items:[{id,title,created_at}]}`，按 `created_at DESC, id DESC`。
- `GET /api/recent`：`{items:[{id,title,position,updated_at}]}`，最多 5 条，按 `updated_at DESC, id DESC`，只含本班未删除材料。
- `GET /api/quick-search`：`{items:[{type:"material"|"action",id,title,path}]}`，最多 20 条；材料按标题前缀匹配优先于子串匹配，同分按 `updated_at DESC, id DESC`；action 只含教师材料操作（打开、编辑、版本、删除）、学生材料操作（打开、收藏）和通用操作（切换主题、退出登录）。
- `GET /api/materials`：`items` 含 `id`、`title`、`created_at`、`current_version`、`index_status`、`tags`、`read`；`read` 只对当前学生按 `completed` 计算，教师一律为 `false`，材料版本变化后视为未读。

### 页码、幻灯片与完成判定

- PDF 引用和命中带 `start_page`、`end_page`；PPT 引用和命中带 `start_slide`、`end_slide`；两者都保留 `version`、`start`、`end`、`excerpt`。不把 `page`/`slide` 混用成一个字段。
- `start_page` 取包含 `start` 的页，`end_page` 取包含 `end-1` 的页；PPT 的 `start_slide`/`end_slide` 同理。页码表缺失时不返回页码字段，不编造。
- `material_reads.completed` 在 `position / 正文码点长度 >= 0.95` 或用户显式提交 `completed=true` 时为 true；材料 `current_version` 变化后，旧 `completed` 不再算已读，列表 `read=false`、最近阅读不计为已读，直到用户对新版本重新上报。

`teacher_b` 只是测试夹具：`db.Seed` 不创建它；`scripts/verify.py`/测试用 `INSERT IGNORE INTO users (username,password_hash,role,class_id) SELECT 'teacher_b',password_hash,'teacher',c.id FROM users u JOIN classes c ON c.name='B' WHERE u.username='teacher_a'` 创建，测试结束删除其会话和用户。

## 5. 数据模型

### 迁移与认证

- `schema_migrations(version BIGINT PRIMARY KEY, name VARCHAR(128) NOT NULL, checksum CHAR(64) NOT NULL, applied_at DATETIME NOT NULL)`。
- `login_failures(username VARCHAR(64), ip VARCHAR(45), fail_count INT NOT NULL, locked_until DATETIME NULL, updated_at DATETIME NOT NULL, PRIMARY KEY(username, ip), INDEX idx_login_failures_updated (updated_at))`。
- `csrf_nonces`、`sessions.csrf_token` 沿用当前 main；本 change 不改变 nonce 的 60 秒和单次消费语义。

### 材料与版本

- `materials` 增加：
  - `file_type ENUM('txt','md','pdf','docx','pptx') NOT NULL`
  - `page_count INT NOT NULL DEFAULT 0`
  - `current_version INT NOT NULL DEFAULT 1`
  - `index_status ENUM('pending','indexing','ready','failed') NOT NULL DEFAULT 'pending'`
  - `index_error VARCHAR(512) NULL`
  - `deleted_at DATETIME NULL`
  - `current_generation INT NOT NULL DEFAULT 0`
  - `index_strategy VARCHAR(32) NOT NULL DEFAULT 'auto'`
  - `index_max_len INT NOT NULL DEFAULT 800`
  - `index_overlap_ratio DECIMAL(4,3) NOT NULL DEFAULT 0.000`
  - `updated_at DATETIME NOT NULL`
  - `INDEX idx_materials_class_deleted (class_id, deleted_at, created_at)`
  - `INDEX idx_materials_status (index_status)`
- `material_versions`：
  - `id BIGINT PRIMARY KEY AUTO_INCREMENT`
  - `material_id BIGINT NOT NULL`
  - `version INT NOT NULL`
  - `kind ENUM('upload','edit','replace','restore','seed') NOT NULL`
  - `body MEDIUMTEXT NULL`（txt/md）
  - `storage_name VARCHAR(80) NULL`（pdf/docx/pptx）
  - `original_filename VARCHAR(255) NULL`
  - `byte_size BIGINT NOT NULL`
  - `editor_id BIGINT NOT NULL`
  - `change_note VARCHAR(200) NULL`
  - `created_at DATETIME NOT NULL`
  - `UNIQUE KEY uq_versions_material_version (material_id, version)`
  - `INDEX idx_versions_material_created (material_id, created_at)`
- `knowledge_entries` 增加：
  - `version INT NOT NULL DEFAULT 1`
  - `page_table JSON NULL`，PDF 元素为 `{page,start,end}`，PPT 元素为 `{slide,start,end}`
  - `body` 继续是当前版本的原文或抽取文本；预处理不改写它。
  - 每份材料只有一行当前知识条目（`UNIQUE(material_id)`）；历史正文在 `material_versions.body`，不在本表重复。
- `knowledge_chunks` 增加：
  - `generation INT NOT NULL DEFAULT 0`
  - `version INT NOT NULL`
  - `index_status ENUM('pending','ready','failed') NOT NULL DEFAULT 'pending'`
  - `start_page INT NULL`、`end_page INT NULL`
  - `start_slide INT NULL`、`end_slide INT NULL`
  - `INDEX idx_chunks_generation (material_id, generation, index_status)`
  - `start_offset/end_offset` 改为当前版本原文的码点下标。
- generation 规则：新上传使用 generation 1；每次重建在当前值上加 1；迁移前的旧切片保留 generation 0 作为 legacy；检索只读 `materials.current_generation`。

### 标签、阅读与收藏

- `tags(id BIGINT PK, class_id BIGINT NOT NULL, name VARCHAR(32) NOT NULL, UNIQUE(class_id, name))`。
- `material_tags(material_id BIGINT, tag_id BIGINT, PRIMARY KEY(material_id, tag_id), INDEX(tag_id))`。
- `material_reads(user_id BIGINT, material_id BIGINT, version INT NOT NULL, position INT NOT NULL, completed BOOLEAN NOT NULL, updated_at DATETIME NOT NULL, PRIMARY KEY(user_id, material_id), INDEX(user_id, updated_at))`。
- `favorites(user_id BIGINT, material_id BIGINT, created_at DATETIME NOT NULL, PRIMARY KEY(user_id, material_id), INDEX(user_id, created_at))`。

`material_reads` 和 `favorites` 不重复存 `class_id`，通过 `material_id -> materials.class_id` 在服务端校验，并按 `user_id` 过滤。除 `skills` 等全局表外，所有新表都有班级归属列或通过材料归属校验，并建立相应索引。`teacher_b` 不进入 `users` 种子，只由测试夹具临时插入。

## 6. 索引状态机

```text
上传/保存/替换/恢复/reindex
            │
            ▼
        pending ──材料索引 worker 取任务──▶ indexing
            ▲                              │
            │                              ├── 成功：新 generation ready，切换 current_generation，删旧切片/向量 ──▶ ready
            │                              └── 失败：只清理新 generation，旧 generation 保留 ──▶ failed
            │
            └── 教师重试 / api 重启补排（pending、indexing）
```

规则：

- 上传、编辑、替换、恢复、reindex 都把材料置为 `pending`，并清除旧 `index_error`；编辑/替换/恢复复用 `materials.index_strategy`、`index_max_len`、`index_overlap_ratio`；reindex 显式传参时同时更新这三列，重启补排也从这三列恢复参数。reindex 在已 pending/indexing 时替换排队参数，在途 run 完成后按最新参数重排，不并行两个 worker。
- 材料索引 worker 取任务后置为 `indexing`；同一材料同一时间只允许一个 worker。该 worker 与异步批改 worker 分离，不消费 `grade.tasks`。
- 成功：`knowledge_chunks` 的新 generation 全部 `ready`，在事务里更新 `materials.current_generation`，删除旧 generation 的切片，最后删除旧向量，材料置 `ready`。
- 失败：只删除新 generation 的切片和向量，旧 generation 仍为当前；材料置 `failed`，写 `index_error`。
- 启动时把所有 `pending` 和 `indexing` 的材料重新排队；`indexing` 先重置为 `pending`。
- `POST /api/materials/{id}/reindex` 在已 `pending` 或 `indexing` 时返回 202，幂等；不要重复入队两次。
- 前端每 2 秒轮询 `GET /api/materials/{id}` 或列表，直到 `ready/failed`，终态停止轮询。

## 7. 原文坐标与页码

- 所有 `start/end` 都是解码后正文的 Unicode 码点下标，`start` 含、`end` 不含。
- Go 端用 `[]rune` 切片；前端用 `Array.from(body)`，不用 `body.slice`，避免 UTF-16 代理对错位。
- 预处理可以去掉 URL、折叠空白，但必须记录“预处理字符 → 原文码点”的映射；切片边界以原文码点落库。
- PDF 抽取时记录每页的起止码点：`page_table=[{"page":1,"start":0,"end":1234}, ...]`；PPT 用 `{"slide":1,"start":0,"end":1234}`。
- 切片和引用使用 `start_page/end_page`（PDF）或 `start_slide/end_slide`（PPT），不混用 `page`/`slide` 单字段。
- 引用保存 `material_id`、`version`、`start`、`end`、`excerpt`，PDF/PPT 另存对应起止页/幻灯片；不把 `chunk_id` 当长期引用。
- 若引用 `version < current_version`，前端显示“原文已更新”和旧 `excerpt`；若 `start/end` 超出当前正文，只显示摘录，不高亮。
- `generation=0` 的旧切片是 legacy：可以检索，但不保证 `start/end` 可高亮；重建到新 generation 后恢复正常。
- 页码表缺失时响应不带页码字段，前端不显示页码，不编造。

## 8. 版本与并发

- 版本号从 1 开始，上传生成 v1；编辑、替换、恢复各生成 v(N+1)。
- `material_versions` 只追加，不更新、不删除；彻底删除材料时才级联删除。
- 保存请求必须带 `base_version`。事务内 `SELECT current_version ... FOR UPDATE`，不匹配返回 409，响应带 `current_version` 和最新 `body`；二进制返回 `latest_file_url`。
- 恢复也带 `base_version`；恢复内容复制为新版本，旧版本行不变。
- 非 `.txt`/`.md` 调用 `PUT content` 返回 400 `not_editable`；替换文件走 `POST file`，抽取规则与上传相同，且类型必须与当前 `file_type` 一致。
- 重命名和标签不生成版本，不触发索引；`title` 1–255 字符，`change_note` ≤200 字符，标签 1–32 字符、每材料最多 10 个。
- purge 在事务中删除 `materials`、`material_versions`、`knowledge_entries`、`knowledge_chunks`、`material_tags`、`material_reads`、`favorites`，提交后删除文件和 Qdrant 点；在途索引发现材料不存在时丢弃新 generation。

## 9. 配置

| 变量/常量 | 默认 | 校验 | 用途 |
| --- | --- | --- | --- |
| `MAX_UPLOAD_BYTES` | 1048576 | 1 至 16777216 | 单文件上限 |
| `MAX_BATCH_FILES` | 20 | 固定 | 单次批量文件数 |
| `MAX_BATCH_BYTES` | 20 MiB | 不小于单文件上限 | 单次请求总上限 |
| `PDFTOTEXT_TIMEOUT` | 10 秒 | 固定 | PDF 抽取超时 |
| `EXTRACT_MAX_CHARS` | 2,000,000 | 固定 | 抽取正文上限 |
| `MAX_ARCHIVE_ENTRIES` | 2000 | 固定 | docx/pptx 条目上限 |
| `MAX_ARCHIVE_UNCOMPRESSED_BYTES` | 100 MiB | 固定 | 解压后总大小 |
| `EMBEDDING_DIM` | 无默认 | 1 至 4096，必填 | 向量维度、Qdrant 集合名 |
| `INDEX_POLL_MS` | 2000 | 固定 | 前端轮询索引状态 |
| `READ_PROGRESS_THROTTLE_MS` | 2000 | 固定 | 阅读进度上报节流 |
| `READ_COMPLETE_RATIO` | 0.95 | 固定 | 进度达到即已完成 |
| `RECENT_LIMIT` | 5 | 固定 | 最近阅读条数 |
| `QUICK_SEARCH_LIMIT` | 20 | 固定 | 快捷搜索条数 |
| `PAGE_SIZE_DEFAULT` | 20 | 固定 | 列表默认条数 |
| `PAGE_SIZE_MAX` | 100 | 固定 | 列表最大条数 |
| `LOGIN_FAIL_THRESHOLD` | `.env.example` 示例 5 | 正整数；缺失/非法启动失败 | 登录失败阈值 |
| `LOGIN_LOCK_MINUTES` | `.env.example` 示例 15 | 正整数；缺失/非法启动失败 | 锁定时长 |
| `TRUSTED_PROXY_CIDRS` | `10/8,172.16/12,192.168/16,127/8` | 固定 | 可信代理网段 |
| `SHUTDOWN_TIMEOUT_SECONDS` | 10 秒 | 1–30 | SIGTERM 后等待在途请求的上限 |
| `RABBITMQ_URL`、`QUEUE_GRADE`、`QUEUE_DEAD` | 无默认 | 必填 | 保留第 8 课批改队列 |

新增环境变量必须写进 `.env.example` 和 `docker-compose.yml`；缺失或越界时启动失败，不取默认值。固定常量写在代码里并在测试中引用，不通过请求参数覆盖。

## 10. 安全

- 上传：扩展名白名单之外校验文件头；PDF 必须以 `%PDF-` 开头；DOCX/PPTX 必须是合法 ZIP，限制条目数和解压后大小；加密、损坏、扫描件返回明确错误码；下载一律 `Content-Disposition: attachment` 和 `nosniff`。
- Markdown 继续不渲染原始 HTML；响应增加 CSP：`default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'`。
- Cookie 写请求校验 `X-CSRF-Token` 和 Origin/Referer；Bearer 免 token；`X-CSRF-Nonce` 只用于 `PATCH /api/skills/{key}` 和 `PATCH /api/assistants/{id}`，材料写接口不使用 nonce。
- 材料文字只作为依据交给模型；客户端传来的 `system` 消息继续丢弃。
- 登录限流键为 `(username, trusted_ip)`；Nginx 用 `proxy_set_header X-Real-IP $remote_addr` 覆盖，Go 只在直接对端属于可信私网时采用该值，`X-Forwarded-For` 不参与计数。
- 网页端不保存 Bearer 或 CSRF token；`localStorage` 只保存 `campusclaw-theme`、`campusclaw-view` 和 `campusclaw.draft.*`。
- `teacher_b` 只由测试夹具创建，夹具使用与 `teacher_a` 相同的 bcrypt 哈希，测试结束删除；生产种子和 README 不出现该账号。
- 日志、存活/就绪检查和优雅停机由 `2026-10-28-establish-platform-foundation` 提供；本 change 只在上传和检索路径复用这些能力。
- 六服务 Compose 中只有 web 映射宿主端口；worker 与 RabbitMQ 有健康检查；RabbitMQ 与 worker 不对外暴露。

## 11. 迁移计划

1. 把 `db.Migrate` 的当前全部 DDL 固化为 `0001_baseline.sql`：基础 `CREATE TABLE IF NOT EXISTS`、`ensureColumn`/`ensureIndex` 产生的列和索引、`csrf_nonces`、`assignment_hint_catalogs`、`skill_observations`；创建 `schema_migrations`，在监听端口前执行并记录。不得只写基础 `CREATE TABLE` 而漏掉增量 DDL。
2. `0002_material_library.sql` 把已有切片 `index_status` 置为 `ready`、`version` 置为材料当前版本、`generation=0` 作为 legacy；为已有材料插入 v1 版本，`kind` 按 `seed_key IS NOT NULL` 判为 `seed`，否则为 `upload`，`editor_id` 取 `materials.uploader_id`，`change_note` 为 `migration backfill`。先以可空列/默认值增加 `materials`、`knowledge_entries`、`knowledge_chunks` 的新列，回填 `file_type`（由 `original_ext` 映射）和 `updated_at`（取 `created_at`），再把 NOT NULL 列改为必填；同时创建 `material_versions`、`tags`、`material_tags`、`material_reads`、`favorites`、`login_failures`。
3. 为已有材料插入 v1 版本，`body` 取现有 `knowledge_entries.body`；`file_type` 按 `original_ext` 映射。
4. 旧切片保留 `generation=0`，材料置 `pending`，后台重建 generation 1；重建完成前旧索引仍可检索，引用只保证摘录、不保证高亮。
5. 迁移失败时启动退出，保留旧数据和旧索引；修复迁移后重启即可继续。
6. 六服务 Compose 不回退：web/api/db/qdrant/rabbitmq/worker 保持，只有 web 映射宿主；RabbitMQ、worker 健康检查保留，异步批改的 202 和 outbox 语义不变。
7. 全部验收通过后，才把 delta 合并到 `openspec/specs/` 并归档 change。

## 12. 风险与代价

- PDF 抽取依赖 `pdftotext`，必须设置 10 秒超时和 2,000,000 字符上限，避免恶意 PDF 拖垮 api。
- MySQL DDL 非事务性，迁移脚本必须小而幂等，并在启动时逐个记录；半途失败靠 `schema_migrations` 和校验和定位。`0001` 漏掉 `ensureColumn`/`ensureIndex` 的增量 DDL 会让旧库升级后缺列，必须在空库和当前 main 库各跑一次 schema diff。
- 原文码点映射、PDF 页码和 PPT 幻灯片比现有文本切分复杂，需要覆盖 emoji、中文、页码和旧引用的 Go/前端测试。
- 进程内材料索引只支持单实例；api 重启会短暂中断索引，但状态可补排。该风险不扩展到 RabbitMQ 批改链路，批改仍由独立 worker 消费。
- 软删除保留文件和版本会占用空间；彻底删除是教师显式操作，不提供自动清理。
- CSRF/Origin 复用若漏到新写接口，会造成 403 或跨源写入风险；所有新 handler 必须走统一中间件，配置接口的 nonce 不得扩散到材料接口。
- 215 个场景的验收需要角色三按 `tasks.md` 的 `verify` 分批执行；这是本 change 的主要进度风险。

## 13. Open Questions

没有留给实现阶段的行为选择。实现若发现规约冲突，先修改本 change 的 delta，再修改代码；不得用实现细节反向解释规约。
