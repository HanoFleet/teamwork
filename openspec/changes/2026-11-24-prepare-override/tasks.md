# Tasks

## 0. 基线与实施

- [x] 0.1 R037：按design及spec实现teacher-grade-override，不得在httpapi写SQL。verify: cd backend && go test ./internal/...
- [x] 0.2 R039：将所有Scenario绑定确定性单测与实际HTTP/数据库断言。verify: make check
- [x] 0.3 R037/R039：独立复测全部成功与失败路径，保存SHA、命令、exit及原始证据。verify: make check-security
- [x] 0.4 R003/R036：全量回归及场景追溯由角色三复现，规约任务保持未勾选直到验收。verify: python3 scripts/verify.py

## 完成定义
场景全部满足、用例通过、门禁通过、文档同步、验证记录归档；任务仅由角色三复现后勾选。
