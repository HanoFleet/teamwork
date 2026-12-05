# 任务

## 0. 基线与边界

- [ ] 0.1 确认 `auth-upload`、`security-hardening` 的登录、Cookie、CSRF、Origin 和班级隔离合同，登记本 change 不修改长期 spec。verify: `openspec validate 2026-12-05-add-class-membership --strict` 退出 0，且 `openspec/specs/` 五个长期 spec 无改动。
- [ ] 0.2 在 `CHANGE_RULES` 登记 `class-membership`、锚点 `400/403/404/503` 与 `min_tasks=8`，由共享文件维护者在主线程完成。verify: `python3 scripts/spec_check.py` 输出包含 `class-membership` 且数量与 Capability–Scenario Map 一致。
- [ ] 0.3 固化邀请码、注册、导入、改密和重置的请求/响应字段与错误码，先写路由与默认拒绝测试。verify: `go test ./internal/httpapi/...` 覆盖所有路径注册、401 与未登记方法 404。

## 1. 邀请码与注册

- [ ] 1.1 实现 `class_invites` 迁移、`users` 新增列和幂等回填。verify: 在空库与已有库各执行一次迁移，`users` 旧行可登录且新增列存在。
- [ ] 1.2 实现 `POST/GET/DELETE /api/class/invites`，生成 8 位 CSPRNG 码、只存 SHA-256、返回 active/expired/revoked/exhausted 状态。verify: `go test ./internal/...` 覆盖生成、列表、撤销幂等和学生 403。
- [ ] 1.3 实现 `POST /api/register` 事务、行锁、统一 400 文案和 429 限速。verify: 并发最后一个名额测试恰好一次 201、一次 400，`used_count=1`。
- [ ] 1.4 实现可信 IP 解析：仅当请求来自 web 容器时采信 `X-Real-IP`，其余使用连接地址。verify: 伪造 `X-Forwarded-For` 与 `X-Real-IP` 不改变限速键。
- [ ] 1.5 实现邀请码 active/expired/revoked/exhausted 状态计算，并保证列表不返回明文码与哈希。verify: 四种状态边界时间测试通过，响应字段白名单断言不含 code 与 code_hash。

## 2. 批量导入与口令

- [ ] 2.1 实现 CSV 解析与逐行校验，支持 new/duplicate/invalid、line 和原因，限制 1 至 200 个数据行。verify: `go test` 覆盖正常、重名、非法用户名、201 行、缺列和非 UTF-8。
- [ ] 2.2 实现 `dry_run=1` 预览不写库与 `dry_run=0` 单事务只创建 new 行。verify: 预览前后 `users` 行数相同；确认后新增数等于 new 数。
- [ ] 2.3 实现初始口令生成、bcrypt 哈希和一次性结果 CSV，明文不入库、不写日志。verify: 响应含 12 位明文一次，数据库和日志搜索不到该明文。
- [ ] 2.4 实现 `must_change_password` 中间件，除 `/api/me`、`/api/me/password`、`/api/logout` 外返回 403 `password_change_required`。verify: 首次登录后材料、检索、提交、教师接口均被拦截，改密后放行。
- [ ] 2.5 实现 CSV 解析对引号、逗号、换行和 UTF-8 BOM 的处理，逐行保留原始 line 号。verify: 含引号字段与 CRLF 的三行 CSV 解析正确，错误行号与文件一致。

## 3. 口令修改与重置

- [ ] 3.1 实现 `POST /api/me/password` 的当前口令校验、长度校验、新旧不同校验、bcrypt 更新和其他会话作废。verify: `go test` 覆盖成功、当前口令错误、弱口令、新旧相同。
- [ ] 3.2 实现教师重置本班学生口令，返回一次性明文、置强制改密并作废该学生全部会话。verify: 旧会话失效、旧口令 401、临时口令登录要求改密。
- [ ] 3.3 实现跨班/不存在同形 404、学生 403 和数据库不可用 503，所有路径无部分写入。verify: `python3 scripts/verify.py` 的三类隔离断言与 503 断言通过。
- [ ] 3.4 将邀请码创建/撤销、导入批次、自助改密和教师重置写入 `audit_logs`，行内不含明文码或明文口令。verify: 四类操作各产生 success/denied 行，日志搜索不到明文。

## 4. 验收与证据

- [ ] 4.1 将六条 Requirement 的全部场景转为 `apitest/cases/class-membership/` 用例并接入 `make check`。verify: 场景逐条有真实 HTTP 与数据库副作用断言，任务才可勾选。
- [ ] 4.2 保存邀请码哈希、导入结果一次性、并发注册和强制改密的原始日志与命令。verify: `make check` 与 `make check-security` 退出 0，证据归档到 `reports/`。
- [ ] 4.3 复跑可信 IP 限速、最后名额并发和一次性口令回归，确认三组结果可重复。verify: 连续三次运行结果一致，429、201/400 和明文只出现一次均被断言。

## 完成定义

六条 Requirement 的全部 Scenario 通过，邀请码明文与初始口令只在规定响应出现一次，跨班/不存在/学生/依赖不可用路径分别返回同形 404、403、503，`make check`、`make check-security` 和 `openspec validate --strict` 退出 0，且本 change 未修改任何长期 spec 或共享文件。
