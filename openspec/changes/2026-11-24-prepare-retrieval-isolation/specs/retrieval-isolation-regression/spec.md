# 检索隔离

## ADDED Requirements

### Requirement: 双侧班级过滤回归
系统 SHALL 复用会话class_id在SQL查询和Qdrant请求同时过滤，不采信请求class_id，不新增替代检索逻辑。

#### Scenario: 同班与跨班对照
- **GIVEN** A班知识含独有alpha，B班知识含独有beta，A1/B1登录
- **WHEN** A1与B1分别搜索alpha
- **THEN** A1至少命中1条A记录，B1结果0条；SQL绑定会话class_id且向量filter class_id等于会话值，业务数据不变

#### Scenario: 无命中
- **GIVEN** A1无匹配知识
- **WHEN** 搜索不存在标记并发起相应问答
- **THEN** 检索0条，问答为资料中未找到相关内容，对话模型调用0

#### Scenario: 未登录
- **GIVEN** A班知识已存在
- **WHEN** 匿名POST /api/search
- **THEN** 返回401，SQL与向量业务检索调用0

#### Scenario: 向量依赖不可达
- **GIVEN** A1合法请求且向量连接失败
- **WHEN** 发起检索
- **THEN** 不返回跨班结果；沿用正式检索降级合同并记录依赖失败，不将失败伪报跨班隔离通过


#### Scenario: 学生不得编辑配置
- **GIVEN** A1已登录且技能配置存在
- **WHEN** A1调用既有配置修改接口
- **THEN** 403且配置不变；复用正式security-hardening合同，不新增配置接口


#### Scenario: 非法输入与资源隔离
- **GIVEN** A1登录，B班讲义存在
- **WHEN** A1访问B讲义或不存在讲义并向检索提交空query
- **THEN** 讲义访问均404；空query返回400 invalid_query，数据不变；数据库不可达时503，不返回其他班记录
