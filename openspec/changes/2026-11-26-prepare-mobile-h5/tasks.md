# 任务

## 0. 基线
- [x] H5-1 注册 R021／R055 的本地范围。verify: OpenSpec strict 和两个结构检查退出 0。

## 1. 实现及验证
- [x] H5-2 作业页面在窄屏展示任务编号和状态。verify: 前端构建和 Phase3.5 手机视口用例通过。
- [x] H5-3 独立部署记录 202、pending／running／succeeded、跨班 404 和七列审计。verify: 逐场景保存可追溯原件。
- [ ] H5-4 真机、受信来源预检和三组回归。verify: 独立真机原件和 R021／R055 原判据全部满足。

## 完成定义

只有完整原始验收证据才更新整项 PASS。

- [x] H5-5 补教师任务审计页面。verify: 在 frontend/e2e 执行 task-audit.spec.ts 并确认前端构建通过。
