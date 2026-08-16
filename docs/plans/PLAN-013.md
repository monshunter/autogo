# PLAN-013：发行英文 Harness locale

## 目标与范围

参考 `harness/locales/zh-CN` 建立对等的 `harness/locales/en-US` 完整资源集（65 个资源），把 `en-US` 加入 `supported_locales`，使 `autogo -i --lang en-US` 能安装完整英文 Harness；同步更新 CLI 帮助、产品文档、定向测试与黑盒验收。

范围包含资源包声明、英文资源正文、locale 规范化与 CLI 文案、定向测试、产品文档和安装验收。`zh-CN` 保持默认语言且资源正文不变；`zh`/`zh_CN`/`zh-CN` 与 `en`/`en_US`/`en-US` 的规范化语义不变，其他语言继续拒绝；不修改安装/迁移/事务逻辑，不修改用户个人全局 Harness，不执行 merge、rebase、push 或 PR。

## Phase 1：建立英文资源包契约

- [x] 1.1 将 `en-US` 加入 pack.json `supported_locales`，更新 locale 规范化错误文案与 CLI 帮助
- [x] 1.2 翻译全部 65 个 zh-CN 资源到 `harness/locales/en-US/`（24 Skill、3 辅助脚本、12 模板、21 project seeds、3 blocks、顶层 INDEX/README），保持结构、渲染 token 与单尾换行
- [x] 1.3 更新定向测试：`internal/resources` 与 `internal/cli` 的 en-US 拒绝测试改为接受测试，并新增 en-US catalog 结构与内容检查

## Phase 2：产品文档与黑盒验收

- [x] 2.1 更新 README 与 SPEC 的语言支持描述
- [x] 2.2 更新 Makefile acceptance，增加 en-US 安装验收并保持 zh-CN 验收

## Phase 3：验证与收口

- [x] 3.1 完整回归：`make format-check`、`go test ./...`、`make race`、`make vet`、`make acceptance` 与英文资源质量检查（无残留中文正文、渲染 token 完整、单尾换行、Python 脚本可编译）
- [x] 3.2 完成 Change Review、Progress 对账与原子 Commit
