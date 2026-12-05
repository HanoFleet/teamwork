# knowledge-retrieval Specification

## Purpose

规定本班知识库检索：后台切片入库、三种检索模式、出处可回溯、班级隔离，以及没有依据时不得生成回答。本 change 修改索引时机、原文坐标、页码/幻灯片字段、重建参数和引用版本；未列出的既有条款继续有效。

## MODIFIED Requirements

### Requirement: 上传后切分并建立索引

提交后 MUST 后台切分写 `knowledge_chunks`，每批32条嵌入并写 Qdrant。任务 MUST 绑定 `material_id/version/generation`；若版本变化或材料不存在，MUST NOT 切换 `current_generation`，只清新 generation。上传 MUST 索引前返回 201；材料 MUST 暴露 `pending/indexing/ready/failed` 和 `index_error`。向量主键 MUST 等于切片 id 和 payload `chunk_id`；payload MUST 只含班级、材料、知识条目、切片 id、序号和 generation，MUST NOT 含正文。未指定策略 MUST 用 `auto`：800 字窗口、80 字重叠，优先空行/换行/句号。种子和启动时 `pending/indexing` MUST 重排。`knowledge_entries.body` MUST 是当前原文，预处理不得改写。迁移前切片 MUST 保留 `generation=0` legacy，可检索但不高亮。

#### Scenario: 上传后本班可按原文检索

- **GIVEN** `teacher_a` 持有有效会话，A 班已有可用的嵌入和 Qdrant
- **WHEN** 上传一份含「单调递增」的合法材料，等待 `index_status=ready`
- **THEN** 上传响应为 201，初始状态为 `pending` 或 `indexing`
- **AND** 以该教师会话调用 `keyword` 检索「单调递增」得到该材料命中
- **AND** 命中带材料标题、切片序号、`version=1` 和原文区间

#### Scenario: 嵌入失败时原文仍在

- **GIVEN** 嵌入服务对某条切片返回错误
- **WHEN** 教师上传该材料
- **THEN** 材料行、版本 1 和知识库正文仍然存在
- **AND** `index_status=failed`，`index_error` 非空
- **AND** Qdrant 中没有这条不完整向量，教师可以调用 reindex 重试

#### Scenario: 未指定策略按自动窗口切分

- **GIVEN** 教师上传或重建索引时不传策略，或策略为空
- **WHEN** 后台索引执行
- **THEN** 系统按 `auto` 切分：窗口最大 800 字、重叠 80 字
- **AND** 请求里另行填写的长度与预处理参数不生效

#### Scenario: 索引状态可观察

- **GIVEN** 教师上传一份合法材料
- **WHEN** 立即查询材料详情，然后每 2 秒查询一次
- **THEN** 第一次为 `pending` 或 `indexing`
- **AND** 完成后变为 `ready`；失败时为 `failed` 且带 `index_error`
- **AND** 状态变化不需要重新上传

#### Scenario: 重启补排未完成索引

- **GIVEN** 两份材料分别处于 `pending` 和 `indexing`，api 被停止
- **WHEN** api 重新启动
- **THEN** 两份材料重新进入队列
- **AND** 最终都变为 `ready`，或失败并记录原因
- **AND** 已 ready 的材料不重复索引，版本和切片 id 不变化

#### Scenario: 向量 payload 不含正文

- **GIVEN** 一份材料已完成索引
- **WHEN** 直接查询 Qdrant 的该材料点
- **THEN** payload 只含 `class_id`、`material_id`、`knowledge_entry_id`、`chunk_id`、`chunk_index`、`generation`
- **AND** payload 不含 `chunk_text`、正文摘录或密钥

#### Scenario: 旧 generation 在新索引就绪前可用

- **GIVEN** 材料已有 `generation=1` 的 ready 切片，教师触发重建
- **WHEN** 新 generation 尚未完成
- **THEN** 检索仍返回旧 generation 的命中
- **AND** 旧切片的 `start/end` 若为 legacy，则前端只显示摘录，不强行高亮

#### Scenario: legacy generation 0 可检索但不保证高亮

- **GIVEN** 材料只有迁移前写入的 `generation=0` 切片，且状态为 `ready`
- **WHEN** 学生用原文词做 `keyword` 检索
- **THEN** 命中仍返回该材料
- **AND** 响应带 `version` 和 `excerpt`，但 `start/end` 只作为 legacy 提示，前端不高亮
- **AND** 重建到新 generation 后同一命中恢复可高亮

### Requirement: 三种检索模式

