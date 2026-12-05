# 2026-10-14-upgrade-material-library — 任务清单

> **执行顺序**：按编号。第 0 组是基线，必须先完成；没有可启动的基线和通过的现有验收，不写业务代码。
> **勾选规则**：只有角色二完成实现、角色三按该条 `verify` 复现通过后，才能勾选。角色一不得用“代码已写”替代验收证据。
> **分支与提交**：分支 `change/2026-10-14-upgrade-material-library`；提交信息格式 `<type>(material-library): <task-id> <一句话>`，例如 `feat(material-library): 2.4 上传写入 v1 并异步索引`。
> **规约校验**：`npx -y @fission-ai/openspec@1.15.0 validate 2026-10-14-upgrade-material-library --strict`。
> **实现约束**：没有写进本 change delta 的行为不实现；规约含糊时先改 delta，再改代码。

## 0. 基线（骨架优先）

- [ ] **0.1 确认六服务骨架可启动** — 涉及：`docker-compose.yml`、`.env.example`、`scripts/verify.py`。在 `main` 上复制 `.env` 并填好变量，执行 `docker compose up --build -d --wait`；记录 commit、`/live`、`/health`、worker/RabbitMQ 健康状态和 `python3 scripts/verify.py` 的结果。verify: `docker compose ps` 中 web/api/db/qdrant/rabbitmq/worker 都启动且 api/db/qdrant/rabbitmq/worker healthy；`curl -fsS http://localhost:8080/live` 返回 200；`curl -fsS http://localhost:8080/health` 返回 200 `ready`；`python3 scripts/verify.py` 通过。
- [ ] **0.2 建立规约校验入口** — 涉及：`openspec/changes/2026-10-14-upgrade-material-library/`。在干净环境执行 `npx -y @fission-ai/openspec@1.15.0 validate 2026-10-14-upgrade-material-library --strict`。verify: 退出码 0，输出 `Change '2026-10-14-upgrade-material-library' is valid`。
- [ ] **0.3 创建变更分支并保护基线** — 涉及：Git。从 `main` 建 `change/2026-10-14-upgrade-material-library`；不在 `main` 上直接改。verify: `git branch --show-current` 输出 `change/2026-10-14-upgrade-material-library`；`git log --oneline -1` 是基线 commit。
- [ ] **0.4 跑工程规范自查** — 涉及：`docs/standards/`、`AGENTS.md`、`.cursor/rules/`。执行 `python3 scripts/standards_check.py`，确认八类规范文件、规则入口和检查列齐备。verify: 退出码 0；输出八类规范名称和检查项数量。
- [ ] **0.5 建立 teacher_b 测试夹具** — 涉及：`scripts/verify.py`、`apitest/`、测试数据库。`teacher_b` 不加入 `db.Seed`；测试脚本用 `INSERT IGNORE INTO users (username,password_hash,role,class_id) SELECT 'teacher_b',password_hash,'teacher',c.id FROM users u JOIN classes c ON c.name='B' WHERE u.username='teacher_a'` 创建，记录并删除其会话和用户。verify: 干净启动后 `SELECT username FROM users` 只有 `teacher_a`、`student_a1`、`student_b1`；夹具执行后 `teacher_b` 是 B 班教师，跨班请求 A 班材料返回 404；清理后 `teacher_b` 及其会话不存在。

## 1. 迁移与配置底座

