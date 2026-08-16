# REVIEW-033：英文 Harness locale Plan Review

## 审查对象

- Objective：`OBJ-013`
- 父 Plan：[PLAN-013](../plans/PLAN-013.md)
- 当前产品合同：[SPEC.md](../../SPEC.md)
- 当前实现：`harness/pack.json`、`internal/resources/catalog.go`、`internal/cli/cli.go` 与 `Makefile`

## 审查范围

检查 Plan 是否完整覆盖用户明确要求的语义：参考 `harness/locales/zh-CN` 建立对等的英文 locale，使 `autogo` 达到中英双语 Harness 支持；同时保持 `zh-CN` 默认语义、其他语言拒绝边界、安装/迁移逻辑和既有验收不变。

## 结论

PASS

## 事实 owner

- [SPEC.md](../../SPEC.md) 继续拥有资源包、locale 规范化、安装生命周期与验收合同；本 Objective 需要修订其中“仅发行 zh-CN”的陈述，但不需要新建独立 Spec 或 Design。
- `harness/pack.json` 与 `internal/resources/catalog.go` 是 locale 支持的真实 owner：`CanonicalLocale` 已把 `en`/`en_US` 规范化为 `en-US`，`validateManifest` 要求 supported locale 必须为规范化形式，因此英文目录名必须是 `locales/en-US/`（用户目标“locales/en”按代码规范化语义落地为 `en-US`）。
- 英文资源正文是翻译结果，结构与渲染 token 必须与 zh-CN 对等；zh-CN 资源正文保持原 owner，本 Objective 不修改。

## 发现

- Plan 先固定资源包与代码契约，再翻译资源、更新定向测试，最后修订产品文档与黑盒验收，顺序成立。
- 65 个资源数量与结构（42 file、2 block、21 seed）已与 zh-CN 目录实际文件数对账一致；`Validate` 会强制 `en-US` 目录内全部文件登记，翻译与 `pack.json` 变更必须同时落地。
- 现有测试存在 en-US 拒绝假设（`TestLoadRejectsUnavailableEnglishLocale`、`TestRunLoadsExternalChinesePackAndRejectsUnavailableEnglish`、Makefile acceptance 的 `--lang en-US invalid-project` 负向行），实现时须按新契约对账为接受路径，不能只改资源声明。
- CLI 帮助、`CanonicalLocale` 错误文案与 README/SPEC 的“MVP 只发行 zh-CN”陈述需要同步修订，避免发行物与文档矛盾。
- 每个 Phase Item 都是单次可领取的结果，没有写入执行日志、实现细节或额外状态。

## 下一路由

进入 Phase 1，先更新 `pack.json` 与 locale 文案，再并行翻译英文资源并更新定向测试；若翻译中遇到结构或 token 无法对等的情况，回到 Plan 修订并重新 Review。
