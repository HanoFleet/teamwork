# 评审记录 05：人工确认（告警外部送达与内部接收的风险取舍）

- **用什么手段查**：**人工确认（风险取舍）**。核对 [11 月 25 日补充授权设计](../openspec/changes/2026-11-25-prepare-skill-observability/design.md) 与告警验收前置边界。
- **查了什么**：当外部真实通知渠道（目标地址、负责人、凭据）尚未提供时，是否允许先用隔离环境内的 Webhook 接收器验证告警触发与恢复链路，以及该结果能否算作“外部送达完成”。
- **判据**：内部技术验证可先行实施，但外部真实送达必须具备单独授权和真实外部回执，内部 ACK 严禁冒充外部送达完成。
- **结果**：人工确认通过风险取舍，并立即将结论固化为**新规约场景与自动化回归用例**：
  1. 规约固化：写入 [规约场景「无授权不冒充完成」](../openspec/changes/2026-11-25-prepare-skill-observability/specs/skill-observability/spec.md) 与 [任务 0.1、2.3](../openspec/changes/2026-11-25-prepare-skill-observability/tasks.md)，外部送达任务 2.3 保持未勾选；
  2. 用例固化：[tests/observability/test_receiver.py](../tests/observability/test_receiver.py) 断言触发与恢复回执均显式标为内部接收；[scripts/verify_observability.py](../scripts/verify_observability.py) 输出强制保留 `"external_delivery": "NOT_VERIFIED"`。相关实现随 [`f2b83b1`](https://github.com/HanoFleet/teamwork/commit/f2b83b1196f93a60061583d85e17b82f5c86c039) 入库。