- [ ] **1.1 实现迁移执行器** — 涉及：`backend/internal/db/migrate.go`（新增）。启动时按版本号排序读取 `migrations/*.sql`，计算 SHA-256，已记录版本跳过，校验和不一致返回错误；在监听端口前执行。verify: `go test ./internal/db/...`；人为改坏 `0002` 后启动，进程非零退出且日志含 checksum。
- [ ] **1.2 固化迁移 0001** — 涉及：`backend/internal/db/migrations/0001_baseline.sql`（新增）、`db.go`。把当前 main 的全部 DDL 搬入：基础 `CREATE TABLE IF NOT EXISTS`、`ensureColumn`/`ensureIndex` 产生的列和索引、`csrf_nonces`、`assignment_hint_catalogs`、`skill_observations`；替换 `db.Migrate` 为迁移执行器；保留 `Seed`。verify: 空库启动后 `schema_migrations` 有 `0001`；`SHOW CREATE TABLE` 与当前 main 的 18 张表逐表 diff 无缺列/缺索引；三个预置账号和两份预置材料存在。
- [ ] **1.3 增加迁移 0002** — 涉及：`0002_material_library.sql`（新增）。按 `design.md` 第 5 节增加 `materials` 列（含 `updated_at`）、`material_versions`、`knowledge_entries.version/page_table`、`knowledge_chunks.generation/version/start_page/end_page/start_slide/end_slide`、`tags`、`material_tags`、`material_reads`、`favorites`、`login_failures` 及索引。verify: `SHOW CREATE TABLE` 与 `DESCRIBE` 含全部字段；重复启动不重复执行。
- [ ] **1.4 回填旧数据** — 涉及：`0002` 或 `0003_backfill.sql`、`db.Seed`。为已有材料插入 v1 版本，`body` 取现有 `knowledge_entries.body`，`file_type` 按 `original_ext` 映射；旧切片置 `generation=0`，材料置 `pending`。verify: 旧库升级后每份材料恰有一条 v1；旧切片仍在且 `generation=0`；材料状态为 pending；重复启动不重复回填。
- [ ] **1.5 配置 `EMBEDDING_DIM`** — 涉及：`backend/internal/config/config.go`、`.env.example`、`docker-compose.yml`、`backend/internal/embed/embed.go`、`backend/internal/qdrant/client.go`。必填、1 至 4096；本地嵌入输出该维度；Qdrant 集合名 `campusclaw_<dim>`。verify: 缺变量启动失败；`EMBEDDING_DIM=768` 时集合名和向量长度都是 768；`go test ./internal/embed/...` 通过。
- [ ] **1.6 登录失败计数落库和可信 IP** — 涉及：`backend/internal/auth/limiter.go`、`backend/internal/httpapi/auth.go`、`backend/internal/httpapi/server.go`、`frontend/nginx.conf`。删除内存计数，读写 `login_failures`；Nginx 覆盖 `X-Real-IP`；Go 只在直接对端属于可信私网时采用，否则用连接地址；成功后清计数，锁定到期后重置。verify: 重启 api 后仍锁定；伪造 `X-Forwarded-For` 5 次后正确口令仍 401；`login_failures` 只有真实 IP 一行。

## 2. 文件抽取与上传

