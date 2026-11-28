# 第 11 课项目报告 · CampusClaw

交付草稿，待目标版本门禁与远端保护准入。仓库地址 [HanoFleet/teamwork](https://github.com/HanoFleet/teamwork)。录屏下载地址待正式录制并校验分享权限后填写。

李斯坦负责规约、规范和入口，参考 `0dd2b46` 与 `openspec/`。韩雅慧负责异步批改和安全实现，参考 `f575066` 与 `backend/`。禹霖负责验收及复评，依据 README 角色表、`docs/verification.md` 及 `reports/review-01.md`。 [角色记录](README.md) · [验收原件](docs/verification.md)

## 1 一句话介绍

CampusClaw 帮助课程教师处理班内材料答疑与作业批改，学生提交后可查看异步结果，教师可复核，材料与作业按会话班级授权。 [产品规约](SPEC.md)

## 2 AI 写了什么

本批使用 Codex。代码与规约外的产物包括 `AGENTS.md` 和 `.cursor/rules/campusclaw-standards.mdc` 的工程规则、`apitest/cases/` 的接口反例、`reports/review-*.md` 的评审记录、`scripts/bench/` 的采样脚本、`Makefile` 的验证编排和 `README.md` 的启动说明。 [七类核查问题、手段与证据](reports/lesson11/seven-checks.md)

## 3 审核记录

历史人工复核查匿名和跨班隔离，AI 自审对照配置权限与审计规约，脚本检查安全反例和拒写。本轮 Codex 与脚本进一步找出健康检查合成夹具误报，以 400、路径脱敏、正常退出 0 和违规退出非零判定。 [人工复核](reports/review-01.md) · [AI 自审](reports/review-02.md) · [脚本复现](reports/review-03.md) · [本轮发现与修复](reports/review-07-lesson11.md)

## 4 高风险三查

并发复用实际 MySQL 持锁场景，核实重复提交形成一个任务。事务复用出箱失败及恢复观察，核实任务与出箱一同回滚。权限复用同班合法操作与跨班、同班他人拒绝，核实拒绝后记录不变。 [并发](reports/risk-concurrency.md) · [事务](reports/risk-transaction.md) · [权限](reports/risk-authz.md) · [实际命令与结果](reports/lesson11/acceptance/README.md)

## 5 门禁与演示

仓库根依次运行 `make check` 和 `make check-security`。第七批本地两项均退出 0，正式候选的远端运行和 main 保护待补。录屏在同一冻结版本运行两条命令，再展示登录、作业提交与异步结果、班内材料检索及教师入口。 [历史红绿](reports/gate-red-green.md) · [本轮准入](reports/lesson11/acceptance/README.md) · [汇报与录屏脚本](reports/lesson11/presentation.md)

## 6 复盘

批改状态查询在并发升高时频繁重建 MySQL 连接。独立候选把空闲池上限从 5 调至 10，20 并发同参窗口吞吐由 429.63 升至 625.58 请求/秒，P95 从 99.87 ms 降到 67.06 ms。返工成本体现在定位连接初始化、重跑同参窗口与真实连接复用回归。历史净人工工时缺少记录。 [版本、参数和原始窗口](reports/lesson11/performance/README.md) · [连接池复验](reports/lesson11/acceptance/mysql-pool.log)
