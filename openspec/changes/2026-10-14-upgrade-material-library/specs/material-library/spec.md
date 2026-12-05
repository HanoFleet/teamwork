# material-library Specification

## Purpose

规定教师和学生围绕材料库的新增行为：多格式上传与逐文件进度、回收站、标签与分页、编辑与版本、原文定位、阅读进度与最近阅读。所有场景都必须能通过 API、数据库、Go 测试或 Playwright 复现。

## ADDED Requirements

### Requirement: 多格式上传与逐文件进度

教师 MUST 用 `POST /api/materials` 上传单文件，用 `POST /api/materials/batch` 以重复字段 `files` 提交 1–20 个文件；`client_ids` MUST 为 JSON 数组且长度匹配文件数，缺省用 1 基序号。单文件上限 `MAX_UPLOAD_BYTES`，请求总大小 MUST ≤20 MiB，超过 MUST 413。批量 MUST 逐文件校验/写入，一个失败 MUST NOT 影响其他；全失败仍 201 且无新增。items MUST 带 `client_id`、`ok`、成功项 `id/title/version=1/index_status=pending`、失败项 `error`。前端 MUST 为每个文件显示上传中、待索引、索引中、可检索或失败，失败可重试；索引状态 MUST 每 2 秒轮询。索引状态 MUST 为 `pending/indexing/ready/failed`，failed 带 `index_error`，教师可 reindex 并得到 202。学生调用 MUST 403 且无残留。

#### Scenario: 一批文件独立完成

- **GIVEN** `teacher_a` 属于 A 班，准备 2 个合法 `.md` 和 1 个损坏的 PDF
- **WHEN** 调用 `POST /api/materials/batch`，字段 `files` 含这 3 个文件
- **THEN** 响应状态为 201，2 个 item 带 `id` 且 `index_status=pending`，1 个 item 为 `ok=false,error=invalid_file`
- **AND** `materials` 和 `material_versions` 各新增 2 行，上传目录新增 2 个文件
- **AND** 损坏 PDF 不留下文件或数据库行

#### Scenario: 逐文件显示上传中与索引状态

- **GIVEN** `teacher_a` 选择 3 个合法文件并开始批量上传
- **WHEN** 上传队列渲染
- **THEN** 每个文件先显示「上传中」和各自的进度
- **AND** 上传完成后分别显示「待索引」「索引中」「可检索」，失败项显示错误码
- **AND** 一个文件失败不改变另外两个文件的状态

#### Scenario: DOCX 标题切分与大纲

- **GIVEN** `teacher_a` 上传一份含「第一章」标题样式和正文段落的 `.docx`
- **WHEN** 材料索引变为 `ready` 并请求详情
- **THEN** 正文中该标题以 `# 第一章` 出现
- **AND** `outline` 返回该标题的 `level=1` 和原文码点 `offset`
- **AND** 层级检索策略 `hierarchy` 重建时能把该标题作为分章边界

#### Scenario: 加密与大小边界逐项失败

- **GIVEN** `teacher_a` 批量提交加密 PDF、解压后超过 100 MiB 的 DOCX 和超过 `MAX_UPLOAD_BYTES` 的文件
- **WHEN** 调用 `POST /api/materials/batch`
- **THEN** 响应 201，三个 item 均为 `ok=false`，`error` 分别为 `encrypted_pdf`、`archive_too_large`、`payload_too_large`
- **AND** 材料表、版本表和上传目录都没有新增

#### Scenario: 索引状态按 2 秒轮询到 ready

- **GIVEN** 刚上传的材料 `index_status=pending`
- **WHEN** 前端每 2 秒请求一次 `GET /api/materials/{id}`
- **THEN** 首次响应为 `pending` 或 `indexing`，10 秒内出现 `ready`
- **AND** 列表和详情都显示「可检索」

#### Scenario: 索引失败与重试

- **GIVEN** `EMBEDDING_URL` 指向不可达地址
- **WHEN** 教师上传一份合法材料，恢复嵌入服务后调用 reindex
- **THEN** 上传返回 201；索引失败时 `index_status=failed`，`index_error` 非空
- **AND** `POST /api/materials/{id}/reindex` 返回 202，索引完成后状态变为 `ready`

#### Scenario: 单文件超限只失败该项

- **GIVEN** `teacher_a` 已登录，请求总大小不超过 20 MiB
- **WHEN** 批量提交一个合法文件和一份超过 `MAX_UPLOAD_BYTES` 的文件
- **THEN** 响应 201，超大文件 item 为 `ok=false,error=payload_too_large`
- **AND** 合法文件正常写入并进入索引，超大文件不留文件或数据库行

#### Scenario: 超过 20 个文件

- **GIVEN** `teacher_a` 已登录
- **WHEN** 批量提交 21 个文件
- **THEN** 响应状态为 400，`error=too_many_files`
- **AND** `materials`、`material_versions` 和上传目录均无新增