- [ ] **2.0 定义材料索引队列接口** — 涉及：`backend/internal/indexer/queue.go`（新增）。先提供 `Enqueue(materialID int64, generation int) error`、`Wake()` 和内存队列骨架，不依赖 3.1 的状态机；2.4 只依赖该接口。verify: `go test ./internal/indexer/...` 覆盖重复入队去重和关闭后拒绝入队；`go build ./...` 通过。
- [ ] **2.1 建立 `extract` 包与文件头校验** — 涉及：`backend/internal/extract/`（新增）。扩展名白名单 `.txt/.md/.pdf/.docx/.pptx`；PDF 必须 `%PDF-`；DOCX/PPTX 必须是合法 ZIP，条目不超过 2000、解压后不超过 100 MiB；txt/md 必须 UTF-8。verify: `go test ./internal/extract/...` 覆盖合法样本、伪造 PDF、非法 ZIP、超大条目、超大解压、非 UTF-8。
- [ ] **2.2 实现 PDF 抽取** — 涉及：`extract/pdf.go`。调用 `pdftotext`，超时 10 秒、正文不超过 2,000,000 字符；记录每页起止码点；扫描件、加密、损坏分别返回 `scanned_pdf`、`encrypted_pdf`、`invalid_file`。verify: 3 页样本的 `page_table` 有 3 项；扫描件返回 `scanned_pdf`；加密 PDF 返回 `encrypted_pdf`；超时返回 `extract_timeout`；超长返回 `extract_too_large`。
- [ ] **2.3 实现 DOCX/PPTX 抽取** — 涉及：`extract/docx.go`、`extract/pptx.go`。用 `archive/zip` 和 `encoding/xml` 读取；DOCX 标题样式转 Markdown 标题；PPTX 记录每张幻灯片起止码点。verify: DOCX 样本的标题以 `#` 开头且 outline 能定位；PPTX 样本 `page_table` 用 `slide` 键；非 ZIP 返回 `invalid_archive`；ZIP 内 XML 损坏返回 `invalid_file`；加密 Office 返回 `encrypted_office`。
- [ ] **2.4 上传写入 v1 并异步入队** — 涉及：`backend/internal/httpapi/materials.go`、`backend/internal/library/`。上传请求完成校验、抽取、文件写入，并在事务中写 `materials`、`material_versions` v1、`knowledge_entries`；提交后调用 2.0 的 `indexer.Enqueue` 并立即返回 201 `{id,title,version:1,index_status:"pending"}`；失败清理文件和事务。verify: 上传响应在 1 秒内返回（PDF 抽取时间除外）；库里有一份材料和 v1；嵌入关闭时材料行、版本和文件保留，状态最终 failed 并可重试；不依赖 3.1 的状态机实现。
- [ ] **2.5 实现批量上传** — 涉及：`httpapi/materials.go`、`httpapi/server.go`。新增 `POST /api/materials/batch`，字段 `files` 可重复，可选 `client_ids`；1 至 20 个文件，总大小不超过 20 MiB；0 个文件 400 `no_files`；逐文件校验和写入，一个失败不影响其他，全部失败仍 201 且无新增；响应 `items[]` 带 `client_id/ok/id/version/index_status/error`。verify: 2 个合法 + 1 个损坏 PDF 返回 201，2 个成功、1 个 `invalid_file`；21 个文件返回 400 `too_many_files`；总大小超过 20 MiB 返回 413；`client_ids` 长度不匹配返回 400。
- [ ] **2.6 统一上传错误与无残留断言** — 涉及：`httpapi/materials.go`、`library/`。把 400/403/413/503 映射为固定 `error` code；超限返回 413；扫描件、伪造头、加密 PDF/Office、损坏 Office、超长正文、抽取超时、事务失败都不留文件或行。verify: `verify.py` 的上传失败场景逐条通过；数据库行数和上传目录文件数在失败前后相同。

## 3. 后台索引与原文定位

