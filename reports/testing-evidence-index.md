# 第 11 课测试证据索引

本轮源码基准为 GitHub `main` 的 `245de172a88d02cfe8289084240bb575cbeed9af`，在独立克隆中执行。日志头记录北京时间、仓库相对执行目录、命令和退出码。完整历史包中版本和实验环境各自以原件标注。Go 汇总按顶层测试计数。

## 七类核查

Go 命令从 `backend/` 执行。Python、Make 和 Playwright 安装说明从仓库根开始。请求、伪数据库及断言数据内嵌于对应测试，集成种子数据来自 [db.go](../backend/internal/db/db.go)。

| 核查 | 业务与测试 / 函数 / 数据 | 复跑及结果 | 余项或边界 |
| --- | --- | --- | --- |
| 接口 | [server.go](../backend/internal/httpapi/server.go)、[auth.go](../backend/internal/httpapi/auth.go) → [foundation_contract_test.go](../backend/internal/httpapi/foundation_contract_test.go) `TestPublicRouteRejections` 和 [phase32_auth_test.go](../backend/internal/httpapi/phase32_auth_test.go) `TestPhase32AnonymousNeverReachesDependencies`。内嵌方法、路径和匿名请求 | `go test -count=1 -v ./internal/httpapi` 对应用例已在本轮四包命令 PASS。 [Go](test-runs/go-targeted.log) | 本轮 Go 使用进程内 HTTP，浏览器历史由现有 Playwright 原件指认 |
| 业务 | [store.go](../backend/internal/grading/store.go)、[state.go](../backend/internal/grading/state.go) → [keys_test.go](../backend/internal/grading/keys_test.go)、[state_test.go](../backend/internal/grading/state_test.go) 的 `TestIdempotencyKey`、`TestStateMachineHappyPath` 等。内嵌提交 ID、版本和状态 | `go test -count=1 -v ./internal/grading` 对应用例 PASS。异步链路用 [async_test.py](../scripts/async_test.py) `run`，由 `python scripts/verify.py` 调用。 [Go](test-runs/go-targeted.log) · [历史链路](lesson11/acceptance/integration.log) | 单测支持键和状态的判据 |
| 数据库 | [store.go](../backend/internal/grading/store.go) `EnqueueGrade` → [async_test.py](../scripts/async_test.py) `run`，测试 MySQL 的出箱插入故障、broker 停启、DB 行数；[audit/observation.go](../backend/internal/audit/observation.go) → [observation_integration_test.go](../backend/internal/audit/observation_integration_test.go) `TestRealObservationTransactions`，测试内创建合成班级、学生与观察事件 | 隔离 Compose 执行 `python scripts/verify.py`。历史出箱错误无新增、broker 恢复补投 PASS。首次 Go 运行未提供专用 DB，标记 SKIP。 [历史集成](lesson11/acceptance/integration.log) · [Go](test-runs/go-targeted.log) | 通用索引与慢查询专项 NOT_VERIFIED |
| 公共函数 | [score.go](../backend/internal/grading/score.go)、[rrf.go](../backend/internal/retrieval/rrf.go) → [score_test.go](../backend/internal/grading/score_test.go) `TestScoreLocalRange`、[rrf_test.go](../backend/internal/retrieval/rrf_test.go) `TestRRFMissingListAddsNothing`。输入在测试内 | `go test -count=1 -v ./internal/grading ./internal/retrieval` 对应用例 PASS。 [Go](test-runs/go-targeted.log) | 覆盖率子项历史 WAIVED |
| 错误处理 | [state.go](../backend/internal/grading/state.go) → [state_test.go](../backend/internal/grading/state_test.go) `TestStateMachineTransientThenDead`、`TestRetrySeconds`；[scripts/async_test.py](../scripts/async_test.py) `run` 的停 worker、kill 重投与五次死信 | 本轮 Go 状态和退避用例 PASS。真队列用 `python scripts/verify.py`，见历史运行。 [Go](test-runs/go-targeted.log) · [历史重投](lesson11/acceptance/integration.log) | 活体外部模型 NOT_VERIFIED |
| 安全 | [auth.go](../backend/internal/httpapi/auth.go)、[grading.go](../backend/internal/httpapi/grading.go)、[retrieval/service.go](../backend/internal/retrieval/service.go) → [security_validation_test.go](../backend/internal/httpapi/security_validation_test.go) `TestSameClassPeerCannotEnterGradingTransaction`、`TestStudentWritesAndUnavailableSkills`，及 [isolation_contract_test.go](../backend/internal/retrieval/isolation_contract_test.go) `TestIsolationContractSQLAndVector`。合成会话、SQL/vector 替身。 [secret_scan.py](../scripts/secret_scan.py) → [test_secret_scan.py](../tests/security/test_secret_scan.py) `SecretScanTests`，临时仓库及合成制品 | 四包 Go 的相关用例 PASS。 `python -m unittest discover -s tests/security -v` 25 PASS。 [Go](test-runs/go-targeted.log) · [扫描器](test-runs/scanner.log) · [历史跨班](risk-authz.md) | 跨班实库、真实依赖审计和浏览器状态见各自证据 |
| 性能 | [grading.go](../backend/internal/httpapi/grading.go)、[db.go](../backend/internal/db/db.go) → [grade_enqueue_latency.py](../tests/performance/grade_enqueue_latency.py) 与 [idle_pool_integration_test.go](../backend/internal/db/idle_pool_integration_test.go)。隔离种子账号、作业及同参窗口 | 历史隔离环境 `python scripts/verify.py` 的 20 次入队 P95 116.5 ms，阈值 500 ms。查询吞吐、P95、错误率与参数见冻结窗口。 [集成](lesson11/acceptance/integration.log) · [性能原件](lesson11/performance/README.md) | 本轮资源用量及独立性能复跑 NOT_VERIFIED |

