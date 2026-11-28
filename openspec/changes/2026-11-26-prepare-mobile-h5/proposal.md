# 手机浏览器复用作业批改流程

## Why

R021／R055 已有浏览器作业流程，缺少窄屏实际验证、可见的任务标识和真机证据。

## What Changes

复用同源网页与既有认证和接口，补窄屏任务展示和验证。

## Capabilities

- mobile-browser：窄屏作业及既有认证边界。

## Capability–Scenario Map

| Capability | 范围 | Requirements | Scenarios |
| --- | --- | --- | --- |
|`mobile-browser`|手机视口与来源边界|3|7|

## Out of Scope

- 独立 H5 域。
- 扩大跨源权限。
- 外部演示和最终交付冻结。

## Alternatives Considered

| 方案 | 放弃原因 |
| --- | --- |
| 另建手机客户端与认证 | 现有站点已能调用同一套会话和异步接口。 |

## Failure Path Coverage

非法正文 400、异源登录 403、跨班资源 404、依赖不可达 503。

## Success Criteria

- 窄屏真实浏览器记录 202、任务编号和实际终态。
- 同源会话和跨班拒绝由真实 HTTP 验证。
- 真机、状态链和七列审计原件另归档后再判断完整通过。

## 教师任务审计

增加教师导航入口和 `/task-audit`，复用审计列表和任务详情接口，支持桌面及窄屏。