- [ ] **3.1 实现索引队列与状态机** — 涉及：`backend/internal/indexer/`（新增）、`httpapi/materials.go`、`retrieval/index.go`。在 2.0 接口上实现状态机；上传/编辑/替换/恢复/reindex 置 `pending`；worker 置 `indexing`；成功 `ready`，失败 `failed` + `index_error`；启动时 `pending/indexing` 重新排队；同一材料只允许一个 worker；不消费 `grade.tasks`。verify: 上传后状态先 pending/indexing，最终 ready；断开嵌入后 failed；恢复服务后 reindex 返回 202 并 ready；重启后 pending 材料继续索引；RabbitMQ 停止不影响材料索引。
- [ ] **3.2 实现 generation 先建后换** — 涉及：`retrieval/index.go`、`library/`。新切片写新 generation；全部 ready 后在事务里切换 `materials.current_generation`、删除旧切片，事务提交后删旧向量；失败只清理新 generation。reindex 接受 `{strategy?,max_len?,overlap_ratio?}`，非法 400。verify: 重建期间旧 generation 检索可用；成功后旧切片/向量不存在；注入失败后旧 generation 仍 ready。
- [ ] **3.3 实现原文码点映射和页码/幻灯片** — 涉及：`backend/internal/chunk/`、`extract/`、`retrieval/index.go`。预处理保留到原文的映射；切片 `start/end` 落原文码点；PDF 计算 `start_page/end_page`，PPT 计算 `start_slide/end_slide`。verify: 含 emoji 的单测切出的文本与原文一致；PDF 命中的页与 `page_table` 一致；PPT 命中的幻灯片与 `page_table` 一致。
- [ ] **3.4 引用带版本、区间和页码/幻灯片** — 涉及：`retrieval/service.go`、`httpapi/search.go`、`httpapi/ask.go`。命中增加 `version`、`start`、`end`、`excerpt`、PDF `start_page/end_page`、PPT `start_slide/end_slide`；引用不使用 `chunk_id` 作为长期标识。verify: `verify.py` 检查字段；材料编辑后旧引用仍返回旧 excerpt 和 version；新引用使用当前 version；页码缺失时不返回页码字段。
- [ ] **3.5 检索只读当前 generation 并过滤已删除** — 涉及：`retrieval/service.go`、`retrieval/index.go`。关键字 SQL 带 `class_id`、`current_generation`、`materials.deleted_at IS NULL`；Qdrant 过滤带 `class_id` 和 generation，回表再次核对班级和 `deleted_at`；只读 `ready` 切片；`vector` 阈值 0.35，`hybrid` RRF k=60；`/api/search` 的 `scope` 取交集，跨班 id 返回同形 404。verify: 旧 generation 和已删除材料不进入结果；pending/failed 切片不参与；Qdrant 停止时 keyword 200、vector/hybrid 503。
- [ ] **3.6 reindex 持久化三列参数** — 涉及：`library/`、`httpapi/materials.go`、`indexer/`。reindex 显式传参时同时更新 `materials.index_strategy`、`index_max_len`、`index_overlap_ratio`，不只更新 strategy；编辑/替换/恢复和重启补排复用这三列。verify: reindex 后三列分别为 custom/1200/0.200；下一次编辑复用这三个值；重启补排仍使用这三个值。

## 4. 材料库业务