#### Scenario: 批量请求超过 20 MiB 返回 413

- **GIVEN** `teacher_a` 已登录，每个文件都未超过 `MAX_UPLOAD_BYTES`
- **WHEN** 批量提交的文件总大小超过 20 MiB
- **THEN** 响应状态为 413，`error=payload_too_large`
- **AND** 材料表、版本表和上传目录都没有新增

#### Scenario: 学生批量上传被拒绝

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `POST /api/materials/batch`
- **THEN** 响应状态为 403，`error=forbidden`
- **AND** 没有文件落盘，没有数据库行

#### Scenario: 零文件被拒绝

- **GIVEN** `teacher_a` 已登录
- **WHEN** 调用 `POST /api/materials/batch`，字段 `files` 为空
- **THEN** 响应 400，`error=no_files`
- **AND** 材料表、版本表和上传目录都没有新增

#### Scenario: client_ids 数量不匹配

- **GIVEN** `teacher_a` 已登录
- **WHEN** 提交 2 个文件但 `client_ids` 只有 1 个
- **THEN** 响应 400，`error=invalid_request`
- **AND** 材料表、版本表和上传目录都没有新增

#### Scenario: 全部文件失败仍返回 201

- **GIVEN** `teacher_a` 已登录
- **WHEN** 批量提交两个都损坏的 PDF，`client_ids=["a","b"]`
- **THEN** 响应 201，两个 item 的 `client_id` 分别为 `a`/`b`，`ok=false`
- **AND** 材料表、版本表和上传目录都没有新增

### Requirement: 删除、恢复、回收站分页与彻底删除

本班教师 MUST 能软删除材料：`DELETE` 返回 204 并写 `deleted_at`；删除后学生所有读路径（列表、详情、文件、检索、问答、收藏、最近、快捷搜索）MUST 立即不可见，教师只在回收站看到。`GET /api/trash` MUST 只允许本班教师，`page/page_size` 默认 20、最大 100，按 `deleted_at DESC,id DESC`，响应 MUST 含 `items/page/page_size/total`。restore MUST 接受 `{base_version}`，成功清空 `deleted_at` 并保留版本、标签、进度、收藏；版本不是当前版本 MUST 409 `version_conflict`；未删除或已恢复 MUST 409 `not_deleted`。purge MUST 只对已删除材料返回 204，清理文件、版本、知识条目、切片、向量、标签关联、阅读进度和收藏；未删除 MUST 409 `not_deleted`。学生写接口或读取回收站 MUST 403；跨班、不存在、非法 id MUST 同形 404。

#### Scenario: 删除立即隐藏

- **GIVEN** `teacher_a` 和 `student_a1` 同属 A 班，材料 id=1 对两人可见
- **WHEN** `teacher_a` 调用 `DELETE /api/materials/1`
- **THEN** 响应 204，`materials.deleted_at` 非空
- **AND** `student_a1` 的列表、详情、文件、`keyword` 检索和 `ask` 都不再出现 id=1
- **AND** `teacher_a` 的 `GET /api/trash` 含 id=1
- **AND** 再次 DELETE 返回 204，`deleted_at` 不变

#### Scenario: 十秒内撤销

- **GIVEN** 教师刚删除 id=1，页面显示撤销提示
- **WHEN** 在 10 秒内点击撤销
- **THEN** `POST /api/materials/1/restore` 返回 200，列表、检索和详情恢复
- **AND** `material_versions` 行数不变，`deleted_at` 为空
- **AND** 10 秒后提示消失，但回收站仍可恢复

#### Scenario: 恢复保留版本

- **GIVEN** id=1 有 3 个版本、2 个标签、1 条阅读进度和 1 条收藏
- **WHEN** 教师从回收站恢复
- **THEN** 3 个版本、2 个标签、该学生的阅读进度和收藏都仍存在
- **AND** `current_version` 不变，索引状态保持恢复前的值

#### Scenario: 恢复版本冲突 409

- **GIVEN** 材料 id=1 已删除，`current_version=3`，教师请求 restore 时 `base_version=2`
- **WHEN** 调用 `POST /api/materials/1/restore`
- **THEN** 响应 409，`error=version_conflict`，含 `current_version=3`
- **AND** `deleted_at` 仍非空，版本、标签、进度和收藏都不变

#### Scenario: 未删除或重复恢复被拒绝

- **GIVEN** 材料 id=1 未删除；另一份材料 id=2 已删除并已恢复
- **WHEN** 教师分别对 id=1 和 id=2 调用 restore，`base_version` 都等于当前版本
- **THEN** 两个响应都是 409，`error=not_deleted`
- **AND** 两份材料的 `deleted_at` 仍为空，版本行不变

