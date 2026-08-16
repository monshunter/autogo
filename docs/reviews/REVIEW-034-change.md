# REVIEW-034：英文 Harness locale Change Review

## 审查对象

- Objective：`OBJ-013`
- 父 Plan：[PLAN-013](../plans/PLAN-013.md)
- 范围：`harness/pack.json`、`harness/locales/en-US/`（65 个翻译资源）、`internal/resources/` 与 `internal/cli/` 的 locale 文案与测试、`README.md`、`SPEC.md`、`Makefile` acceptance
- revision：`feat/en-locale` 当前完整任务 Diff

## 结论

PASS

## 正确性与边界

- `en-US` 已加入 `supported_locales`，目录名采用 `CanonicalLocale` 强制的规范形式 `en-US`（用户目标“locales/en”按代码规范化语义落地），`en`/`en_US`/`en-us` 全部解析为 `en-US`，其他语言继续明确拒绝。
- `zh-CN` 保持默认 locale，全部 65 个 zh-CN 资源正文未修改；安装、迁移、事务、Manifest 与双 Agent locale 一致检查逻辑未改变。
- en-US 资源与 zh-CN 一一对等：42 file、2 block、21 seed；Skill frontmatter `name`、渲染 token（`{{AGENT_DIR}}`、`{{INSTRUCTIONS_FILE}}`）、`AGENT-HARNESS` 区块 marker、文件路径与单尾换行全部保持。
- en-US 无任何 CJK 字符；en-US 根治理合同第 10 节按 locale 语义改写为“默认使用英语与用户沟通”（非逐字翻译，属有意的 locale 适配），文档模板示例故事（BUG-001/SPEC-001/REVIEW-001/ADR-001/EVO-001/journal/design/plan）主题由“中文参考样例”改为“英文参考样例”并保持内部一致。
- Python 辅助脚本仅翻译用户可见字符串与注释，逻辑与源码逐行一致（rally.py、build_index.py、resolve_agents.py），均通过 `py_compile`。
- CLI 帮助、`CanonicalLocale` 错误文案、README 与 SPEC 的语言支持描述已同步，不再存在“仅发行 zh-CN”或“en-US 未发行”的过期陈述。

## 当前 Evidence

- `temp/verify-en-locale.sh`（本地质量门禁，`temp/` 不入库）：65/65 文件对等、零 CJK、单尾换行、token 对等、frontmatter 名称匹配、Python 可编译，全部 PASS。
- `make format-check`、`go vet ./...`、`make race`、`go test ./...`：PASS（含新增 `TestLoadsEnglishLocale`、`TestEnglishCatalogHasNoChineseContent` 与改写后的 `TestRunLoadsExternalChineseAndEnglishPacks`）。
- `make acceptance`：PASS（exit 0）；`temp/en-project` 完成 `--lang en-US` 安装，根 `AGENTS.md` 含英文 Fast 公式、Manifest 记录 `"locale": "en-US"`、24 个 Skill 落盘、无 backups 目录；zh-CN 各验收路径保持通过。
- `git diff --check`：PASS；`git status` 无未登记资源或 pycache 残留（验收与校验脚本均将 pycache 重定向/清理）。

## 剩余边界

- 翻译由 LLM 分批产出，自动化检查覆盖结构、token、字符与可编译性；语义保真已对根治理合同、blocks、顶层文件与全部模板做人工抽检，其余 Skill 正文为分批抽检。后续如发现措辞问题可按单文件修订，不改变本 Objective 的完成状态。
- 本次只修改 AutoGo 源项目，未覆盖安装用户个人 `~/.autogo` Harness，未执行 push、merge 或发布。

## 下一步

进入 `autogo-change-close`：勾选 PLAN-013 全部 Item、更新 PROGRESS.md 汇总并创建单一工程意图的原子 Commit。