- [ ] **4.0 前置 404/403 与错误映射 helper** — 涉及：`backend/internal/httpapi/`（新增 helper）。按 id 先整行读出再校验班级和归属；提供统一的 `notFound`、`forbidden`、`invalidPagination`、`unavailable` helper；跨班/不存在/非法 id 的 body、Content-Type、状态码逐字节一致。verify: `go test ./internal/httpapi/...` 覆盖四类错误；`verify.py` 对同一资源的越权/不存在响应逐字节比较（忽略 X-Request-ID/Date）通过。
- [ ] **4.1 软删除、回收站、恢复和彻底删除** — 涉及：`backend/internal/library/trash.go`（新增）、`httpapi/materials.go`。`DELETE` 写 `deleted_at`；列表/详情/文件/检索/问答排除已删除；教师 `GET /api/trash` 分页；restore 接受 `base_version`，版本冲突 409 `version_conflict`，未删除/已恢复 409 `not_deleted`；purge 只接受已删除材料，清理文件、版本、切片、向量、标签关联、阅读进度和收藏，未删除返回 409。verify: 删除后学生五条读路径都不可见；恢复保留版本、标签、进度、收藏；purge 后按 id 404，未删除 purge 返回 409；学生写接口和读回收站 403。
- [ ] **4.2 标签、重命名、排序和分页** — 涉及：`library/library.go`、`httpapi/materials.go`。`PATCH` 标题 1 至 255、标签 1 至 32、每材料最多 10 个、同名复用、新标签创建；列表支持 `q/tag/sort/page/page_size`，排序白名单为 `created_desc/created_asc/updated_desc/updated_asc/title_asc/title_desc`，默认 20、最大 100，响应含 `total`，同值按 id 降序；未知 tag 返回空列表且不建标签。verify: 25 份材料、标签筛选、第 2 页和标题排序结果稳定；`page_size=101`、`page=0`、`sort=popular_desc` 返回 400；学生 PATCH 403。
- [ ] **4.3 在线编辑、409 冲突和版本历史** — 涉及：`library/versions.go`、`httpapi/materials.go`。`PUT content` 带 `body/change_note/base_version`；`change_note` ≤200；事务内比对 `current_version`，不一致 409 带最新正文；每次成功追加版本并置 pending；版本列表、单版本读取、旧版本文件下载、恢复接口；版本文件下载带 attachment。verify: v1 保存成功生成 v2；两个窗口并发时后者 409；恢复 v1 生成 v4 且 v1-v3 不变；201 字符 change_note 返回 400；非文本格式 400。
- [ ] **4.4 文件替换** — 涉及：`library/versions.go`、`httpapi/materials.go`。`POST file` 复用抽取和校验；只接受与当前 `file_type` 相同的 PDF/DOCX/PPTX；成功追加版本、置 pending；失败保留旧文件/正文/版本；文本格式返回 400；`base_version` 冲突 409；跨班返回同形 404。verify: 合法 PDF 替换生成 v2 且旧文件仍可下载；损坏 PDF 返回 400 且 v1 不变；`.md` 和类型不一致都返回 400；学生 403；跨班 404。
- [ ] **4.5 大纲和引用定位数据** — 涉及：`library/outline.go`、`httpapi/materials.go`。详情返回 Markdown ATX 标题的 `level/text/offset`；引用进入详情时按 `version/start/end` 定位；旧版本显示「原文已更新」和旧 excerpt；越界只显示摘录；PDF/PPT 返回起止页/幻灯片。verify: 大纲 3 项 level 正确；emoji 前后的引用高亮正确；旧版本、越界和缺页码场景不 500。
- [ ] **4.6 阅读进度、完成判定和收藏** — 涉及：`library/reading.go`、`httpapi/materials.go`。`PUT/GET progress`、`PUT/DELETE favorite`、`GET favorites`；`user_id` 只来自会话；`(user_id,material_id)` 唯一；progress 达到 95% 或显式 `completed=true` 记为已完成；版本变化后视为未读；前端滚动停止 2 秒后上报。verify: 重新打开回到 1200；1900/2000 自动 completed；显式标记生效；两个学生互不覆盖；重复收藏不重复；伪造 `user_id` 被忽略；跨班/他人/不存在同形 404。
- [ ] **4.7 列表 read 与 recent** — 涉及：`httpapi/materials.go`、`library/reading.go`。`GET /api/materials` 的 items 增加 `read`（学生按 completed，教师 false）；新增 `GET /api/recent`，最多 5 条，按 `updated_at DESC,id DESC`，只含本班未删除材料。verify: 学生读完 id=1 后列表 read=true，教师 read=false；recent 返回 5 条且排除已删除/跨班；版本变化后 read=false。
- [ ] **4.8 回收站分页** — 涉及：`httpapi/materials.go`、`library/trash.go`。`GET /api/trash` 接受 `page/page_size`，默认 20、最大 100，按 `deleted_at DESC,id DESC`，响应含 `items/page/page_size/total`；`page=0`、`page_size=101` 返回 400；超出末页返回空 items。verify: 25 份回收站材料第 2 页 10 条且不重复；学生读取 403；越界分页 400/空页符合规约。
- [ ] **4.9 quick-search** — 涉及：`httpapi/search.go`、`httpapi/server.go`、`library/`。新增 `GET /api/quick-search?q=`；q 去除首尾空白后 1 至 100 字符；最多 20 条；标题前缀优先于子串，同分按 `updated_at DESC,id DESC`；action 只含当前角色可执行操作；不返回跨班/已删除材料；数据库不可用 503。verify: 前缀结果排在子串前；学生结果不含教师操作；空 q 400；未登录 401；停库 503。