#### Scenario: 回收站分页

- **GIVEN** 本班回收站有 25 份已删除材料，`deleted_at` 各不相同
- **WHEN** 教师请求 `GET /api/trash?page=2&page_size=10`
- **THEN** 响应 200，`page=2`、`page_size=10`、`total=25`，items 为 10 条
- **AND** 按 `deleted_at DESC, id DESC` 排列，不同页不重复
- **AND** 学生请求同一接口返回 403

#### Scenario: 回收站分页越界

- **GIVEN** 本班回收站有 3 份材料
- **WHEN** 教师请求 `page=0`、`page_size=101` 或 `page=4`
- **THEN** 前两个请求返回 400 `invalid_pagination`
- **AND** `page=4` 返回 200 空 items，`total=3`

#### Scenario: 学生读取回收站 403

- **GIVEN** `student_a1` 已登录，本班回收站有材料
- **WHEN** 请求 `GET /api/trash`
- **THEN** 响应 403，`error=forbidden`
- **AND** 响应不含任何回收站标题或 `deleted_at`

#### Scenario: 彻底删除清理关联数据

- **GIVEN** 回收站中的 id=1 有文件、3 个版本、2 个标签关联、1 条阅读进度和 1 条收藏
- **WHEN** 教师调用 `DELETE /api/materials/1/purge`
- **THEN** 响应 204；文件、`materials`、`material_versions`、`knowledge_entries`、`material_tags`、`material_reads`、`favorites`、`knowledge_chunks` 和 Qdrant 点都不存在
- **AND** 教师和学生按 id 访问都是 404

#### Scenario: 索引中彻底删除不复活

- **GIVEN** 材料 id=1 正在 `indexing`
- **WHEN** 教师先删除再 purge
- **THEN** 在途 worker 丢弃本次新 generation，不写切片或向量
- **AND** 教师和学生按 id 访问都是 404

#### Scenario: 未删除材料不能彻底删除

- **GIVEN** 材料 id=1 未删除，仍有文件、版本和切片
- **WHEN** 教师调用 `DELETE /api/materials/1/purge`
- **THEN** 响应 409，`error=not_deleted`
- **AND** 文件、版本、切片和向量都不变，`deleted_at` 仍为空

#### Scenario: 学生删除被拒绝

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `DELETE /api/materials/1`
- **THEN** 响应 403，`error=forbidden`
- **AND** `deleted_at` 仍为空，列表和检索不变

#### Scenario: 跨班删除同形 404

- **GIVEN** `teacher_b` 属于 B 班，A 班材料 id=1
- **WHEN** 调用 `DELETE /api/materials/1`
- **THEN** 响应 404，响应体与删除不存在的 id 相同
- **AND** A 班材料的 `deleted_at` 仍为空

#### Scenario: 删除中的索引不重新可见

- **GIVEN** 材料 id=1 正在 `indexing`，学生可见
- **WHEN** 教师删除 id=1，后台索引完成
- **THEN** 学生列表、详情、文件和检索始终看不到 id=1
- **AND** 教师回收站能看到 id=1；恢复后 `ready` 保持 ready、`pending`/`indexing` 继续排队、`failed` 保持 failed 需手动 reindex

### Requirement: 标签、重命名、排序和分页

教师 MUST 能用 `PATCH /api/materials/{id}` 重命名/设标签；`{title?,tags?}` 省略项 MUST 不变，`tags` MUST 整体替换，`[]` MUST 清空。`title` MUST 1–255 字符，空/超长 MUST 400 `invalid_request`；标签 1–32 字符、每材料 ≤10；同名复用，新名在本班创建。未知 tag MUST 200 空列表且不建标签。列表 MUST 支持 q/tag/sort/page/page_size；sort 白名单 MUST 为 created_desc/created_asc/updated_desc/updated_asc/title_asc/title_desc，默认 created_desc；非法 sort/分页 MUST 400 invalid_pagination；响应 MUST 含 items/page/page_size/total，同值按 id DESC。请求 class_id MUST 忽略；学生 PATCH MUST 403；跨班 MUST 同形 404。

#### Scenario: 标签筛选、排序与分页

- **GIVEN** A 班有 25 份未删除材料，其中 12 份标签为「第一章」；B 班有 5 份
- **WHEN** `teacher_a` 请求 `GET /api/materials?tag=第一章&sort=title_asc&page=2&page_size=10&class_id=<B班id>`
- **THEN** 响应 200，`total=12`，`items` 为 2 条，全部属于 A 班且标签为「第一章」
- **AND** 按标题升序排列，同标题按 id 降序；不含 B 班标题

#### Scenario: 排序白名单

- **GIVEN** A 班有创建时间、更新时间、标题各不相同的材料
- **WHEN** 依次使用 `sort=created_desc`、`created_asc`、`updated_desc`、`updated_asc`、`title_asc`、`title_desc`
- **THEN** 六次请求都返回 200
- **AND** 顺序分别符合对应字段和方向，同值按 `id DESC`

