# 第 11 课项目报告 · CampusClaw

送审稿；门禁已绿。仓库地址 [HanoFleet/teamwork](https://github.com/HanoFleet/teamwork)。演示录屏下载地址待录制、上传并核验。

李斯坦负责规约、规范和入口，参考 `0dd2b46` 与 `openspec/`。韩雅慧负责异步批改和安全实现，参考 `f575066` 与 `backend/`。禹霖负责验收及复评，依据 README 角色表、`docs/verification.md` 及 `reports/review-01.md`。 [角色记录](README.md) · [验收原件](docs/verification.md)

## 1 一句话介绍

CampusClaw 帮助课程教师处理班内材料答疑与作业批改，学生提交后可查看异步结果，教师可复核，材料与作业按会话班级授权。 [产品规约](SPEC.md)

## 2 AI 写了什么

本批使用 Codex。代码与规约外的产物包括 `AGENTS.md` 和 `.cursor/rules/campusclaw-standards.mdc` 的工程规则、`apitest/cases/` 的接口反例、`reports/review-*.md` 的评审记录、`scripts/bench/` 的采样脚本、`Makefile` 的验证编排和 `README.md` 的启动说明。 [七类核查问题、手段与证据](reports/lesson11/seven-checks.md)

## 3 审核记录

历史人工复核查匿名和跨班隔离，AI 自审对照配置权限与审计规约，脚本检查安全反例和拒写。本轮 Codex 与脚本进一步找出健康检查合成夹具误报，以 400、路径脱敏、正常退出 0 和违规退出非零判定。 [人工复核](reports/review-01.md) · [AI 自审](reports/review-02.md) · [脚本复现](reports/review-03.md) · [本轮发现与修复](reports/review-07-lesson11.md)

## 4 高风险三查

11 月 30 日定向复验以 `245de17` 为业务源码基准。并发检查用真实 MySQL 验证同一逻辑调用的 20 次并发写入只留一条终态和一条审计。事务检查验证终态与审计、教师改分与审计遇失败时一起回滚。权限用例确认两个批改入口对同班他人与不存在资源返回同形 404，且未进入批改事务。历史提交与出箱测试按原判据保留。 [并发](reports/risk-concurrency.md) · [事务](reports/risk-transaction.md) · [权限](reports/risk-authz.md) · [复跑命令及日志](reports/testing-evidence-index.md)

## 5 门禁与演示

仓库根运行 `make check` 和 `make check-security`；本地两项均退出 0。修复提交 `843d7d3` 的 GitHub Actions run [46622667855](https://github.com/HanoFleet/teamwork/actions/runs/46622667855) 中 `check`、`grade`、`verify`、`delivery-candidate` 四个 job 全部成功，包含安全门禁、隔离验收、Playwright 与候选镜像扫描。此前 `245de17`/`b87ca33` 在安全门禁失败，根因是固定基础镜像公开占位字符串误报，以及应用层 mtime 导致层摘要每次构建漂移；现已把镜像层身份归一为未压缩 diffID 并登记精确例外，未放宽规则。main 分支保护仍待仓库所有者开启，3 分钟录屏仍待录制。录屏展示同一提交的两条命令及退出码，再走登录、提交 202、轮询到成功及跨班 404。 [本次 CI](https://github.com/HanoFleet/teamwork/actions/runs/46622667855) · [历史主干 CI](https://github.com/HanoFleet/teamwork/actions/runs/46208808273) · [本轮红绿](reports/test-runs/scanner-red-green.json) · [录屏分镜](deliverables/demo-video-plan.md)

## 6 复盘

批改状态查询在并发升高时频繁重建 MySQL 连接。独立候选把空闲池上限从 5 调至 10，20 并发同参窗口吞吐由 429.63 升至 625.58 请求/秒，P95 从 99.87 ms 降到 67.06 ms。返工成本体现在定位连接初始化、重跑同参窗口与真实连接复用回归。历史净人工工时缺少记录。 [三路压测、版本和原始窗口](reports/bench.md) · [连接池复验](reports/lesson11/acceptance/mysql-pool.log)