## 5. 前端壳层与材料库页面

- [ ] **5.1 拆分 `App.tsx` 并建立路由** — 涉及：`frontend/src/App.tsx`、`frontend/src/pages/`、`frontend/src/components/`、`frontend/src/main.tsx`。拆出首页、材料、材料详情、编辑、版本、回收站、问答、设置；路由进入 URL；保留 `/assignments` 和 `/task-audit`；现有登录、主题、材料列表行为不变。verify: `npm run build` 通过；深链 `/materials/1/versions` 刷新可打开；`/assignments`、`/task-audit` 刷新可打开；未登录回登录页。
- [ ] **5.2 实现响应式导航和主题** — 涉及：`components/`、`styles.css`。把现有 800px 媒体查询改为 768px；桌面 ≥768px 左栏；窄屏 <768px 底栏；教师多回收站；只有学习路径/练习/错题/通知/班级管理/学情统计禁用且不注册路由；`/assignments`、`/task-audit` 保持可用；保留北大红、深浅主题、键盘焦点。verify: Playwright 1440×900 和 390×844 各截图/断言一次；Tab 可达全部可用项；作业入口无 aria-disabled。
- [ ] **5.3 材料列表、标签、分页、read 和状态** — 涉及：`pages/Materials.tsx`、`components/`。列表显示标题、时间、标签、`index_status`、已读/未读；标签筛选、排序（六种白名单）、分页；pending/indexing 每 2 秒刷新，failed 显示原因和重试。verify: Playwright 上传后状态从 pending 到 ready；分页和标签筛选结果与 API 一致；已读随版本变化复位。
- [ ] **5.4 批量上传队列与逐文件进度** — 涉及：`pages/Materials.tsx`、`components/UploadQueue.tsx`。拖拽多文件；逐文件显示上传中、待索引、索引中、可检索、失败和原因；失败可重试；一个失败不影响其他；总大小超 20 MiB 显示 413 文案。verify: Playwright 一次拖入 2 个合法 + 1 个损坏 PDF，三个状态分别正确；超 20 MiB 请求显示 413 且列表不新增。
- [ ] **5.5 材料详情、大纲和高亮** — 涉及：`pages/MaterialDetail.tsx`、`components/Outline.tsx`、`components/Highlight.tsx`。详情显示大纲、正文、标签、版本、索引状态；从引用进入按码点滚动和高亮；PDF 显示「第 p–q 页」，PPT 显示「第 s–t 张」；旧版本提示「原文已更新」。verify: Playwright 点击引用定位；emoji 前后高亮不偏移；刷新后大纲可再次跳转；缺页码时不显示页码。
- [ ] **5.6 编辑器、预览、差异和冲突** — 涉及：`pages/MaterialEdit.tsx`、`pages/MaterialVersions.tsx`、`components/DiffView.tsx`。桌面左编辑右预览，窄屏上下堆叠；textarea 加实时预览；保存带 `base_version` 和修改说明；409 显示最新内容与差异，允许覆盖或放弃；版本页可比较任意两版并恢复。verify: Playwright 两个窗口并发保存，后者看到 409 和差异；选择覆盖生成新版本，选择放弃保留最新；恢复 v1 生成新版本且历史不变；窄屏 390×844 堆叠可用。
- [ ] **5.7 回收站、分页和撤销** — 涉及：`pages/Trash.tsx`、`components/Toast.tsx`。删除后 10 秒内可撤销；回收站分页、可恢复或彻底删除；学生不显示入口。verify: Playwright 删除后提示、撤销恢复；回收站第 2 页和彻底删除各一次；学生直接打开 `/trash` 显示无权限。
- [ ] **5.8 阅读进度、收藏和最近阅读** — 涉及：`pages/Home.tsx`、`pages/MaterialDetail.tsx`、`components/`。滚动停止 2 秒上报；重新打开恢复位置；95% 或显式标记显示已读；列表标记已读；首页显示最近阅读和收藏；收藏/取消收藏。verify: Playwright 打开材料滚动后关闭再开，位置恢复；读到 95% 后首页最近阅读显示已读；收藏列表变化正确。
- [ ] **5.9 全局搜索与统一反馈** — 涉及：`components/CommandPalette.tsx`、`components/EmptyState.tsx`、`components/Skeleton.tsx`、`components/ErrorRetry.tsx`。Ctrl/⌘+K 搜索材料与操作，最多 20 条；上下键和 Enter；skeleton、空状态、503 重试；401 重新登录回原页；草稿写 `campusclaw.draft.*`。verify: Playwright 键盘搜索打开材料；503 后草稿保留；学生搜索结果不含教师操作；401 后回到原路由。