MUST 提供 `keyword/vector/hybrid`，默认 `hybrid`；空查询 400。搜索 MAY 带 `scope:{material_ids?,tag?}`，同现取交集；id MUST 属本班，跨班/删除/不存在 MUST 404；省略不限，空数组无结果；tag≤32；省略 scope 为全班。`keyword` MUST 只查 ngram 索引、当前 generation 的 `ready` 切片，SQL MUST 带 `materials.deleted_at IS NULL`，不调嵌入/Qdrant。`vector` MUST 向量化后按班级/generation 查 Qdrant，丢弃余弦 <0.35，按主键回 MySQL 取正文并过滤 `deleted_at IS NULL`。`hybrid` MUST 两路并行，各过滤后用 RRF（k=60）融合；缺席一路不计分；回表过滤已删除。摘录 MUST 取自 MySQL `chunk_text`。Qdrant 不可用时 keyword MUST 返回，vector/hybrid MUST 503，不得编造。

#### Scenario: 原文用词走关键字路径

- **GIVEN** A 班用户持有有效会话，预置讲义已 ready
- **WHEN** 以模式 `keyword` 检索预置讲义中出现的「单调递增」
- **THEN** 响应为 200，`hits` 含 A 班该讲义的切片
- **AND** 本次请求不产生问句向量，也不访问 Qdrant

#### Scenario: 同义改写走向量路径

- **GIVEN** A 班材料已 ready，问句未在原文中出现
- **WHEN** 以模式 `vector` 检索「自变量变大时函数值跟着变大」
- **THEN** 若存在余弦相似度不低于 0.35 的本班切片，`hits` 非空，并按相似度从高到低
- **AND** 摘录仍来自 MySQL 切片正文，响应不含向量分量

#### Scenario: 混合按名次融合而不是加分

- **GIVEN** 同一问句在关键字和向量两路都有命中
- **WHEN** 分别以 `keyword`、`vector`、`hybrid` 检索
- **THEN** `hybrid` 的排序由 RRF（`k = 60`）决定，两路都出现的切片更靠前
- **AND** 响应可对照两路的 `score` 与 `rank`，不得把全文相关度与余弦相似度直接相加

#### Scenario: Qdrant 停止时关键字仍可用

- **GIVEN** Qdrant 容器已停止
- **WHEN** A 班用户分别用 `keyword`、`vector` 和 `hybrid` 检索本班原文用词
- **THEN** `keyword` 仍返回 200 且能给出本班摘录
- **AND** `vector` 与 `hybrid` 返回 503，`error=unavailable`

#### Scenario: 空查询被拒绝

- **GIVEN** 已登录用户
- **WHEN** 提交空白或只含空白的检索问句
- **THEN** 响应状态为 400，`error=invalid_query`
- **AND** 不调用嵌入，不查询 Qdrant

#### Scenario: 非当前 generation 不参与检索

- **GIVEN** 材料同时存在 generation 0 和 generation 2 的切片，当前 generation 为 2
- **WHEN** 以 `keyword` 和 `vector` 检索该材料独有词
- **THEN** 只返回 generation 2 的切片
- **AND** generation 0 的切片不进入结果

#### Scenario: 未 ready 切片不参与检索

- **GIVEN** 材料的当前版本有 `pending`、`failed` 和 `ready` 三种切片
- **WHEN** 用户检索当前版本独有词
- **THEN** 只有 `ready` 切片进入结果
- **AND** `pending` 和 `failed` 切片不贡献分数，也不触发嵌入

#### Scenario: scope 限定材料与标签

- **GIVEN** A 班材料 m1 标签为「第一章」，m2 无标签；B 班材料 m3
- **WHEN** A 班用户以 `keyword` 检索并在 `scope` 中分别指定 `{material_ids:[m1]}`、`{tag:"第一章"}`、`{material_ids:[m3]}`
- **THEN** 前两次只返回 m1 的命中
- **AND** 第三次因为 m3 不属于本班而返回同形 404
- **AND** 空 `scope` 与不传 `scope` 结果相同

#### Scenario: 已删除材料不参与三种检索

- **GIVEN** A 班材料 m1 已软删除且仍留有旧切片，m2 未删除
- **WHEN** A 班用户分别用 `keyword`、`vector`、`hybrid` 检索 m1 独有词
- **THEN** 三种模式都不返回 m1
- **AND** 检索 m2 独有词时仍能返回 m2

### Requirement: 命中必须可回溯至原文

每条命中 MUST 包含材料 id、材料标题、`version`、切片序号、`start`、`end`、`excerpt`；PDF 另带 `start_page`、`end_page`，PPT 另带 `start_slide`、`end_slide`。`start` 含、`end` 不含，单位是当前版本正文的 Unicode 码点。调用方 MUST 能用材料 id 打开本班材料详情。摘录 MUST 来自 MySQL，MUST NOT 来自 Qdrant payload。所选模式过滤后没有候选时，响应 MUST 为 200，`hits` 为空，并给出文案「资料中未找到相关内容」。系统 MUST NOT 用低于阈值的切片凑数。跨页切片 MUST 报告切片起始页或起始幻灯片；页码缺失时 MUST NOT 编造。

