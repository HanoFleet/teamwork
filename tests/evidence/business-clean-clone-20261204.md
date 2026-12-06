# 干净克隆的业务和故障恢复实测

2026-12-04 在独立 Compose 环境实跑。源码为 `91ab837f372b6bb0d24e25bd27f35bddaffe6e64`，使用隔离数据库和合成数据。对应第 9 课「回归与归档」及第 10 课「一键启动」。 

在仓库根目录，准备隔离 Compose 项目并启动服务后，执行 `python scripts/verify.py`。实际回执为退出码 **0**，耗时 272.17 秒；当次 `api`、`db`、`qdrant`、`rabbitmq`、`web`、`worker` 均为 healthy。环境准备参见[同一提交的 README](https://github.com/HanoFleet/teamwork/blob/91ab837f372b6bb0d24e25bd27f35bddaffe6e64/README.md)，执行入口为 [scripts/verify.py](https://github.com/HanoFleet/teamwork/blob/91ab837f372b6bb0d24e25bd27f35bddaffe6e64/scripts/verify.py)。

| 实测环节 | 从执行日志核对的结果 |
| --- | --- |
| 教师上传与学生检索 | 教师上传返回 201，本班学生可下载，关键词检索命中本班讲义并带出处。 |
| 班级隔离 | 跨班材料详情与不存在材料返回相同的 404；跨班提交与不存在作业也返回相同的 404。 |
| 批改请求与重复投递 | 首次批改返回 202，重复请求复用同一任务；重复投递后数据库只保留一条结果。 |
| Worker 停止与恢复 | Worker 停止时提交仍返回 202；恢复后任务自动到达 succeeded。强制结束 Worker 后任务重投，结果仍只有一条。 |
| RabbitMQ 停止与恢复 | 停止期间请求返回 202，任务保持 pending；恢复后任务自动到达 succeeded。 |

这次执行证明了上述业务和故障恢复断言通过。独立 Playwright 全量套件的结果单独记录。