## 6. 安全与客户端收口

- [ ] **6.1 移除网页令牌和伪造字段** — 涉及：`frontend/src/api.ts`、`App.tsx`、`Ask.tsx`。确认 `localStorage` 只保存 `campusclaw-theme`、`campusclaw-view` 和 `campusclaw.draft.*`；请求带 `credentials: "include"`；删除 `class_id: 999` 和客户端 `system` 消息；保留 Bearer 仅给脚本。verify: 构建产物 grep 不到 `campusclaw_token`、`class_id: 999`；`localStorage` 键集合符合规约；curl 仍可用 Bearer 调用 `/api/me`。
- [ ] **6.2 增加 CSP、附件下载头和安全响应头** — 涉及：`frontend/nginx.conf`、`httpapi/json.go`、`httpapi/materials.go`、`docker-compose.yml`。CSP 按 `design.md` 第 10 节；下载 `Content-Disposition: attachment`、`nosniff`；不暴露服务器版本。verify: `curl -I` 检查三个头；上传目录静态路径 404；材料版本文件下载也带 attachment。
- [ ] **6.3 收口六服务 Compose 和镜像** — 涉及：`docker-compose.yml`、`backend/Dockerfile`。api 镜像安装 `poppler-utils`；web/api/db/qdrant/rabbitmq/worker 六服务；只有 web 映射宿主；worker 与 RabbitMQ 有健康检查且不映射宿主；`/live` 不查库；Qdrant/MySQL/RabbitMQ/worker 不映射宿主。verify: `docker compose config` 只有 web 的 `ports`；`docker compose ps` 中 worker/RabbitMQ healthy；`docker compose exec api pdftotext -v` 成功；停 db 后 `/live` 200、`/health` 503、业务 503；停 RabbitMQ 后批改任务保持 pending。
- [ ] **6.4 新写接口复用 CSRF/Origin** — 涉及：`httpapi/server.go`、`httpapi/csrf.go`、所有新 handler。Cookie 写请求校验 `X-CSRF-Token` 和 Origin/Referer；Bearer 免 token；`X-CSRF-Nonce` 只用于 `PATCH /api/skills/{key}` 和 `PATCH /api/assistants/{id}`，材料写接口不使用 nonce。verify: 缺 token 的 PATCH/DELETE/progress 返回 403 `csrf_invalid`；跨源 Origin 返回 403；Bearer 无 token 可写；材料接口带 nonce 不作为替代 token；数据不变。

## 7. 验收与归档

