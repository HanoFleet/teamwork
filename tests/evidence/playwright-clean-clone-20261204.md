# 干净克隆的 Playwright 回归复测

2026-12-04 在独立 Compose 环境实跑。源码为 `91ab837f372b6bb0d24e25bd27f35bddaffe6e64`，浏览器使用 Chrome，测试数据为合成数据。对应第 9 课「回归与归档」及第 10 课「测试收口与门禁」。

在隔离应用已启动且浏览器测试依赖已安装的条件下，从 `frontend/e2e/` 执行：

| 实际执行命令 | 退出码 | 结果 |
| --- | ---: | --- |
| `npx playwright test` | 1 | 12 项通过、2 项失败。 |
| `npx playwright test assignments.spec.ts --workers=1` | 0 | 桌面作业用例单跑通过。 |
| `npx playwright test materials-contract.spec.ts --workers=1` | 1 | 3 项通过、1 项失败，材料页同一断言再次失败。 |

- [桌面作业用例](https://github.com/HanoFleet/teamwork/blob/91ab837f372b6bb0d24e25bd27f35bddaffe6e64/frontend/e2e/assignments.spec.ts)在全量运行中等待批改完成超过 60 秒，随后单独运行通过。这说明两种执行方式结果不同，尚不能据此确定根因。
- [材料页用例](https://github.com/HanoFleet/teamwork/blob/91ab837f372b6bb0d24e25bd27f35bddaffe6e64/frontend/e2e/materials-contract.spec.ts)在模拟材料请求返回 401 后，预期跳到 `/login`，15 秒后页面仍在 `/materials`。全量与单跑结果一致。
- 窄屏作业链路和跨班隔离用例在全量运行中通过。该结果与两项失败一并保留，全量套件结论为失败。

[同一提交的 GitHub Actions](https://github.com/HanoFleet/teamwork/actions/runs/47255382607) 是另一次运行。上表只记录这次本地干净克隆实测。
