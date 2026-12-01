# CampusClaw 第 11 课录屏脚本

成片目标 **170 秒**，上限 180 秒。两段终端命令使用同一交付分支和 SHA。门禁用 Linux 或 WSL，执行目录为仓库根。录制时保留真实命令、执行过程、退出码，等待段加速并标注倍率。确认最终结果后再录旁白。

| 成片时间 | 画面及操作 | 字幕或旁白 | 剪辑 |
| --- | --- | --- | --- |
| 0–12 秒 | 标题卡显示 CampusClaw 与 `git rev-parse --short HEAD` | “教师管理班级资料和作业，学生检索资料并查看异步批改结果。” | 原速 |
| 12–69 秒 | 终端 A 输入下方两条门禁。保留子检查名称、完成行和两个退出码。打开该 SHA 的 Actions 页面，展示 `check` Job 两步结果 | “本地运行和 GitHub 工作流分别记录。画面显示的是本次退出码及该提交的 CI 状态。” | 等待快进，开始和结束原速 |
| 69–90 秒 | 在终端 A 执行下方权限用例。切到 `backend/internal/httpapi/security_validation_test.go` 的 `TestSameClassPeerCannotEnterGradingTransaction`，标出同班他人和不存在资源的 404 比较 | “两个批改入口对同班其他学生的提交与不存在的提交返回同形 404，测试还验证没有进入批改事务。” | 原速展示断言和输出 |
| 90–138 秒 | 浏览器登录 `student_a1`，打开 `/assignments`，选种子作业，提交合成答案，展示提交接口 202 和任务编号，再展示轮询状态直到成功。用隔离环境的实际 UI 文案 | “提交后页面轮询后台任务，完成后显示批改结果。” | 可加速等待 |
| 138–163 秒 | A 班学生打开本班材料。切到已用 B 班账号登录的独立浏览器窗口，打开同一材料地址并展示 404 | “同一份材料对本班可见，跨班访问返回 404。” | 原速展示两个结果 |
| 163–170 秒 | 显示报告、证据索引和短 SHA | “报告里可以从断言追到测试代码和真实日志。” | 原速 |

```bash
git rev-parse --short HEAD
make check; code=$?; printf 'make check exit=%s\n' "$code"
make check-security; code=$?; printf 'make check-security exit=%s\n' "$code"
(cd backend && go test -count=1 -v ./internal/httpapi -run '^TestSameClassPeerCannotEnterGradingTransaction$')
code=$?; printf 'permission test exit=%s\n' "$code"
```

## 开录前确认

- 在终端 A 准备 GNU Make、Go、Python、Node、Playwright Chromium 和 Docker，按 [README](../README.md) 准备项目配置。先用相同 SHA 试跑，确认 Docker 引擎可访问和依赖可用。门禁可能独立创建隔离环境。
- 用终端 B 启动专用演示 Compose 项目，检查 `/health`，保持 Web、API、MySQL、Qdrant、RabbitMQ、Worker 就绪。浏览器打开实际 Web 端口的登录页。学生使用 `student_a1`。提前在独立的浏览器窗口登录 `student_b1` 供跨班对照，账号来自 [种子代码](../backend/internal/db/db.go)。口令现场私下设置。
- 数据用种子作业、A 班种子材料及合成作业正文。学生流程对应 [Playwright 作业用例](../frontend/e2e/assignments.spec.ts)。录制时只展示网络面板的状态列，关闭请求详情、终端历史和自动填充弹窗，遮盖口令、令牌、Cookie、配置文件、个人数据。
- 门禁若失败，保留失败步骤、退出码与真实状态字幕。此方案的交付物是脚本，成片和下载地址由实际录制和上传产生。 [本轮证据索引](../reports/testing-evidence-index.md)