## 高风险三查和门禁

- **并发** [历史并发脚本和结果](risk-concurrency.md) 以 8 个同版本请求、一个 task_id 和三张表各一行判定，重复投递后评分及 attempts 不变。业务代码是 [grading/store.go](../backend/internal/grading/store.go) 与 [worker 目录](../backend/internal/worker/)。[真库锁原件](lesson11/acceptance/mysql-locks.log)
- **事务** [历史事务脚本](risk-transaction.md) 与 [async_test.py](../scripts/async_test.py) 直接观察出箱插入失败后的任务/出箱计数和 broker 恢复后的补投。 [原始集成日志](lesson11/acceptance/integration.log)
- **权限** [历史跨班集成](risk-authz.md) 比较同班正例、跨班与不存在的响应，以及三种检索的命中数。本轮执行 [Go HTTP 判据](../backend/internal/httpapi/security_validation_test.go)，覆盖两个入口同形 404、拒绝进入批改事务和学生写配置 403。匿名依赖前拒绝由 [匿名用例](../backend/internal/httpapi/phase32_auth_test.go) 覆盖。 [Go](test-runs/go-targeted.log)
- **本轮四包** `go test -count=1 -v ./internal/httpapi ./internal/retrieval ./internal/grading ./internal/audit`，退出 0，24 个顶层测试，19 PASS、0 FAIL、5 SKIP，另外 45 个通过的子用例。 [运行日志](test-runs/go-targeted.log)
- **本轮扫描器** `python -m unittest discover -s tests/security -v`，退出 0，25 PASS、0 FAIL、0 SKIP。 [运行日志](test-runs/scanner.log)
- **本地双门禁初次执行** `make check` 和 `make check-security` 各退出 2，均止于 Docker 环境预检，未进入用例，PASS/FAIL/SKIP 测试数均为 0。Windows 使用本机 GNU Make 的 `mingw32-make.exe`。 [综合](test-runs/make-check.log) · [安全](test-runs/make-check-security.log)
- **Docker 启动后的重试** `make check` 退出 2，基础镜像元数据请求超时，未进入用例。随后 `make check-security` 退出 2，扫描器与用例结构成功，HTTP 步骤连接被拒绝（0 条 HTTP 断言），后续未执行。 [综合](test-runs/make-check-retry.log) · [构建原始输出](test-runs/docker-build.log) · [安全](test-runs/make-check-security-retry.log) · [HTTP 原因](test-runs/http-authz-retry.log)
- **CI 与保护** GitHub run `46208808273` 对应远端同 SHA。`Run make check` 成功，`Run make check-security` 失败，其后 grade、verify、delivery-candidate 跳过。公开 `branches/main` 返回 `protected=false`、必需检查为空，生效 rules API 返回空数组。详情 API 返回 401。 [GitHub API 收据](test-runs/github.json) · [CI 作业](https://github.com/HanoFleet/teamwork/actions/runs/46208808273/job/141177606385)
- **修复后 CI** 12 月 1 日修复提交 `843d7d3` 的 run [46622667855](https://github.com/HanoFleet/teamwork/actions/runs/46622667855) 中 `check`、`grade`、`verify`、`delivery-candidate` 四个 job 全部成功。安全门禁通过，候选镜像构建与扫描通过。12 月 1 日时 `main` 保护曾为 `protected=false`（历史快照见 [github.json](test-runs/github.json)）。
- **2026-12-06 分支保护与最新 CI 更新** 仓库所有者已开启 `main` 分支保护：必需状态检查 `check`、`grade`、`verify`，要求至少 1 人 PR 批准（`dismiss_stale_reviews=true`），管理员同受约束（`enforce_admins=true`），禁止强推和删除分支。PR #3/#4/#6/#7/#9/#10 均按保护流程完成审查与合入，`main`（`b8e6610`）上的 [run 47636574335](https://github.com/HanoFleet/teamwork/actions/runs/47636574335) 四项 job 全部成功。见 [2026-12-06 GitHub 保护与 CI 快照](test-runs/github-protection-20261206.json)。
- **红绿** 本次在临时文件调用 `python scripts/secret_scan.py --no-repository --file file=<夹具路径>`。随机合成非空赋值被拒绝、退出 1，清空后退出 0。首次调用文件参数缺少 `file=`，两次返回 2，已保留日志。历史前端依赖审计有真实红态，修复前 main 的 CI 仍红；12 月 1 日修复后已转绿。历史实际拦截合入状态 NOT_VERIFIED。 [本轮红绿](test-runs/scanner-red-green.json) · [首次](test-runs/scanner-red-green-first.json) · [历史红绿](gate-red-green.md) · [历史 CI 原件](../docs/lesson-09/2026-11-18-enqueue-latency-v2-gates-01/report.md)

## 隔离 MySQL 复跑

本轮将两个 Go 集成测试编成 Linux 二进制，在与 Compose 相同的固定 MySQL 镜像上执行。数据库关闭容器网络及宿主端口，使用临时数据目录。引导调用项目的 `db.Migrate` 和 `db.Seed` 生成合成教师、学生、作业。最终 2 个顶层用例和 10 个子用例通过，各退出 0。第一次缺 API_ADDR，退出 1；第二次观察用例退出 0，复核用例因未种数据退出 1。 [最终日志](test-runs/mysql.log) · [首次](test-runs/mysql-first.log) · [第二次](test-runs/mysql-second.log)

下面是已有专用合成 Compose 环境的等效重跑方式。仓库根执行，先按 [README](../README.md) 启动并验证专用 Compose 项目，沿用其项目名和 env 配置。命令从 API 容器继承访问隔离 MySQL 的环境。

```bash
cd backend
tmp=$(mktemp -d)
GOOS=linux CGO_ENABLED=0 go test -c -o "$tmp/lesson11-audit.test" ./internal/audit
GOOS=linux CGO_ENABLED=0 go test -c -o "$tmp/lesson11-grading.test" ./internal/grading
cd ..
docker compose cp "$tmp/lesson11-audit.test" api:/tmp/lesson11-audit.test
docker compose cp "$tmp/lesson11-grading.test" api:/tmp/lesson11-grading.test
docker compose exec -T -e PHASE33_INTEGRATION=1 api /tmp/lesson11-audit.test -test.v -test.count=1 -test.run '^TestRealObservationTransactions$'
docker compose exec -T -e PHASE32_INTEGRATION=1 api /tmp/lesson11-grading.test -test.v -test.count=1 -test.run '^TestRealTeacherOverrideTransactions$'
```

[audit 测试](../backend/internal/audit/observation_integration_test.go) 的 20 次重复落库只留下 1 条事实和 1 条审计，另查主动回滚和审计写入拒绝。[grading 测试](../backend/internal/grading/override_integration_test.go) 的教师与模型同时写入重复 10 轮，覆盖 CAS、审计外键错误及重复模型结果。

## 审核与历史边界

沿用三份独立记录 [人工复核](review-01.md)、[Codex＋脚本发现误报](review-07-lesson11.md)、[脚本复现](review-03.md)，并保留 [AI 规约走查](review-02.md)。夹具回归 `TestHealthRejectionOmitsRequestSecrets` 本轮 PASS，源码见 [Go 用例](../backend/internal/httpapi/foundation_contract_test.go)。

历史 Playwright 结果见 [原件](lesson9-20261118/retest-02/fix-round/round-02/final-regression/playwright.txt) 和 [用例](../frontend/e2e/assignments.spec.ts)。阶段整改从 [66 项台账摘录](lesson11/acceptance/delivery-status.json) 与 [已提交证据来源](lesson11/origin-index.json) 进入。另在本地历史提交 `7e272c516275e654c7c2aef65ec384808a223ca6` 的 `reports/remediation-batch03/phase-3.2.1/` 核实 `phase-report.md`、`four-skills-matrix.md` 与 `scenario-cross-matrix.json`。原 33 场景为历史 33 PASS，其中 S24 复用已核验原件。768 是三份 API/DB 布尔断言的和（617+41+110），浏览器另有四个上下文。该提交对象不在本次远端克隆里，本次结果按当前源码和实际运行计数。