#### Scenario: 非法排序

- **GIVEN** 已登录用户
- **WHEN** 请求 `GET /api/materials?sort=popular_desc` 或 `sort=title`
- **THEN** 响应 400，`error=invalid_pagination`
- **AND** 响应不含材料数据

#### Scenario: 非法分页

- **GIVEN** 已登录用户
- **WHEN** 请求 `page_size=101` 或 `page=0`
- **THEN** 响应 400，`error=invalid_pagination`
- **AND** 响应不含材料数据

#### Scenario: 重命名与标签

- **GIVEN** `teacher_a` 已登录，本班材料 id=1
- **WHEN** PATCH `{"title":"第一章讲义","tags":["第一章","实验"]}`
- **THEN** 响应 200，详情中的标题和标签更新
- **AND** 本班同名标签只保留一行
- **AND** 重命名不生成新版本，不触发重新索引

#### Scenario: 标题边界

- **GIVEN** `teacher_a` 已登录，本班材料 id=1
- **WHEN** PATCH 提交空标题、全空白标题或 256 字符标题
- **THEN** 每个请求都返回 400 `invalid_request`
- **AND** 标题、标签、版本和索引状态都不变

#### Scenario: 未知标签筛选返回空列表

- **GIVEN** A 班没有名为「不存在」的标签
- **WHEN** 请求 `GET /api/materials?tag=不存在`
- **THEN** 响应 200，`items=[]`，`total=0`
- **AND** `tags` 表不新增「不存在」

#### Scenario: PATCH 中的未知标签被创建

- **GIVEN** A 班没有名为「新标签」的标签
- **WHEN** 教师 PATCH `{"tags":["新标签","新标签"]}`
- **THEN** 响应 200，材料只关联一个「新标签」
- **AND** `tags` 表在 A 班新增一行，不出现重复

#### Scenario: 学生修改被拒绝

- **GIVEN** `student_a1` 已登录
- **WHEN** PATCH `/api/materials/1` 提交新标题或标签
- **THEN** 响应 403，标题和标签不变
- **AND** `material_versions` 不新增

#### Scenario: 跨班修改同形 404

- **GIVEN** `teacher_b` 属于 B 班，A 班材料 id=1
- **WHEN** PATCH `/api/materials/1`
- **THEN** 响应 404，响应体与 PATCH 不存在的 id 相同
- **AND** A 班材料的标题和标签不变

#### Scenario: 标签边界

- **GIVEN** `teacher_a` 已登录
- **WHEN** 提交长度为 33 的标签，或给一份材料提交 11 个标签
- **THEN** 响应 400，`error=invalid_tag`
- **AND** 标签表和关联表都不新增

#### Scenario: 部分更新与清空标签

- **GIVEN** 材料 id=1 的标题为「旧标题」，标签为 `["第一章","实验"]`
- **WHEN** PATCH 只提交 `{"tags":["第一章"]}`，再提交 `{"tags":[]}`
- **THEN** 第一次后标题仍为「旧标题」，标签只剩「第一章」
- **AND** 第二次后标签为空，标题不变
- **AND** 两次都不生成新版本，不触发重新索引

### Requirement: 在线编辑、版本历史与文件替换

教师 MUST 编辑 txt/md、替换 PDF/DOCX/PPTX 并管理版本。PUT content 接受 {body,change_note,base_version}；body ≤MAX_UPLOAD_BYTES，change_note ≤200，超限 MUST 400/413；非文本 MUST 400 not_editable。POST file MUST 复用抽取，只接受同 file_type 二进制；文本 MUST 400 not_replaceable，类型不同 MUST 400 type_mismatch。保存/替换/恢复 MUST 追加版本、current_version+1 并排队索引；base_version 不匹配 MUST 409 version_conflict，文本带 body，二进制带 latest_file_url。版本接口 MUST 仅本班教师；文本版本 MUST 400；学生 MUST 403；跨班/不存在/非法 MUST 404。编辑页桌面 MUST 左编辑右预览，窄屏 MUST 堆叠；预览不得执行脚本；冲突 MUST 显示差异并可覆盖/放弃。

#### Scenario: 编辑生成新版本并重建索引

- **GIVEN** `teacher_a` 已登录，材料 id=1 的 `current_version=1`，正文含「旧内容」
- **WHEN** `PUT /api/materials/1/content` 提交 `{body:"新内容", change_note:"改错字", base_version:1}`
- **THEN** 响应 200，`current_version=2`
- **AND** `material_versions` 有 v1、v2，v1 正文仍含「旧内容」
- **AND** `index_status=pending`；ready 后 `keyword` 检索「新内容」命中，检索「旧内容」不命中

