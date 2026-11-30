# 复评记录 03：脚本复现

- 手段：在本地 Compose 上执行 `python3 scripts/verify.py`，再执行 `python3 scripts/security_gate.py --self-test` 和正常门禁。
- 查了什么：SQLi 登录/材料/搜索、XSS 上传与 JSON 转义、CSRF 无 token/恶意 Origin、SEC-03 配置权限、SEC-04 技能绕过、SEC-07 审计查询、SEC-08 第四步写入拒绝。
- 判据：输出以 `PASS`/`FAIL` 和退出码为准，不以“看起来正常”判断。
- 结果：`verify.py` 全部断言通过；安全回归 6 项 PASS；门禁自测先红后绿；正常门禁 0 漏洞、0 密钥命中。
- 说明：这是脚本输出记录，不是人工签字；人工复核仍由角色三执行。
# 2026-11-30 脚本复核

原扫描器 [secret_scan.py](../scripts/secret_scan.py) 通过 `python scripts/secret_scan.py --no-repository --file file=<夹具路径>` 审查同一个临时测试文件。以非空随机合成值触发拒绝，删除值后文件应通过。红 1、绿 0，规则命中和范围见收据。扫描器 25 条用例本轮通过。另查历史 CI 依赖问题，红 CI 的审计退出 1，记录了工具链修复来源和后续成功运行；当前提交的安全门禁依然失败。 [本轮红绿](test-runs/scanner-red-green.json) · [扫描器用例](../tests/security/test_secret_scan.py) · [运行日志](test-runs/scanner.log) · [历史 CI](../docs/lesson-09/2026-11-18-enqueue-latency-v2-gates-01/report.md)
