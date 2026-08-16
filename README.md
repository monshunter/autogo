# AutoGo v0.3.0

AutoGo 是 Personal Agent Harness 的安装工具。它把工程治理规则、24 个 Skill 和完整参考样例安装到现有项目，让 Codex 或 Claude Code 直接使用这些能力；三项可选机械辅助由对应 Skill 自包含。

AutoGo 只负责安装、更新和迁移 Harness。它不接管 Agent 的计划、工具调用或任务状态，也不会在目标项目中安装任务 CRUD Runtime。

v0.3.0 的主要变化：

- Skills、完整参考样例、治理区块和辅助脚本从 Go raw string 迁移到独立 `harness/` 资源包；
- `make install` 把二进制安装到 Go 的 binary 路径，并将完整资源包整体替换到 `~/.autogo/harness/`；
- `--lang` 是全局 Harness 语言参数，默认 `zh-CN`，同时发行 `zh-CN` 与 `en-US`；
- Harness 不维护版本号或资源正文 checksum；安装 Manifest 只记录 AutoGo 版本、资源包、语言和管理路径；
- `autogo -i` 对 AutoGo 管理文件执行覆盖安装，并在同一事务内验证结果；安装后的 Skills 不自检 Harness；
- 默认适配 Codex，也可以通过参数选择 Claude Code；
- 同一项目可以同时安装两种 Agent 适配，二者分别管理；
- 只支持 macOS 和 Linux。

完整设计见 [`SPEC.md`](SPEC.md)。

## 1. 安装 AutoGo

从源码安装需要 Go，具体版本以 [`go.mod`](go.mod) 为准。AutoGo 本身只使用 Go 标准库。

```bash
make install
```

默认安装位置：

```text
$(go env GOBIN)/autogo
# 如果 GOBIN 为空，则为 $(go env GOPATH)/bin/autogo

~/.autogo/
└── harness/
    ├── pack.json
    └── locales/
        ├── zh-CN/
        └── en-US/
```

可以覆盖资源安装根或二进制目录：

```bash
make install AUTOGO_HOME=/path/to/autogo-home
make install BINDIR=/usr/local/bin
```

该命令不会修改 `PATH` 或 Shell 配置。如果安装目录已经在 `PATH` 中，可以直接检查：

```bash
command -v autogo
```

如果没有输出，请自行把 `go env GOBIN` 指向的目录、`$(go env GOPATH)/bin` 或自定义 `BINDIR` 加入 `PATH`。`make install` 不修改 Shell 配置。

AutoGo 不支持 Windows，也不提供 PowerShell 安装脚本。

## 2. 安装或更新 Harness

在目标项目根目录运行下面的命令即可安装 Codex 适配：

```bash
autogo -i
```

`-i` 与 `--install` 等价。目标目录可以省略，省略时使用当前工作目录：

```bash
autogo --install /path/to/project
```

默认 Agent 是 `codex`。安装 Claude Code 适配时显式指定：

```bash
autogo -i -a claude-code /path/to/project
```

`-a` 与 `--agent` 等价，目前只接受：

```text
codex
claude-code
```

目标目录也可以通过 `-t` 或 `--target` 指定，不能与位置参数同时使用：

```bash
autogo -i --agent claude-code --target /path/to/project
```

Harness 语言通过全局 `--lang` 指定：

```bash
autogo --lang zh-CN -i /path/to/project
```

`zh` 会规范化为 `zh-CN`，`en` 与 `en_US` 会规范化为 `en-US`。`zh-CN` 是默认语言；`en-US` 发行完整的英文 Harness。两种语言都是完整的对等发行物，不会回退到另一种语言或半翻译内容。同一项目内的 Codex 与 Claude Code 必须使用相同语言。

开发或调试未安装的资源包时，可以显式覆盖资源根：

```bash
autogo --resource-root ./harness --lang zh-CN -i --dry-run /path/to/project
```

默认运行时从 `AUTOGO_HOME/harness`（`AUTOGO_HOME` 未设置时为 `~/.autogo`）加载。资源根缺失、Manifest 无效、资源未登记、文件类型不安全或语言不可用时，会在写入目标项目前失败，不使用编译期资源兜底。

### 2.1 安全选项

安装和更新支持只预览不写入：

```bash
autogo -i --dry-run
```

还可以关闭已知旧布局迁移：

```bash
autogo -i --no-migrate-legacy
```

- `--no-migrate-legacy`：跳过可安全识别的旧 Harness 控制面迁移。

未指定 `--install`、参数错误或未知 Agent 时，命令会以非零状态退出。

