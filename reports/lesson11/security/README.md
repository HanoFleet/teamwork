# 安全测试与证据

第七批的 [正常应用制品扫描](scan-application.json) 退出 0，未豁免命中为 0；[同清单合成反证](scan-application-red.json) 退出 1，新增一条凭据规则命中。仓库、HTTP、安全浏览器断言及依赖审计随 [完整安全门禁收据](../acceptance/make_check_security.json) 退出 0。 [现场两处 npm 和固定版 Go 审计](dependency-audit.json) 显示 npm 高危及严重为 0，Go 无通报。

五镜像成员全扫属于延期的工程化范围。此前第三方镜像实扫仍有 6,295 条规则命中。Qdrant 1.13.2 的上游风险仍在，生产部署另行处理。 [Qdrant 上游公告](https://github.com/qdrant/qdrant/security/advisories/GHSA-f632-vm87-2m2f)