#### Scenario: 修改说明边界

- **GIVEN** 材料 id=1 的 `current_version=1`，教师分别提交 200 字符和 201 字符的 `change_note`
- **WHEN** 调用 `PUT /api/materials/1/content`
- **THEN** 200 字符的请求返回 200 并新增 v2
- **AND** 201 字符的请求返回 400 `invalid_request`，不新增版本
- **AND** `current_version` 保持提交前的值

#### Scenario: 正文超限返回 413

- **GIVEN** 材料 id=1 为 `.md`，`current_version=1`
- **WHEN** `PUT /api/materials/1/content` 提交超过 `MAX_UPLOAD_BYTES` 的 `body`
- **THEN** 响应 413，`error=payload_too_large`
- **AND** 不新增版本，`current_version` 不变

#### Scenario: 并发编辑冲突

- **GIVEN** 两个浏览器窗口都以 `base_version=1` 打开同一份材料
- **WHEN** 窗口 A 保存成功，窗口 B 再次保存
- **THEN** 窗口 B 得到 409，响应含 `error=version_conflict`、`current_version=2` 和最新正文
- **AND** v2 内容仍是 A 的正文，没有被覆盖
- **AND** B 以 `base_version=2` 重新提交后成功生成 v3

#### Scenario: 冲突差异与覆盖

- **GIVEN** 窗口 B 收到 409 和最新正文，页面显示本地草稿与最新正文的差异
- **WHEN** 教师选择「覆盖」并以 `base_version=2` 提交
- **THEN** 请求成功生成 v3，正文为本地草稿
- **AND** v2 仍保留在版本历史中
- **AND** 差异视图列出新增和删除行

#### Scenario: 冲突差异与放弃

- **GIVEN** 窗口 B 收到 409 和最新正文
- **WHEN** 教师选择「放弃」本地草稿
- **THEN** 页面加载 v2 正文，`current_version` 仍为 2
- **AND** 不新增 v3，草稿键被删除
- **AND** 版本列表仍只有 v1、v2

#### Scenario: 编辑页左编辑右预览

- **GIVEN** 教师打开 `/materials/1/edit`，浏览器视口为 1440×900
- **WHEN** 输入 Markdown 正文
- **THEN** 左侧显示 textarea，右侧实时显示渲染预览
- **AND** 预览中的 `<script>` 只作为文本显示，不执行

#### Scenario: 窄屏编辑页上下堆叠

- **GIVEN** 教师打开 `/materials/1/edit`，浏览器视口为 390×844
- **WHEN** 页面渲染
- **THEN** 编辑器在上、预览在下，均可滚动
- **AND** 保存和冲突提示仍可操作

#### Scenario: 学生编辑被拒绝

- **GIVEN** `student_a1` 已登录
- **WHEN** 调用 `PUT /api/materials/1/content` 或 `POST /api/materials/1/file`
- **THEN** 响应 403，`error=forbidden`
- **AND** `material_versions` 行数不变，`current_version` 不变

#### Scenario: 跨班编辑同形 404

- **GIVEN** `teacher_b` 属于 B 班，A 班材料 id=1
- **WHEN** `PUT /api/materials/1/content`
- **THEN** 响应 404，响应体与不存在的 id 相同
- **AND** A 班版本表不变

#### Scenario: 非文本格式不可直接编辑

- **GIVEN** 材料 id=1 的 `file_type=pdf`
- **WHEN** `PUT /api/materials/1/content`
- **THEN** 响应 400，`error=not_editable`
- **AND** `current_version` 和版本表不变

#### Scenario: 恢复不改写历史

- **GIVEN** 材料已有 v1、v2、v3
- **WHEN** 教师以 `base_version=3` 恢复 v1
- **THEN** 响应 200，新增 v4，正文等于 v1
- **AND** v1、v2、v3 的内容不变
- **AND** `index_status=pending`，ready 后可检索 v1 的内容

#### Scenario: 版本列表与差异

- **GIVEN** 材料已有 v1、v2、v3
- **WHEN** 调用 `GET /api/materials/1/versions`，并在前端选择 v1 与 v3
- **THEN** 响应 200，返回 3 条元数据（版本号、类型、编辑人、修改说明、时间）
- **AND** 前端差异视图列出新增和删除行，不修改任何版本
- **AND** PDF/DOCX/PPTX 的版本比较只显示元数据和文件下载，不做文本 diff

#### Scenario: 读取旧版本文件

- **GIVEN** PDF 材料 id=1 有 v1、v2 两个版本
- **WHEN** 教师请求 `GET /api/materials/1/versions/1/file`
- **THEN** 响应 200，`Content-Disposition` 以 `attachment` 开头，内容是 v1 文件
- **AND** 请求不存在的 v3 返回 404；对 `.md` 版本调用该接口返回 400 `not_replaceable`