查看帮助或版本不需要指定动作：

```bash
autogo --help
autogo --version
```

## 3. Agent 适配结果

AutoGo 维护一套通用 Harness 资源。Agent 参数只决定目标路径、治理文件名和 Manifest 归属，不会生成两套不同的工作流正文。

24 个 Skill 不各自维护重复的“后续路由”章节。主流程、失败回流和旁路能力统一记录在项目根 `AGENTS.md` 或 `CLAUDE.md` 的“Standard 主循环与 Skill 路由”章节，减少多处同步造成的漂移。

### 3.1 Codex

Codex 是默认 Agent。`autogo -i` 始终安装完整 Harness，结果为：

```text
project/
├── AGENTS.md
├── PROGRESS.md              # 全局唯一，create-if-missing
├── .agents/
│   └── skills/
│       └── autogo-<name>/
│           ├── SKILL.md
│           └── scripts/          # 仅有脚本的 Skill
├── .autogo/
│   ├── README.md
│   ├── INDEX.md
│   ├── templates/
│   └── manifests/codex.json
└── docs/
    ├── AGENTS.md
    ├── README.md
    ├── architecture/{README.md,INDEX.md}
    ├── bugs/{README.md,INDEX.md}
    ├── decisions/{README.md,INDEX.md}
    ├── harness/evolution/{README.md,INDEX.md}
    ├── journal/{README.md,INDEX.md}
    ├── operations/{README.md,INDEX.md}
    ├── plans/{README.md,INDEX.md}
    ├── reviews/{README.md,INDEX.md}
    ├── scenarios/{README.md,INDEX.md}
    └── specs/{README.md,INDEX.md}
```

### 3.2 Claude Code

Claude Code 使用自己的发现路径和治理文件名：

```text
project/
├── CLAUDE.md
├── PROGRESS.md              # 全局唯一，create-if-missing
├── .claude/
│   └── skills/
│       └── autogo-<name>/
│           ├── SKILL.md
│           └── scripts/          # 仅有脚本的 Skill
├── .autogo/
│   ├── README.md
│   ├── INDEX.md
│   ├── templates/
│   └── manifests/claude-code.json
└── docs/
    ├── CLAUDE.md
    ├── README.md
    ├── architecture/{README.md,INDEX.md}
    ├── bugs/{README.md,INDEX.md}
    ├── decisions/{README.md,INDEX.md}
    ├── harness/evolution/{README.md,INDEX.md}
    ├── journal/{README.md,INDEX.md}
    ├── operations/{README.md,INDEX.md}
    ├── plans/{README.md,INDEX.md}
    ├── reviews/{README.md,INDEX.md}
    ├── scenarios/{README.md,INDEX.md}
    └── specs/{README.md,INDEX.md}
```

