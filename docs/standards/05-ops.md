# 05 部署运维规范

| 项目 | 内容 |
| --- | --- |
| 规范编号 | `05-ops` |
| 掌管范围 | 制品、运行环境、构建、健康检查、日志、发布与回滚、数据变更顺序、备份恢复 |
| 落地方式 | 镜像、健康检查、日志字段、端口等常驻约束写入 `.cursor/rules/campusclaw-standards.mdc`；“按规范发一次版本”写成技能 |
| 违反时 | 不得发布；先改 Compose/Dockerfile/文档，再重新验证 |

## 这一页管什么

管一次发布从构建到回滚的完整路径：镜像是否可复现、环境是否只换配置、健康检查是否分层、日志是否能排障、回滚是否演练过、数据变更是否向后兼容。

不管：资源访问控制归 `03-security.md`；接口契约归 `02-backend.md`，本页只引用。

## 项目事实

> 第 7 课已把可运行代码恢复到根目录的 `backend/`、`frontend/` 和 Compose；`archive/campusclaw-baseline.zip` 只是历史快照。本文中的 `backend/`、`frontend/` 指向当前代码。

- Compose 服务：`web`（Nginx）、`api`（Go）、`db`（MySQL 8）、`qdrant`；第 8 课规约再增加 `rabbitmq` 和 `worker`，两者都不映射宿主端口；只有 `web` 映射宿主端口 `WEB_PORT`（默认 8080）。
- 卷：`db_data`、`uploads`、`qdrant_data`；第 8 课 RabbitMQ 数据卷；`docker compose down` 不带 `-v` 保留数据。
- `api` 镜像分两阶段：`golang:1.26.11-alpine` 构建，`alpine:3.21` 运行；运行镜像当前包含 `ca-certificates`；`worker` 复用同一多阶段构建镜像。Go 1.26.11 是第 9 课依赖清零后的工具链，`backend/go.mod` 的 `toolchain` 与镜像补丁版本一致。
- 健康检查：`/live` 是存活检查，不查依赖；`/health` 是就绪检查，查 MySQL、Qdrant、嵌入配置；`/ready` 是 `/health` 的别名。
- 日志：stdout 单行 JSON，字段 `ts/level/msg/request_id`，请求日志加 `method/path/status/duration_ms`；worker 日志加 `task_id/submission_id/student_id/status/attempts/duration_ms`。
- 配置：全部来自 `.env`；`.env.example` 只保留键名/占位；密钥不入库。
- 数据迁移：`db.Migrate`（含 `csrf_migration.go`、`phase32.go`、`phase33.go`）只增表/列/索引，空库与旧库均可幂等升级并保留旧数据。

## 规范条目