#### Scenario: 替换成功生成新版本

- **GIVEN** 材料 id=1 为 PDF，`current_version=1`，v1 文件可下载
- **WHEN** `POST /api/materials/1/file` 上传一份合法 PDF，`base_version=1`
- **THEN** 响应 200，`current_version=2`，`material_versions` 新增 v2
- **AND** v1 文件仍可下载，`index_status=pending`
- **AND** ready 后检索命中新 PDF 的正文

#### Scenario: 替换失败保留旧数据

- **GIVEN** 材料 id=1 为 PDF，v1 可用
- **WHEN** `POST /api/materials/1/file` 上传一个损坏 PDF，`base_version=1`
- **THEN** 响应 400，`error=invalid_file`
- **AND** 旧文件、`knowledge_entries.body` 和 v1 都保留
- **AND** 不新增 v2，`current_version` 仍为 1

#### Scenario: 文本格式不走文件替换

- **GIVEN** 材料 id=1 为 `.md`，`current_version=1`
- **WHEN** `POST /api/materials/1/file` 上传一个 `.md` 文件，`base_version=1`
- **THEN** 响应 400，`error=not_replaceable`
- **AND** `current_version` 和版本表不变，响应提示改用 `PUT /api/materials/1/content`

#### Scenario: 替换文件类型必须一致

- **GIVEN** 材料 id=1 为 PDF，`current_version=1`
- **WHEN** `POST /api/materials/1/file` 上传一个 `.docx` 文件，`base_version=1`
- **THEN** 响应 400，`error=type_mismatch`
- **AND** 旧文件、旧正文、v1 和 `current_version` 都不变

#### Scenario: 跨班替换同形 404

- **GIVEN** A 班 PDF 材料 id=1，`teacher_b` 属于 B 班
- **WHEN** `teacher_b` 调用 `POST /api/materials/1/file`
- **THEN** 响应 404，响应体与不存在的 id 相同
- **AND** A 班文件、版本和 `current_version` 都不变

#### Scenario: 学生不能读版本

- **GIVEN** `student_a1` 已登录，本班材料 id=1 有版本
- **WHEN** 请求版本列表、版本详情或版本文件
- **THEN** 每个响应都是 403，`error=forbidden`
- **AND** 不返回版本正文、文件或修改说明

### Requirement: 原文大纲、引用定位与阅读进度

详情 MUST 返回 outline：ATX 标题的 level/text/offset。引用 MUST 携带 material_id/version/start/end/excerpt，PDF 另带 start_page/end_page，PPT 另带 start_slide/end_slide；start 含、end 不含，单位为当前正文 Unicode 码点。前端 MUST 按码点高亮，不得用切片 id 猜位置。旧版本引用 MUST 显示「原文已更新」和旧 excerpt；越界 MUST 只显示摘录，不得 500。学生 MUST 能记录 {version,position,completed}；version MUST 等于 current_version，否则 409 version_conflict；position MUST 0 至正文长度，越界 400 invalid_position；completed MUST 在进度 ≥95% 或显式标记时为 true；版本变化后 MUST 视为未读；服务端 MUST 只从会话取 user_id，前端滚动停止 2 秒后最多上报一次。

#### Scenario: 大纲与跳转

- **GIVEN** 材料正文含 `# 第一章`、`## 1.1 函数`、`### 例题`
- **WHEN** 调用材料详情并点击大纲中的「1.1 函数」
- **THEN** `outline` 含 3 项，level 分别为 1、2、3，offset 指向标题起始码点
- **AND** 页面滚动到该标题；刷新后仍能通过大纲再次定位

#### Scenario: 引用按码点高亮

- **GIVEN** 正文为「😀😀单调递增」，引用为 `start=2,end=6`
- **WHEN** 从检索命中打开详情
- **THEN** 高亮「单调递增」四个字符，不因 emoji 的 UTF-16 长度而偏移
- **AND** 页面显示切片序号；若为 PDF 则显示起止页码

#### Scenario: PDF 引用显示起止页

- **GIVEN** 引用为 `start_page=4,end_page=5,version=2`
- **WHEN** 前端渲染该引用
- **THEN** 页面显示「第 4–5 页」
- **AND** 高亮使用 `start/end` 码点，不把页码当作字符偏移

#### Scenario: PPT 引用显示起止幻灯片

- **GIVEN** 引用为 `start_slide=2,end_slide=3,version=1`
- **WHEN** 前端渲染该引用
- **THEN** 页面显示「第 2–3 张」
- **AND** 响应不含 `start_page`/`end_page`

#### Scenario: 旧版本引用提示

- **GIVEN** 引用基于 v1，材料当前为 v2
- **WHEN** 打开该引用
- **THEN** 显示「原文已更新」和 v1 的 `excerpt`
- **AND** 提供「打开当前版本」入口，不把 v1 的偏移直接套到 v2 上高亮

