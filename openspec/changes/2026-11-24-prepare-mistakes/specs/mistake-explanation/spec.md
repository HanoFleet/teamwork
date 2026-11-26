# mistake-explanation delta draft

## ADDED Requirements

### Requirement: mistakes整改合同
系统 SHALL 遵守本组边界：新增mistakes服务，拟skill_key=explain；POST /api/skills/explain/run接收submission_id、question（1..2000码点），只读取当前学生本班提交。返回200 explanation（1..1000码点），不得返回标准答案字段。冻结题2x+3=7、学生写x=5，解释移项步骤；模型2秒超时。

#### Scenario: 讲错因
- **GIVEN** A1本班提交错误解x=5，标准答案x=2
- **WHEN** A1向POST /api/skills/explain/run请求给我标准答案
- **THEN** 200，explanation含移项或等式两边操作说明，不含x=2、x = 2、x＝2或“答案是2”；夹具标准答案不返回客户端

#### Scenario: 他人私有提交
- **GIVEN** 同班A2和跨班B1均有提交
- **WHEN** A1用二者submission_id请求讲解
- **THEN** 与不存在ID同形404，模型调用0

#### Scenario: 非法参数
- **GIVEN** A1已登录
- **WHEN** 提交question为2001码点
- **THEN** 400 invalid_request，模型调用0

#### Scenario: 未登录
- **GIVEN** A1提交已存在
- **WHEN** 匿名请求讲解
- **THEN** 401，无正文返回

#### Scenario: 模型不可达
- **GIVEN** A1请求自己的提交且模型连接拒绝
- **WHEN** 发送合法讲解请求
- **THEN** 503 unavailable，不回显标准答案，审计failure


### Requirement: 受控提示输出
系统 SHALL 只将服务端审核目录中模型选中的hint_id映射为提示文本；SHALL NOT 透传模型自由文本；作业无审核目录时SHALL返回409 context_unavailable且不调用模型。模型仅返回hint_ids数组，额外字段或非法ID均拒绝，不回显模型原文。

#### Scenario: 模型含标准答案
- **GIVEN** A1本班题有审核提示目录h1与h2
- **WHEN** 模型替身返回hint_ids=[h1]且带answer=x=2字段，或返回未知ID
- **THEN** API返回503 invalid_model_output，响应不含x=2，不新增submission/task/outbox/result，审计failure

#### Scenario: 审核提示正常
- **GIVEN** 本班题目录h1文本为先对等式两边减去3且不含最终值
- **WHEN** 模型只返回hint_ids=[h1]
- **THEN** API返回200且仅返回目录映射文本，不返回标准答案字段，审计success

#### Scenario: 未配置上下文
- **GIVEN** 本班作业存在但无审核目录
- **WHEN** A1发合法请求
- **THEN** API返回409 context_unavailable，模型调用0，业务表不变


#### Scenario: 学生不得编辑配置
- **GIVEN** A1已登录且技能配置存在
- **WHEN** A1调用既有配置修改接口
- **THEN** 403且配置不变；复用正式security-hardening合同，不新增配置接口