| 条目 | 项目事实 | 为什么 | 怎么检查 |
| --- | --- | --- | --- |
| 可复现构建 | `go.mod`/`go.sum`、`package-lock.json` 入库；Dockerfile 多阶段；运行镜像只放二进制和运行时依赖 | 同一提交构建出不同产物，回滚和排障都不可信 | 同一提交连续构建两次，镜像摘要或运行产物应一致 |
| 镜像标签 | 镜像用提交号或版本号打标签，不用 `latest` 作为唯一标识；`v2.0.0-baseline` 标记改造前基线，`v0.1.0-skeleton` 标记本次骨架 | 只有 `latest` 无法回退到确定版本 | `docker images` 能看到提交号/版本标签；README 记录对应关系 |
| 同镜像跨环境 | 开发、测试、演示共用同一镜像，只替换 `.env`；密钥与环境变体分开存放 | 换环境重新构建会引入未验证差异 | 用同一镜像换一份 `.env` 启动，功能一致 |
| 健康检查分层 | `/live` 200 只证明进程活着，不查 MySQL/Qdrant；`/health` 和 `/ready` 依赖正常 200，任一失败 503 并给 `checks` | 把存活和就绪混在一起会让“进程活着”和“能服务”混淆 | 停 db：`/live` 200、`/health` 503 `db=false`；停 Qdrant：`/health` 503 `qdrant=false` |
| 结构化日志 | stdout 单行 JSON；`ts` RFC3339 UTC；`request_id` 来自 `X-Request-ID` 或生成；不写口令、令牌、Cookie、正文、绝对路径、DSN | 多行日志和缺 request_id 无法串联一次请求 | `docker compose logs api` 每行可被 `jq` 解析；同一请求的响应头和日志 id 一致 |
| 优雅停机 | SIGTERM 后停止接新连接，等待在途请求最多 10 秒，再退出；迁移和索引写入不在中途强杀 | 直接 kill 会切断请求并留下半写状态 | 慢请求期间 `docker compose stop api`，请求完成且退出码 0 |
| 发布顺序 | 构建镜像打提交号 → 先加后删迁移 → 滚动/重建 api → `/ready` 通过 → 记录版本与验证结论 | 先删列/先切流量会导致旧版本不可用 | 按顺序演练一次；每步有命令和结果 |
| 回滚 | 保留上一版本镜像标签；回滚只切回上一标签，不反向执行迁移；步骤写进 README 并演练 | 没演练的回滚在故障时不可用 | 执行一次回滚，记录耗时；回滚后 `/ready` 通过 |
| 数据变更顺序 | 迁移先加列/表，代码同时兼容新旧；删除列/表放到下一个版本；`0001` 基线不改 | 先删后加会让旧实例和回滚失败 | 旧库升级后旧接口仍可用；回滚版本能读新结构 |
| 备份与恢复 | 备份 MySQL、`uploads` 卷、Qdrant 卷；保留期 7 天；每学期演练一次恢复 | 只备份数据库会丢失文件和向量 | 在临时目录恢复一次，材料详情、文件和检索都可用 |
| 端口与网络 | 只有 `web` 有 `ports`；`db`、`qdrant`、模型网关、`rabbitmq`、`worker` 不映射宿主；api/worker 只在 Compose 网络内 | 暴露数据库/Qdrant/消息代理等于绕过所有授权 | `docker compose config` 检查 `ports`；宿主连接 3306/6333/5672 失败 |
| 异步任务运维 | RabbitMQ 队列 durable、消息 persistent；重试队列按 1/2/4/8/16 秒 TTL；死信 `grade.dead` 保留 payload（含 submission_version）和最后错误；worker 可单独 stop/start；日志按 `task_id` 可查 | 不持久化会丢任务，不隔离死信会无限重试 | 停 worker 提交仍 202；重启 rabbitmq 消息仍在；停 broker 后 outbox 补投；死信可查；编辑后旧任务仍批改旧正文 |
| 版本标签与记录 | 骨架基线、每次发布打标签；第 8 课验收后打 `async-202`；`docs/verification.md` 记录版本、命令、结果、负责人 | 没有标签和记录无法复现“当时验的是什么” | `git tag` 有基线标签；验证记录含提交号 |

## 本课最小集合

1. 一键启动：`cp .env.example .env` → 填值 → `docker compose up --build -d --wait` → `/live` 200、`/health` 200。
2. 分层健康检查：`/live` 不查依赖；`/health`/`/ready` 查 MySQL、Qdrant、嵌入配置。
3. 单行 JSON 日志 + request ID。
4. 镜像/提交号标签和回滚路径。
5. 端口最小暴露：只有 `web`。
6. 备份清单：MySQL、`uploads`、Qdrant；第 8 课再加 RabbitMQ durable 队列。
7. 异步任务：worker 可独立启停；停 broker 提交仍 202；恢复后 outbox 补投；死信可查。

## 违反时怎么处理

- `/health` 只报存活：改为 `/live` 只报存活，`/health` 报依赖；这是本项目的明确语义。
- 日志多行或没有 request_id：补日志中间件，补单测。
- Compose 暴露 db/qdrant 端口：删除 `ports`，重新跑 `docker compose config`。
- worker 在写结果前 ACK、或提交事务内 publish：退回，按 `02-backend.md` 的 outbox/worker 规则改。
- 没有回滚标签或步骤：阻断发布，补标签和演练记录。
- 例外（例如本地 HTTP 下 Cookie 不加 `Secure`）：写进本规范，注明只在本地生效。