#### Scenario: 命中带出处字段

- **GIVEN** 本班检索返回至少一条 `hits`
- **WHEN** 检查响应
- **THEN** 每条都有材料 id、标题、`version`、切片序号、字符区间、摘录和切片起始页或幻灯片字段
- **AND** 用其中的材料 id 调用本班详情接口可以打开该材料

#### Scenario: 本班没有依据时不凑数

- **GIVEN** A 班用户，本班材料不含天气或比分内容
- **WHEN** 以模式 `hybrid` 检索「今日天气」或「比赛比分」
- **THEN** 响应为 200，`hits` 为空
- **AND** 文案为「资料中未找到相关内容」

#### Scenario: 引用带版本和 PDF 起止页

- **GIVEN** 一份 PDF 材料已 ready，当前版本为 2
- **WHEN** 检索命中第 5 页的一段
- **THEN** 命中含 `version=2`、`start_page=5`、`end_page=5` 和 `excerpt`
- **AND** `start`、`end` 指向版本 2 原文的码点，而不是预处理后的文本

#### Scenario: 引用带 PPT 起止幻灯片

- **GIVEN** 一份 PPTX 材料已 ready，当前版本为 1
- **WHEN** 检索命中第 3 张幻灯片的一段
- **THEN** 命中含 `version=1`、`start_slide=3`、`end_slide=3` 和 `excerpt`
- **AND** 响应不含 `start_page`/`end_page`

#### Scenario: 码点区间可高亮

- **GIVEN** 材料正文在命中位置之前含 emoji
- **WHEN** 前端按 `start` 和 `end` 截取正文
- **THEN** 截取出的文本与 `excerpt` 一致
- **AND** 不会因为 UTF-16 长度差异而偏移

#### Scenario: 旧版本引用仍可解释

- **GIVEN** 一条引用保存了 `version=1`，材料当前版本为 3
- **WHEN** 用户打开该引用
- **THEN** 响应仍返回引用当时的 `excerpt` 和 `version=1`
- **AND** 前端显示「原文已更新」，不把 v1 的偏移直接套到 v3

#### Scenario: 页码缺失不编造

- **GIVEN** 一份抽取时没有页码表的 PDF，命中只有 `start`/`end` 和 `excerpt`
- **WHEN** 前端渲染该命中
- **THEN** 响应不含 `start_page`/`end_page`
- **AND** 页面不显示页码，不出现 500

### Requirement: 检索侧的班级隔离

检索接口 MUST 只使用会话中的 `class_id`。查询参数、JSON 正文和请求头里的 `class_id` MUST 在解析后丢弃。关键字路径的 SQL MUST 带 `class_id = 会话班级`、`materials.deleted_at IS NULL`，且只检索当前 generation 中 `index_status='ready'` 的切片。向量路径的 Qdrant 查询 MUST 带同一 `class_id` 和 `generation` 过滤；回 MySQL 取正文时 MUST 再次核对班级和 `materials.deleted_at IS NULL`。payload 中的编号 MUST NOT 单独作为正文来源。跨班检索 MUST 返回 200 且 `hits` 为空（或同一句「资料中未找到相关内容」），MUST NOT 用 403 或 404 暗示该词属于其他班。按材料 id 打开详情仍遵守 `auth-upload`：跨班与不存在都是同形 404。

#### Scenario: 请求里的班级字段不改变过滤

- **GIVEN** `teacher_a` 属于 A 班，B 班正文只出现「牛顿定律」
- **WHEN** 检索「牛顿定律」，并在请求体或查询参数中写入 B 班的 `class_id`
- **THEN** 两次结果都是 200，`hits` 为空
- **AND** 结果中不出现「B班-牛顿定律笔记」的标题或摘录

#### Scenario: 关键字与向量都按会话班级过滤

- **GIVEN** A 班用户持有有效会话
- **WHEN** 分别用 `keyword` 和 `vector` 检索 B 班独有用词
- **THEN** 两路都没有 B 班切片
- **AND** 回表查询使用的班级仍是会话中的 A 班

#### Scenario: 本班学生可以检索

- **GIVEN** `student_a1` 持有有效会话
- **WHEN** 以模式 `keyword` 检索本班讲义中的「单调递增」
- **THEN** 响应为 200，`hits` 含该讲义的切片
- **AND** 摘录可打开对应材料详情

#### Scenario: 跨班打开材料详情仍是 404

- **GIVEN** A 班用户，B 班存在材料 id=99
- **WHEN** 用 id=99 请求材料详情
- **THEN** 响应为 404，与请求不存在的 id 相同
- **AND** 这与检索接口返回空 `hits` 的 200 不是同一种响应

#### Scenario: 只检索当前 generation 的本班切片

