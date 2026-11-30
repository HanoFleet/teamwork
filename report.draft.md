# 第 11 课项目报告 · CampusClaw

**提交日期** 2026-11-30 ｜ **仓库** [HanoFleet/teamwork](https://github.com/HanoFleet/teamwork) ｜ **演示视频** 待填写

**小组分工** 李斯坦负责规约与规范（`0dd2b46`），韩雅慧负责异步批改与安全实现（`f575066`），禹霖负责验收与复评。 [角色与贡献](README.md) · [验收记录](docs/verification.md)

**Harness** `AGENTS.md`、`.cursor/rules/campusclaw-standards.mdc`、`Makefile` ｜ **支撑材料** [reports/](reports/)

## 1 一句话介绍

CampusClaw 帮助教师管理班级资料与作业，学生可查阅本班材料，提交作业并查看异步批改结果。 [规约](SPEC.md)

## 2 AI 写了什么

Codex 参与整理工程规则、七类核查矩阵、审核记录及录屏脚本。本轮将测试代码、业务实现、合成数据、命令与日志建立逐项映射。 [七类核查](reports/lesson11/seven-checks.md) · [证据索引](reports/testing-evidence-index.md)

## 3 审核记录

人工复核通过 401、同形 404 和同班正例检查匿名与跨班隔离。Codex 自审配合扫描器发现健康检查夹具误报，修正夹具后本轮 400 与脱敏断言通过。脚本在临时仓库用合成样本实测扫描器命中退出 1、清洁退出 0。 [人工](reports/review-01.md) · [AI 自审](reports/review-07-lesson11.md) · [脚本](reports/review-03.md)

## 4 高风险三查

- **并发** 隔离库执行 `TestRealObservationTransactions`，20 个并发写入只留 1 条终态和 1 条审计。历史 8 个 HTTP 请求的入队幂等原件另附。 [命令、源码与日志](reports/risk-concurrency.md)
- **事务** 同一用例的审计写入失败未留下终态，新起隔离库执行 `TestRealTeacherOverrideTransactions` 也通过审计失败回滚子用例。 [命令、源码与日志](reports/risk-transaction.md)
- **权限** 在 `backend/` 运行 `go test -count=1 -v ./internal/httpapi -run '^TestSameClassPeerCannotEnterGradingTransaction$'`，两个批改入口的同班他人与不存在资源同形 404。 [本轮复验及源码](reports/testing-evidence-index.md)

## 5 门禁与演示

仓库根运行 `make check`、`make check-security`，再运行权限用例并演示学生提交、轮询和材料检索。本轮本地双门禁因镜像拉取及服务启动分别退出 2。GitHub `245de17` 综合检查成功、安全门禁失败。公开 API 显示 main 保护关闭且必需检查为空。本轮扫描器合成验证为红 1、绿 0。 [本地与 CI 原件](reports/testing-evidence-index.md) · [录屏分镜](deliverables/demo-video-plan.md)

## 6 复盘

批改状态查询在高并发下频繁重建 MySQL 连接。历史候选将空闲池上限从 5 调到 10，20 并发同参窗口的 P95 从 99.87 ms 降到 67.06 ms。返工耗在连接初始化定位、同参采样和真库连接复用复验，工时未记录。 [历史实验及原始数据](reports/lesson11/performance/README.md)