两种适配都直接安装 catalog 中的全部材料，包括 24 个完整 Skill、完整参考样例，以及 10 个标准 docs 工作域的 README/INDEX。Codex 的 `.agents/` 与 Claude Code 的 `.claude/` 都只包含 `skills/`；参考样例、说明和安装清单统一进入项目 `.autogo/`。三个 Python 脚本分别安装在其 owner Skill 的 `scripts/` 中，不生成共享 `internal/` 目录。不存在“简洁版/完整版”安装模式，也不会随着项目推进再切换 Harness 版本。所有 Skill 的目录名和 frontmatter `name` 都使用 `autogo-` 前缀，例如 `autogo-change-intake`，避免与项目或其他发行方的同名 Skill 冲突。[Agent Skills 规范](https://agentskills.io/specification)只使用 `name` 和 `description` 发现与触发 Skill，因此所有“何时使用 / 不使用”的信息都位于 `description`，正文只在命中后加载并负责执行合同；AutoGo Skill 也不携带自定义 `metadata`。Claude Code 的 Skill 不再是指向 `.agents/skills/` 的包装文件，也不额外安装 `continue` 或 `evo` 别名 Skill。

`PROGRESS.md` 与 docs 工作区的 `README.md` / `INDEX.md` 都是 create-if-missing 项目文件：缺失时由 `autogo -i` 创建，已有内容及权限在重复安装下始终保留。`PROGRESS.md` 由主 Agent 维护，Codex 与 Claude Code 共用项目根的同一份文件。

### 3.3 同项目共存

可以在同一项目依次执行：

```bash
autogo -i -a codex
autogo -i -a claude-code
```

AutoGo 分别保存：

```text
.autogo/manifests/codex.json
.autogo/manifests/claude-code.json
```

非 Skill 资源由两种 Agent 在 `.autogo/` 中共享，固定路径的参考样例不按 Agent 改写，只有 Manifest 按 Agent 分开。安装器不创建 `.autogo/conflicts/` 或 `.autogo/backups/`；历史版本留下的目录不自动删除，避免销毁无法重建的用户数据。

## 4. 安装后的日常使用

用户仍通过自然语言使用 Agent：

```text
"根据这个需求完成实现并闭环验证。"
"修复这个问题，分析根因并补回归测试。"
"按 autogo-work-continue 恢复现场并继续。"
"按 autogo-harness-evolve 复盘并提出演进建议。"
"别摆烂，继续想办法。"
```

Harness 先根据当前 Evidence 选择 Fast 或 Standard：

```text
Fast：规则与工作树 → 最小改动 → 定向验证 → 对账 → 原子 Commit → brief

Standard：规则与事实 → 语义分支 → Objective + 正式 Plan
        → Plan Review → 所需 Skills → 验证 → Change Review
        → Reconcile → 关闭 Plan + 原子 Commit
        → 下一 Plan → Objective 完成
```

Fast 只在目标明确、影响局部、改动可逆、结果可验四项都成立时使用，不创建 Objective、正式 Plan 或正式 Review；任一条件失效立即升级 Standard。Standard 的每个交付增量都有正式 Plan，并在第一条 Phase Item 前通过 Plan Review。

根合同同时保留 `Observe → Understand → Decide → Act → Verify → Reconcile → Close` 内层工程循环和精简 Skill graph。graph 表达 Fast 收口与升级边界、Standard 固定门禁、按 description 选择的能力分组、部署顺序和失败回流；Investigation、Spec、Design、TDD、Env、E2E、Deploy 等具体使用条件仍由各 Skill 的 frontmatter `description` 拥有。

显式调用恢复或演进能力时使用完整名称 `autogo-work-continue` 与 `autogo-harness-evolve`。`autogo-rally` 通常由 Agent 在无证据停滞时自主触发，用户也可以用“加油”“别摆烂”“继续想办法”等自然语言触发。AutoGo 不生成无前缀别名。

首次进入已安装 Harness 的项目时，可以告诉 Agent：

```text
"按 autogo-harness-init 理解当前项目并初始化必要的项目事实，然后继续这个需求。"
```

`autogo-harness-init` 会先读取真实项目，只在确有领域特殊性时创建局部治理文件，并在已初始化的 docs 工作区中只创建当前任务需要的具体制品。

## 5. 完整 Harness 与项目状态边界

“完整安装”指治理区块、全部 Skill、完整参考样例、辅助脚本、全局进度入口和完整 docs 工作区骨架一次性安装。安装器创建的 `PROGRESS.md` 仅表示合法空状态，不伪造项目任务。首次安装仍不创建：

```text
./harness
harness.cmd
.harness/
WORKGRAPH.yaml
任意业务组件的治理文件
具体 Spec、Plan、Bug、Review 等任务制品
```

`PROGRESS.md` 在 `autogo -i` 时事务性 create-if-missing 创建，初始包含置于文档开头的使用规则、一个明确标注的格式样例和空的真实 Objectives 区域。主 Agent 在 Standard 目标出现时追加一个 Objective 区块及其内嵌 Plans Checklist；三种状态只用于 Objective，Plan 使用 `[ ]` / `[x]` 表达未完成或已完成。Fast 不写 Progress。Spec、Design、E2E、Deploy 等具体制品仍由实际风险信号和对应 Skill 决定。安装器不安装 `WORKGRAPH.yaml` 模板。

## 6. Fast / Standard 形式化

| 路由 | 准入与固定制品 |
|---|---|
| Fast | 明确、局部、可逆、可验全部成立；不创建 Objective、Plan 或 Review |
| Standard | Fast 任一条件为否或未知；使用语义分支、Objective、正式 Plan、Plan Review、Change Review、Evidence、Reconcile 和必要 Human Gate |

部署、重部署、滚动更新、重启或通过已有入口应用已批准镜像和配置，只要不改变产品定义行为，且目标、作用域、恢复和验证满足 Fast 四项，就一律走 Fast。环境名称和受控运行状态变化不自动触发 Standard；产品契约、持久数据语义、跨边界拓扑、外部依赖、Secret、权限、破坏性或不可逆变化仍按各自风险判断。

Progress 只记录最上层的 Objective 区块与内嵌 Plans Checklist，不使用表格或独立 Plans 章节，也不复制正式 Plan 的 Phase 和 Item。Agent 在新目标出现、Plan 开始、Plan 完成以及 Plans 新增/拆分/调整时更新它；Objective 始终按 Checklist 汇总。

Standard Intake 后立即创建至少一份正式 Plan。每份 Plan 只是一份按 Phase 组织的 Markdown Checklist：Phase 是边界清楚的小目标，Item 是可一次领取和完成的原子任务。Plan 与 Checklist 不拆分，Item 不展开实现过程，Plan 不保存执行过程、验证记录或额外状态。新建或实质调整的 Plan 必须在第一条 Item 前通过 Plan Review。Spec、Design、Scenario、Journal 和 Session Review 只在当前任务确有长期合同、复用、恢复或复盘价值时调用。

前端功能、页面交互、视觉、响应式、浏览器兼容或真实用户旅程需要用户界面 Evidence 时，`autogo-e2e-run` 会自主解析当前 Agent 的交互能力：纯 Web 使用专用浏览器控制，依赖现有登录标签页或 profile 时使用外部浏览器控制，桌面或跨应用步骤才增加桌面 UI 控制。用户显式指定 Chrome、Browser、Computer Use 或等价能力时不可静默替换；能力、授权、认证或环境不足时返回 `BLOCKED`，不会用单元测试或静态截图冒充真实 E2E。

Standard 不使用风险分数或等级。Agent 直接从目标未知、跨组件或契约、数据语义、并发容量、外部依赖、Secret 权限、生产破坏性或普通局部风险等实际信号，选择调查、兼容迁移、故障恢复、安全审查、Human Gate 或定向测试。

## 7. Harness Skills

```text
autogo-change-intake      autogo-instruction-resolve autogo-work-continue
autogo-investigate
autogo-spec-write         autogo-spec-review
autogo-solution-design    autogo-design-review
autogo-plan-write         autogo-plan-review
autogo-change-implement   autogo-tdd
autogo-change-review      autogo-e2e-run
autogo-env-manage         autogo-deploy
autogo-session-review     autogo-work-journal       autogo-change-close
autogo-bug-report         autogo-doc-index
autogo-harness-init       autogo-harness-evolve
autogo-rally
```

其中：

- Review 型 Skill 默认只读；
- `autogo-work-journal` 只在跨会话恢复、Waiting、Cancelled 的长期记录或用户明确要求时保存摘要；`autogo-session-review` 只在复杂工作、重复失败或明显流程浪费时复盘；
- `autogo-harness-init` 负责安装后的项目理解和按需初始化，不负责安装 Harness；
- `autogo-harness-evolve` 默认生成 Proposal，不能自行削弱风险、证据或 Human Gate 约束；
- `autogo-rally` 只在排除真实 Blocker 后恢复到下一项最小可验证行动，不拥有风险、路由或完成判断权限；
- 每个 Agent 目录都包含相同的 24 个完整 Skill，治理与路由正文只有一套源码事实源；Skill 的脚本、样例、资料和静态资源均由自身目录拥有。

## 8. 安装与更新安全

AutoGo 使用完整管理文件、托管区块和只记录路径所有权的 Manifest：

1. 所选 Agent 的根 `AGENTS.md` 或 `CLAUDE.md` 每次整文件覆盖为当前 `ROOT-CONTRACT`；
2. 其他 AutoGo 管理文件每次安装都覆盖为当前资源；
3. docs 托管区块每次替换区块正文，区块外项目内容和文件权限保持不变；
4. project seed 只在缺失时创建，已有内容和权限始终保留；
5. 每次写入由内存事务快照保护，安装后验证失败时回滚本轮变更，不持久化备份或冲突候选；
6. Manifest 只记录安装生命周期和路径所有权，不参与 Agent 的任务编排。

Manifest schema 3 记录 `autogo_version`、`harness_pack`、`locale`、托管路径和区块名，不记录 Harness 版本、catalog 摘要或内容哈希。旧 schema 1/2 Manifest 可就地升级，旧 checksum 只用于识别历史格式，不参与当前覆盖决策。资源改名或删除时使用显式历史 tombstone；另一 Agent 仍持有的共享内容继续保留。

默认安装会迁移可以安全识别的旧 Harness 控制面，同时保留：

```text
业务代码和项目文档
PROGRESS.md
WORKGRAPH.yaml
已有 docs 工作区和历史制品
.harness/ 中无法安全判断归属的 Evidence
```

旧项目若先安装 Claude Code，AutoGo 会保留尚未迁移的 `.agents/` 投影和旧 Manifest；等 Codex 安装时再完成对应迁移，不会由一个 Agent 消费另一个 Agent 的旧管理范围。

## 9. 外置 Harness 资源包

Harness 材料直接维护在 `harness/`：`pack.json` 只声明资源 ID、类型、作用域、目标路径和文件模式，不复制资源正文 checksum；发行内容按语言分别位于 `locales/zh-CN/` 与 `locales/en-US/`。Skill 的脚本和资料必须与 `SKILL.md` 一起保存在对应 Skill 目录，语言是资源包内的一级路由维度，不占用 `~/.autogo` 顶层。

`internal/resources/` 只保留固定资源根解析、资源包加载、locale 规范化与结构安全校验；Agent 适配器只保存目标目录和治理文件名映射。Go 源码不再保存 Skill、模板或治理正文。

`make install` 先完整暂存资源包，再整体替换 `~/.autogo/harness/`，不保留多版本目录或激活指针。安装后的 `autogo` 可以离开源码仓库运行，但必须能读取结构有效的已安装资源包；路径逃逸、symlink、重复项、未登记文件和缺失资源均 fail closed。

从旧布局升级时，默认安装会移除旧的 `~/.autogo/bin/autogo` 和 `~/.autogo/packs/`；如果显式将 `BINDIR` 设为 `AUTOGO_HOME/bin`，则保留并使用该自定义二进制目录。

三项可选机械辅助仍以 Python 脚本形式物化，但都由对应 Skill 自包含：

- `autogo-doc-index/scripts/build_index.py`：更新 docs 工作区索引；
- `autogo-rally/scripts/rally.py`：输出一句短促鼓励，让 Agent 继续下一项最小可验证行动；
- `autogo-instruction-resolve/scripts/resolve_agents.py`：解析受影响路径的治理规则链；

安装和更新不依赖 Python。只有 Agent 实际调用这些辅助脚本时才需要 Python 3；辅助脚本只使用 Python 标准库。Agent 无法运行脚本时，应直接完成等价操作。

## 10. 测试与验收

各项检查独立运行：

```bash
make format-check
make test
make race
make vet
make cross-build
make acceptance
git diff --check
```

Go 格式、单元测试、竞态检查、静态检查和交叉编译仍在项目根目录执行，构建输出位于 `bin/` 与 `dist/`。`make acceptance` 使用 `temp/autogo-home/` 作为隔离的 `AUTOGO_HOME`、`temp/go-bin/` 作为隔离的 `BINDIR` 完成真实 `make install`，然后从 `temp/` 仅通过 `PATH` 调用已安装二进制。它不会读取仓库资源，只有显式 `--resource-root` 调试用例会直接加载源码包。

端到端验收至少覆盖：

- 从 `temp/` 的 `PATH` 直接调用 `autogo`；
- 默认 Codex、显式 Claude Code，以及同项目共存；
- `zh-CN` 默认/显式选择、`en-US` 显式选择、其他语言拒绝、资源包缺失 fail closed；
- dry-run、幂等更新和非法 Agent 拒绝；
- 生成项目中的 24 个 `autogo-` 前缀 Skill、Agent 对应目录、模板、治理文件、Manifest 和具体正文，且不生成共享 `internal/`、`templates/workspace/` 或 `workflows/` 目录；
- 已有根 `AGENTS.md` / `CLAUDE.md` 被所选 Agent 的当前治理正文直接替换，未选择 Agent 的根治理文件保持不变；
- 两种 Agent 的 Skill 内容不引用另一种 Agent 的专属路径，共存项目只保留一个共享 docs 区块。

Go 测试覆盖资源结构和 symlink 拒绝、根治理文件整文件覆盖、docs 托管区块外内容保护、旧 Manifest 升级、旧版本迁移、Manifest 防伪、安装后验证和事务回滚。其他独立命令分别执行隔离 `AUTOGO_HOME` 安装、Linux/macOS amd64/arm64 交叉构建和 diff 检查。`temp/` 不属于发行内容；验收后保留隔离安装根与三个生成项目，方便直接检查。

## 11. 核心边界

Harness 明确禁止：

- 建立独立于原生 Agent 的第二控制面；
- 要求用户通过 Harness 命令驱动任务生命周期；
- 强制所有变更创建完整长篇 Spec、Design、Plan、Review 或重复任务状态文件；
- 安装时扫描目录并机械生成组件规则；
- 让 Skill 内包辅助代替 Agent 做风险、架构或产品决策；
- 让安装后的 Skill 自检 Harness、固定文案或元流程完整性；
- 通过降低 Evidence、Human Gate 或不可逆操作约束来提高表面效率。

`autogo` 是安装生命周期工具，不属于上述任务控制面。