#### Scenario: 越界范围

- **GIVEN** 引用为 `start=100,end=200`，当前正文只有 50 个码点
- **WHEN** 打开详情
- **THEN** 页面正常渲染并显示摘录，不高亮，不出现 500
- **AND** 不修改材料或版本数据

#### Scenario: 阅读位置恢复

- **GIVEN** `student_a1` 打开材料 id=1，正文有 2000 个码点
- **WHEN** 滚动到 position=1200，停止 2 秒后前端上报，然后关闭并重新打开
- **THEN** `PUT` 返回 204，`material_reads` 只有一行 `(student_a1,1)`
- **AND** 重新打开时滚动到 position=1200；2 秒内多次滚动只产生 1 次请求

#### Scenario: 完成判定达到 95%

- **GIVEN** 材料正文有 2000 个码点，`current_version=1`
- **WHEN** 学生上报 `position=1900` 且 `completed=false`
- **THEN** 服务端保存 `completed=true`
- **AND** 列表和 `GET /api/recent` 把该材料标为已读

#### Scenario: 显式标记已读完

- **GIVEN** 材料正文有 2000 个码点，学生只读到 position=100
- **WHEN** 学生显式提交 `completed=true`
- **THEN** 服务端保存 `completed=true`
- **AND** 列表和最近阅读显示已读

#### Scenario: 版本变化后未读

- **GIVEN** 学生在 v1 已 `completed=true`
- **WHEN** 教师保存 v2
- **THEN** 列表 `read` 变为 `false`，最近阅读不再把该材料标为已读
- **AND** 学生打开 v2 后重新上报进度

#### Scenario: 用户之间不共享进度

- **GIVEN** `student_a1` 和 `student_a2` 同属 A 班
- **WHEN** `student_a1` 在 id=1 记录 position=1200
- **THEN** `student_a2` 打开 id=1 时 position 为 0 或自己的记录
- **AND** `student_a2` 的 PUT 不覆盖 `student_a1` 的行

#### Scenario: 客户端伪造 user_id 被忽略

- **GIVEN** `student_a1` 已登录
- **WHEN** `PUT` progress 请求体附带 `user_id: 999`
- **THEN** 只写入 `student_a1` 的行，999 没有记录
- **AND** 响应不返回其他用户数据

#### Scenario: 私有数据同形 404

- **GIVEN** A 班用户、B 班材料 id=99、A 班已删除材料 id=98、永不存在的 id=1000
- **WHEN** 分别请求这三个 id 的详情、progress 和 favorite
- **THEN** 所有请求的响应状态都是 404，响应体逐字节相同
- **AND** 响应不含标题、用户名、路径或资源是否存在的信息
- **AND** 请求体或查询参数附带 `user_id=<他人>` 不改变当前会话用户的结果

#### Scenario: 无进度与旧版本进度

- **GIVEN** `student_a1` 对 id=1 没有进度；id=2 有 version=1、position=500 的记录，当前版本已到 2、正文 300 个码点
- **WHEN** 学生 GET 两个材料的 progress
- **THEN** id=1 返回 200 `{version:2,position:0,completed:false,updated_at:null}`
- **AND** id=2 返回 200 `{version:1,position:300,completed:false,stale:true}`
- **AND** 下一次 PUT 覆盖旧记录

#### Scenario: 教师只看到自己的

- **GIVEN** `teacher_a` 和 `student_a1` 同属 A 班，`student_a1` 有阅读记录
- **WHEN** `teacher_a` 请求自己的 progress 和 favorites
- **THEN** 只返回 `teacher_a` 自己的记录，或空列表
- **AND** 不存在按学生 id 查询其进度的接口

#### Scenario: 版本和位置边界

- **GIVEN** 材料 id=1 的 `current_version=2`，正文 100 个码点
- **WHEN** 学生 PUT `{version:1,position:10,completed:false}`，再 PUT `{version:2,position:101,completed:false}`
- **THEN** 第一次返回 409 `version_conflict`
- **AND** 第二次返回 400 `invalid_position`
- **AND** `material_reads` 没有新增或更新

### Requirement: 最近阅读、已读状态与权限边界

`GET /api/recent` MUST 返回当前用户最近阅读最多 5 条，按 `updated_at DESC,id DESC`，只含本班未删除材料；首页 MUST 显示最近阅读并可直接打开。`GET /api/materials` 的 `items.read` MUST 只对当前学生按 `completed` 计算，教师一律 `false`；材料版本变化后 MUST 视为未读。`GET /api/favorites` MUST 只返回本人收藏。新接口 MUST 复用 security-hardening 的 Cookie CSRF/Origin 校验：Cookie 写请求缺失或错误 `X-CSRF-Token` MUST 403 `csrf_invalid`，跨源 Origin MUST 403；Bearer MUST 免 token；未登录 MUST 401。按 id 资源 MUST 先读整行再校验班级和归属；跨班、不存在、已删除、非法 id MUST 返回逐字节相同的 404 `{"error":"not_found"}`；学生调用教师写接口 MUST 一律 403。