- **GIVEN** A 班材料有旧 generation 和当前 generation 的切片
- **WHEN** A 班用户检索该材料独有词
- **THEN** 只返回当前 generation 中属于 A 班的切片
- **AND** 旧 generation 和 B 班切片都不出现

#### Scenario: 索引中编辑不切换旧版本

- **GIVEN** 材料 v1 正在 `indexing`，教师保存 v2
- **WHEN** v1 的 worker 完成
- **THEN** `current_generation` 不切换，v1 新 generation 被清理
- **AND** 材料保持 pending 等待 v2；v2 ready 后检索只使用 v2

#### Scenario: 已删除材料不出现在本班检索

- **GIVEN** A 班材料 m1 已软删除，m2 未删除
- **WHEN** A 班用户分别用 `keyword` 和 `vector` 检索两篇材料共有的词
- **THEN** 结果只含 m2
- **AND** m1 的切片和向量不参与评分或摘录

### Requirement: 三种切分策略与重建索引

MUST 支持 auto/custom/hierarchy。custom 长度 100–2000、重叠 0–0.5；hierarchy 按 Markdown 标题分章，过长套auto。reindex 接受 {strategy?,max_len?,overlap_ratio?}，默认auto；custom 必须同时给 max_len/overlap_ratio，缺失/越界 400 invalid_query。pending/indexing 时 reindex 202 并替换排队参数；在途 run 完成后按最新参数重排，不得并行 worker。上传/编辑/替换/恢复复用 index_strategy/index_max_len/index_overlap_ratio；reindex 显式传参同时更新三列，不得只更新 strategy。重建用新 generation 先写；成功后事务切换 current_generation、删旧切片，提交后删旧向量（不得事务内调 Qdrant）。重建期间旧索引可用；失败只清新generation。启动重排 pending/indexing；学生403。

#### Scenario: 更换策略必须显式重建

- **GIVEN** 同一份带标题的材料先用 `auto` 建好索引
- **WHEN** 教师用 `hierarchy` 重建并等待 ready
- **THEN** 重建成功后只保留 hierarchy generation 的切片和向量
- **AND** 原 auto 切片和向量已删除
- **AND** `knowledge_entries.body` 仍是当前版本原文

#### Scenario: 重建参数非法

- **GIVEN** 本班教师和一份已有索引的材料
- **WHEN** 调用 reindex，`strategy` 为 `unknown`，或 `custom` 的 `max_len=99`，或 `overlap_ratio=0.6`
- **THEN** 每次响应都是 400，`error=invalid_query`
- **AND** `current_generation`、切片和向量都不变

#### Scenario: 学生不得重建索引

- **GIVEN** `student_a1` 持有有效会话，本班材料 id=1
- **WHEN** 调用 `POST /api/materials/1/reindex`
- **THEN** 响应状态为 403，`error=forbidden`
- **AND** 该材料的切片行和向量记录都不变化

#### Scenario: 不重建则旧切片保留

- **GIVEN** 材料已经按 `auto` 建好索引
- **WHEN** 教师没有调用重建，只修改标题或标签
- **THEN** 旧切片和向量主键仍在
- **AND** 检索仍使用这些切片

#### Scenario: 重建返回 202 且期间旧索引可用

- **GIVEN** 材料当前 generation 为 1，已 ready
- **WHEN** 教师调用 reindex
- **THEN** 响应状态为 202，`index_status=pending`
- **AND** 在新 generation 完成前，检索仍返回 generation 1 的命中
- **AND** 完成后 `current_generation` 变为新值，旧切片和向量被删除

#### Scenario: 重建失败保留旧索引

- **GIVEN** 材料当前 generation 为 1，已 ready
- **WHEN** 重建过程中嵌入服务返回错误
- **THEN** 材料状态为 `failed`，`index_error` 非空
- **AND** 只清理新 generation 的切片和向量，generation 1 仍 ready 并可检索

#### Scenario: 重启补排未完成重建

- **GIVEN** 材料在重建过程中 api 被停止，状态为 `indexing`
- **WHEN** api 重新启动
- **THEN** 该材料重新排队
- **AND** 旧 generation 在重排完成前仍可检索
- **AND** 新 generation 成功后完成切换，失败则保留旧 generation

#### Scenario: reindex 持久化三列参数

- **GIVEN** 材料当前 `index_strategy=auto`、`index_max_len=800`、`index_overlap_ratio=0.000`
- **WHEN** 教师调用 reindex，传 `{strategy:"custom",max_len:1200,overlap_ratio:0.2}` 并等待 ready
- **THEN** `materials.index_strategy` 变为 `custom`，`index_max_len` 变为 1200，`index_overlap_ratio` 变为 0.200
- **AND** 下一次编辑或替换复用这三个值
- **AND** api 重启补排时仍使用这三个值
