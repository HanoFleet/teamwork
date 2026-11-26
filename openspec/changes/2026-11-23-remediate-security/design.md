# Design

## Context
原主规约和课程PDF均保留；本delta补充精确合同，历史证据不改写。角色一规约定稿；后续开发侧实现与自测；测试侧独立夹具/脚本复核；Codex不代替真人角色三。

## Decisions
### D1: 单次凭证限定配置写入
选了什么：会话csrf_token保留兼容，新nonce仅约束Cookie配置PATCH，绑定session+method+canonical path、60秒TTL、每会话最多20未消费值，超限429；随机32字节转64hex，只存SHA256。GET /api/csrf-nonce需已登录、同源/Fetch Metadata检查和X-CSRF-Token，不允许跨源CORS。Bearer免nonce但不免角色/资源授权。放弃了什么：全体写接口一次改造及把Origin当单次语义。代价由谁承担：后续安全实现负责新增csrf包、追加nonce表及catalog事务整合，不能在httpapi加SQL。

### D2: 成功消费与业务写入原子性
选了什么：nonce锁定验证、配置UPDATE、消费标记和成功audit同一事务；无权限/非法参数/事务失败不消费，成功返回前提交；并发同nonce只成功1次。配置失败可在TTL内重试；响应丢失后重放403，客户端重新GET配置再取新nonce。登出/会话替换使旧nonce无效。放弃了什么：中间件先消费再调用业务及GET /me隐式轮换破坏多标签页。代价由谁承担：开发侧承担新包事务接口，测试侧覆盖并发/回滚/跨会话/过期。

## Interfaces
Phase2.3实施补充：nonce签发在sessions行锁下清理本会话已过期行、统计未消费有效值，20个后返回429 rate_limited。nonce表使用BIGINT id主键、nonce_hash唯一键、session外键ON DELETE CASCADE及session/expiry索引，含created_at/updated_at。配置事务同样先锁并确认有效sessions，再锁nonce；同一锁顺序避免签发与消费互锁。catalog安全写再次检查teacher角色，assistant按会话班级过滤。成功审计沿用现有config.change事件名，audit.AppendTx与UPDATE及消费同事务；拒绝审计另记denied，不计业务副作用。事务内失败返回503并全部回滚，原nonce到期前可重试。

当前工程尚无统一版本迁移执行器，nonce建表放db/csrf_migration.go，仅追加幂等启动步骤，不修改旧建表语句或已有列。该bootstrap例外由开发承担；替代检查为空库/既有隔离库启动、实际SHOW CREATE TABLE和事务回滚，材料库迁移接管前或2026-12-23复核，不把新迁移体系扩入本阶段。

nonce签发GET需会话CSRF头与同源/Fetch-Metadata检查，不因GET而免校验；普通读取不受影响。前端每次配置PATCH先获取新nonce，不缓存或静默重用。显示title保留输入原值（不参与路径），仅拒绝空/全空白、无效UTF8、多值或超过255码点；未提供时沿用文件名。错误码csrf_invalid与rate_limited同步登记工程规范。

浏览器证据补充：现服务没有跨源CORS授权，PATCH会先预检；原场景的401/403只适用于实际发出的PATCH，不能把OPTIONS405或浏览器网络错误写成PATCH403。浏览器另源表单仍实发POST405，并记录是否发送Cookie；预检阻断单独记录，再由独立HTTP客户端携带真实测试Cookie发送恶意Origin的PATCH，403及数据库无业务变化仍是必需判据。未放宽单次nonce成功/重放/并发验收。
GET /api/csrf-nonce?method=PATCH&path=/api/skills/grade 返回200 {nonce,expires_in:60}；只允许已登记配置PATCH路径，非法400、匿名401、无权限403、跨班/不存在404、DB异常503。前端后续每次配置写先取nonce；登录不需要nonce，已有网页登录/读取不改。X-CSRF-Token继续为会话值。测试必须强制Cookie路径而非Bearer绕过保护。

## Data Model
后续新增csrf_nonces仅存nonce_hash CHAR(64)、session_id、method、resource_path、expires_at、consumed_at、created_at；索引session/expiry，限制20个有效未消费值；只追加迁移，外部模型密钥不落此表。不在Phase2.1建业务表。nonce无原值日志，不返回DSN或内部路径。XSS的title独立显示文本字段，文件仍使用随机storage_name，绝不拿title拼文件路径。

## Migration Plan
Phase2.1只合同/工具/隔离启动；实现按获准Phase2.2/2.3另行进入。先扩nonce表和服务兼容旧会话、再客户端配置写使用新字段；切换同时启用服务端要求，未实现时R011仍NOT_VERIFIED。不归档主规约，不用旧实现满足新合同。

## Risks / Trade-offs
不增加真实凭证需求；测试仅虚构值/local模型。Cookie SameSite=Lax在本地HTTP不设置Secure是现有05-ops例外，生产TLS下Secure应另验。spec新增接口行为未实现不意味着本阶段失败，但不能冒充动态安全通过。gate/security主责分别是执行编排/检测合同，相互引用不重复实现。

## Phase2.2资产实现选择
资产子门禁使用独立--assets-only和make check-security-assets，JSON manifest显式列build/logs/images必需目标；完整门禁在Phase2.3前保持非0/PARTIAL，不以资产成功代替HTTP。规则识别已批准凭据类型，前缀最多80个字母/数字/下划线/短横字符以限制正则回溯；文本/二进制ASCII值均识别，NUL是边界不拼接UI提示。空ENV赋值不吞下一行。Git全可达refs使用tree/blob与对象校验，不依赖patch前缀；另外分别扫描暂存/未暂存新增行并保留原行号。只豁免模板、非字面表达式及精确scope/path/rule/值SHA256/原因/到期日的已核验夹具；未知候选继续阻断。真实镜像/日志缺失退出2，旧快照不准让Go审计绿；输出不含凭据原文。

## Phase2.2.1候选处置
扫描根目录必须与Git返回的仓库顶层路径一致；对子目录拒绝并返回2，避免Git向上发现父库而工作树枚举范围与历史范围不一致。
保留原始73条记录及指纹，按来源字节SHA256与原行号核对，不因归并而删除记录。Python源码使用标准库AST/tokenize识别实际字符串、注释及常量赋值/字典/默认参数/关键字参数，解码转义后沿用同一凭据规则；动态拼接片段不是完整凭据，但其中固定的凭据字符串仍须检测。合法JSON解码后递归扫描字符串和凭据键的字面值，不把反斜杠及相邻序列化字段当成口令。解析失败保留原始文本扫描，不能跳过文件。相同字节在不同格式载体中的解释分别缓存；文件/历史/diff/镜像仍全部进入扫描。

只有未加引号的JS/TS源码布尔表达式!0/!1和配置空值后#注释属于语法修正；同字符的引号口令仍应命中。printf字符串槽不作全局豁免。无法通过语法证明的已核验示例/二进制只允许精确scope+path+rule+值指纹例外，并记录来源哈希、原因、替代断言、2026-12-23到期日；其他路径/新值/其他scope不得继承。未知或可能真实凭据继续阻断，禁止外部认证试探、真实轮换或历史重写。测试侧以独立CLI临时仓库和随机虚构值验证上述边界，资产PASS仍必须完整真实扫描和现场依赖审计均成功。