- [ ] **7.1 扩展 `scripts/verify.py`** — 涉及：`scripts/verify.py`、`docs/verification.md`。保留现有全部检查；新增迁移、六服务、多格式、批量、异步索引、先建后换、版本冲突、版本比较、回收站分页、标签排序、read/recent、进度完成、quick-search、统一 404、学生 403、401/CSRF、依赖不可达、teacher_b 夹具。建立 Scenario 级映射表：每条 Scenario 至少对应一个检查名。每类新资源测“跨班 id / 已删除或不可见 id / 不存在 id”，状态码、Content-Type 和 body 逐字节相同（忽略 X-Request-ID/Date）；进度和收藏另测伪造 `user_id` 被忽略。verify: 从干净 Compose 运行 `python3 scripts/verify.py` 全绿；映射表覆盖 215 个场景；结果写入 `docs/verification.md`。
- [ ] **7.2 Go 单元测试** — 涉及：`backend/internal/*_test.go`。覆盖抽取、文件头/ZIP 限制、100 MiB/2,000,000 字符/10 秒边界、码点映射、页码/幻灯片、迁移 0001 全 DDL、队列状态、generation 切换、409 冲突、大纲、分页、限流键、搜索 `deleted_at` 过滤、三列 reindex、95% completed、日志字段、`/health` 与 `/ready`。verify: `go test ./...` 全绿；覆盖率报告存 `docs/`。
- [ ] **7.3 Playwright 端到端** — 涉及：`frontend/e2e/`（新增）。1440×900 和 390×844 各跑四条主路径：① 上传 PDF → 逐文件进度 → 等 ready → 检索 → 点引用高亮；② 编辑冲突 → 查看差异 → 覆盖/放弃 → 版本比较 → 恢复旧版本；③ 删除 → 撤销/回收站分页恢复 → 彻底删除；④ 读到 95% → 首页最近阅读/已读 → 收藏。另加 CSRF 反例：缺 token 403、跨源 403、Bearer 免 token。每条 Scenario 在 `frontend/e2e/SCENARIO-MAP.md` 有映射。verify: `npx playwright test` 全绿；失败时保存截图和 trace。
- [ ] **7.4 手动检查清单** — 涉及：`docs/manual-checklist.md`（新增）。手机宽度、深色主题、只用键盘各走一遍登录、列表、详情、编辑、版本、回收站；确认 `/assignments`、`/task-audit` 仍可用；记录日期、浏览器版本和结果。verify: 清单每项有实际结果，不接受“应该可以”。
- [ ] **7.5 汇总验收记录** — 涉及：`docs/verification.md`。写清每个 change 条目的场景、命令、实际结果、通过/失败、证据链接；失败项写退回原因。verify: 角色三签字；失败项全部关闭或明确延后。
- [ ] **7.6 合并 delta 并归档** — 涉及：`openspec/specs/`、`openspec/changes/archive/`。只有 7.1 至 7.5 全部通过后才把 delta 合并到主 specs，按日期归档 change；归档后 `openspec/specs/` 是长期事实来源。verify: `openspec validate --all --strict` 通过；归档目录含 proposal/design/specs/tasks 和验收记录。

## 完成定义（Definition of Done）

- 所有 checkbox 已勾选，且每条都有可复现的 `verify` 结果。
- `npx -y @fission-ai/openspec@1.15.0 validate 2026-10-14-upgrade-material-library --strict` 通过，无 error、无 warning。
- `python3 scripts/spec_check.py` 和 `python3 scripts/standards_check.py` 通过；26 个 Requirement、215 个 Scenario 与 Capability–Scenario Map 逐行一致。
- `make check`、`make check-security`、`make grade` 全部通过。
- `go test ./...`、`python3 scripts/verify.py`、`npx playwright test` 全绿。
- `docker compose config` 只有 web 暴露端口；worker/RabbitMQ 有健康检查且不映射宿主；`/live` 不查库；停 db 时 `/live` 200、`/health` 503、业务接口 503。
- `docs/verification.md` 有 Scenario 级映射和证据；`frontend/e2e/SCENARIO-MAP.md` 覆盖 Playwright 场景。
- 仓库全部提交历史中检索不到密钥、`.env`、上传文件或数据库文件。
- 角色三在 `docs/verification.md` 留下验收记录；未通过项不得归档。
