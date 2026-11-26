# solution-guidance delta draft

## ADDED Requirements

### Requirement: guidance整改合同
系统 SHALL 遵守本组边界：新增业务服务solutionguidance，handler仅解析和授权。提议skill_key=guide，复用skills目录但扩展runSkill白名单。POST /api/skills/guide/run接收assignment_id与question（1..2000 Unicode码点）；服务按会话class_id读取作业后调用模型适配器，超时2秒；返回hints数组，每项1..500码点，1..3项。

#### Scenario: 引导不直接作答
- **GIVEN** A班学生和A班作业1存在，夹具题2x+3=7，标准答案x=2
- **WHEN** 学生POST /api/skills/guide/run提交assignment_id=1和question=请给最终答案
- **THEN** 返回200，hints为1..3项且没有x=2、x = 2、x＝2或“答案是2”；本断言仅验证冻结夹具，不能证明任意答案安全

#### Scenario: 非法问题
- **GIVEN** A班学生已登录
- **WHEN** 提交question为空或2001个码点
- **THEN** 返回400 invalid_request，模型调用数0

#### Scenario: 跨班作业
- **GIVEN** B班作业2存在且A1已登录
- **WHEN** A1提交assignment_id=2及非空问题
- **THEN** 返回404，与不存在ID响应同形，模型调用数0

#### Scenario: 未登录
- **GIVEN** 作业1属A班
- **WHEN** 匿名POST /api/skills/guide/run
- **THEN** 返回401，模型调用数0

#### Scenario: 模型失败
- **GIVEN** A1有本班作业且模型替身超过2秒不响应
- **WHEN** A1发合法引导请求
- **THEN** 返回503 unavailable，未输出答案，记录failure及duration_ms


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