#### Scenario: 收藏与取消

- **GIVEN** `student_a1` 已登录
- **WHEN** `PUT` favorite，然后 `GET /api/favorites`，再 `DELETE` favorite
- **THEN** 第一次返回 204，收藏列表含 id=1，DELETE 后列表为空
- **AND** 重复 PUT 仍返回 204，不产生重复行

#### Scenario: 最近阅读按时间倒序最多 5 条

- **GIVEN** 学生最近阅读了 7 份未删除材料，`updated_at` 各不相同
- **WHEN** 请求 `GET /api/recent`
- **THEN** 响应 200，items 为 5 条
- **AND** 按 `updated_at DESC, id DESC` 排列
- **AND** 不含已删除或跨班材料

#### Scenario: 首页显示最近阅读

- **GIVEN** 学生有至少 1 条阅读记录
- **WHEN** 打开首页 `/`
- **THEN** 页面显示最近阅读区块，最多 5 条
- **AND** 点击条目能打开对应材料详情

#### Scenario: 列表已读与版本变化未读

- **GIVEN** 学生在 v1 已读完材料 id=1，另有一份未读 id=2
- **WHEN** 请求 `GET /api/materials`
- **THEN** id=1 的 `read=true`，id=2 的 `read=false`
- **AND** 教师保存 v2 后再次请求，id=1 的 `read=false`

#### Scenario: 教师列表 read 一律为 false

- **GIVEN** `teacher_a` 与本班学生都能看到材料 id=1
- **WHEN** 教师请求 `GET /api/materials`
- **THEN** id=1 的 `read=false`
- **AND** 不返回学生的 `completed` 或阅读位置

#### Scenario: 最近阅读排除已删除

- **GIVEN** 学生最近阅读过 id=1，教师已删除 id=1
- **WHEN** 学生请求 `GET /api/recent`
- **THEN** items 不含 id=1
- **AND 请求返回 200，不返回 404**

#### Scenario: 新接口未登录返回 401

- **GIVEN** 请求没有会话 Cookie 和 Bearer 令牌
- **WHEN** 请求 `GET /api/recent`、`GET /api/favorites` 或 `GET /api/materials`
- **THEN** 每个响应都是 401 `unauthorized`
- **AND** 响应体不含材料标题、阅读位置或收藏

#### Scenario: Cookie 写请求缺少 CSRF 返回 403

- **GIVEN** 已登录的 Cookie 会话，未携带 `X-CSRF-Token`
- **WHEN** 调用 `PATCH /api/materials/1`、`PUT /api/materials/1/progress` 或 `DELETE /api/materials/1`
- **THEN** 每个响应都是 403 `csrf_invalid`
- **AND** 材料、版本、标签和阅读记录都不变

#### Scenario: 跨源 Origin 返回 403

- **GIVEN** 已登录的 Cookie 会话和有效 `X-CSRF-Token`
- **WHEN** 写请求带 `Origin: https://evil.example`
- **THEN** 响应 403 `csrf_invalid`
- **AND** 业务数据不变

#### Scenario: Bearer 免 CSRF

- **GIVEN** 验收脚本持有 `POST /api/login` 返回的 Bearer 令牌
- **WHEN** 不带 `X-CSRF-Token` 调用 `PATCH /api/materials/1`
- **THEN** 请求不因 CSRF 被拒绝
- **AND** 仍按角色、班级和 `base_version` 规则判定

#### Scenario: 新资源统一 404

- **GIVEN** A 班教师、B 班材料 id=99、不存在的 id=1000
- **WHEN** 分别请求 id=99 的版本列表、restore、progress、favorite，以及 id=1000 的详情
- **THEN** 每个请求的响应状态、响应头和 body 都相同：404 加 `{"error":"not_found"}`
- **AND** 响应不出现「forbidden」「cross-class」等可区分文案

#### Scenario: 非法 id

- **GIVEN** 已登录用户
- **WHEN** 请求 `/api/materials/abc`、`/api/materials/-1` 和 `/api/materials/0`
- **THEN** 三次都是同形 404，不是 400 或 500
- **AND** 不执行任何数据库写入

#### Scenario: 学生调用教师写接口

- **GIVEN** `student_a1` 已登录
- **WHEN** 依次调用 PATCH、DELETE、restore、purge、`PUT content`、`POST file` 和 reindex
- **THEN** 每个请求都返回 403 和 `{"error":"forbidden"}`
- **AND** 材料、版本、切片和标签行数都不变
