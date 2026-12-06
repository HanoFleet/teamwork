# 第 11 课测试部分 · 4 页 / 110 秒

课堂按六节报告的顺序衔接。测试部分在 Harness、审核、三查、门禁与复盘处出场，播放或展示预先采集的证据。

## 第 1 页 · 测试体系与七类核查（25 秒）

- **评分项** §2 AI 产出。
- **上屏文案** “AI 对照规约走查 · 脚本执行断言 · 人工交叉复核。接口 / 业务 / 数据库 / 公共函数 / 错误处理 / 安全 / 性能。本轮四个 Go 包 19 PASS、5 SKIP，扫描器单测 25 PASS。”
- **布局与图表** 左侧三层结构图，右侧七行矩阵。矩阵只写每类的一个可观察量，例如 HTTP 状态、任务行数、回滚后行数、评分区间、重试次数、扫描退出码、P95。
- **截图与获取** 从 [索引](../reports/testing-evidence-index.md) 打开 Go 日志和扫描器日志，截取用例名及汇总。截取 [七类核查](../reports/lesson11/seven-checks.md) 表头和两行示例。
- **业务与测试代码** [批改持久化](../backend/internal/grading/store.go) / [评分测试](../backend/internal/grading/score_test.go)，[扫描脚本](../scripts/secret_scan.py) / [扫描用例](../tests/security/test_secret_scan.py)。
- **讲稿** “规约先给出状态、权限和数据变化的判据，AI 逐项核对，脚本跑断言，人工复核跨班正反例。七类矩阵可以从每个结论找到源码和执行日志。”

## 第 2 页 · 审核记录与缺陷闭环（28 秒）

- **评分项** §3 审核记录。
- **上屏文案** “Codex＋扫描器发现健康检查夹具误报 → 用 URL API 生成同一请求 → 保留 400 与脱敏断言。CI 发现前端依赖风险 → 更换依赖工具链 → 复查后续成功运行。”
- **布局与图表** 两条时间线，各用发现、修复、回归三格。
- **截图与获取** 打开 [夹具自审](../reports/review-07-lesson11.md) 和 `TestHealthRejectionOmitsRequestSecrets` 的本轮 PASS。截取 [历史 CI 原件](../docs/lesson-09/2026-11-18-enqueue-latency-v2-gates-01/report.md) 的依赖失败行及后续成功记录，保留 SHA 标签。
- **业务与测试代码** [路由与日志入口](../backend/internal/httpapi/server.go) / [健康检查用例](../backend/internal/httpapi/foundation_contract_test.go)，[前端锁文件](../frontend/package-lock.json) / [门禁依赖审计](../scripts/security_gate.py)。
- **讲稿** “健康检查夹具曾被扫描器识别为凭据。改动的是夹具的构造方式，返回 400 和脱敏断言仍执行。依赖风险则由 CI 审计发现，修复和回归可以沿历史运行追踪。”

## 第 3 页 · 并发、事务、权限三查（32 秒）

- **评分项** §4 高风险三查。
- **上屏文案** “并发｜本轮 20 个调用只写 1 个终态和 1 条审计。事务｜真实 MySQL 审计拒绝后终态无残留，教师评分回滚。权限｜匿名 401、学生写配置 403、同班他人提交与不存在资源同形 404。”
- **布局与图表** 三列，每列按场景 → 断言 → 结果排列。为历史真库证据和本轮测试分别标注版本或日期。
- **截图与获取** 从 [本轮 MySQL 日志](../reports/test-runs/mysql.log) 截取并发重复、审计拒绝和回滚子用例，从 [本轮 Go 日志](../reports/test-runs/go-targeted.log) 截取权限用例。并发 HTTP 与补投原件见 [历史集成](../reports/lesson11/acceptance/integration.log)。
- **业务与测试代码** [入队事务](../backend/internal/grading/store.go) / [事务及重投用例](../scripts/async_test.py)，[认证](../backend/internal/httpapi/auth.go)、[批改入口](../backend/internal/httpapi/grading.go) / [匿名测试](../backend/internal/httpapi/phase32_auth_test.go)、[同班测试](../backend/internal/httpapi/security_validation_test.go)。 [三查代码及日志索引](../reports/testing-evidence-index.md)
- **讲稿** “向真库并发提交 20 次同一终态，最后只留下一个事实和一条审计。审计失败也无法留下半条业务记录。权限测试通过真实 HTTP 处理链，两个入口在访问写入依赖前就拒绝了同班他人。”

## 第 4 页 · 门禁状态与一次返工（25 秒）

- **评分项** §5 门禁与演示，§6 复盘。
- **上屏文案** “CI `b8e6610`｜check、grade、verify、delivery-candidate 四个 job 全绿。main｜已开启分支保护（check/grade/verify 必过 + 1 人批准 + 管理员同受约束）。返工｜历史 20 并发：查询 P95 99.87 → 67.06 ms。”
- **布局与图表** 左侧三行状态卡展示本地命令、同 SHA CI、分支规则。右侧同参 P95 双柱图标注查询端点、并发数和历史候选。
- **截图与获取** 打开 Actions run `47636574335` 的四个成功 job 和 [2026-12-06 GitHub 保护快照](../reports/test-runs/github-protection-20261206.json)，截门禁步骤及保护字段。用 [历史红绿](../reports/gate-red-green.md) 截合成密钥扫描 1→0，并在角标注明临时仓库。P95 从 [冻结性能窗口](../reports/lesson11/performance/README.md) 取值。
- **业务与测试代码** [MySQL 池设置](../backend/internal/db/db.go) / [连接复用集成测试](../backend/internal/db/idle_pool_integration_test.go)，[工作流](../.github/workflows/check.yml) / [门禁入口](../scripts/phase23/gates.py)。
- **讲稿** “本地两个门禁有独立退出码；同一提交的 GitHub Actions 已跑完 check、验收、异步回归和候选镜像，四个 job 都成功。`main` 分支已开启必需检查和 1 人审批保护，管理员同样受约束。性能返工则从连接重建定位到空闲池，用同参窗口复验了 P95。”
