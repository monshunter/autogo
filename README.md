# AutoGo v0.3.0

AutoGo 是 Personal Agent Harness 的安装工具。它把工程治理规则、20 个 Skill、工作流、模板和三项可选机械辅助安装到现有项目，让 Codex 或 Claude Code 直接使用这些能力。

AutoGo 只负责安装、更新和迁移 Harness。它不接管 Agent 的计划、工具调用或任务状态，也不会在目标项目中安装任务 CRUD Runtime。

v0.3.0 的主要变化：

- Skills、模板、治理区块、工作流和辅助脚本从 Go raw string 迁移到独立 `harness/` 资源包；
- `make install` 把二进制安装到 Go 的 binary 路径，并将完整资源包整体替换到 `~/.autogo/harness/`；
- `--lang` 是全局 Harness 语言参数，MVP 默认且仅发行 `zh-CN`，英文翻译留待 MVP 完成后；
- Harness 不维护版本号；安装 Manifest 只记录 AutoGo 版本、语言和资源 catalog digest；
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
    ├── common/
    └── locales/zh-CN/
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

`zh` 会规范化为 `zh-CN`。当前中文 MVP 只发行 `zh-CN`；`en-US` 会明确拒绝，不会回退到中文或半翻译内容。同一项目内的 Codex 与 Claude Code 必须使用相同语言。

开发或调试未安装的资源包时，可以显式覆盖资源根：

```bash
autogo --resource-root ./harness --lang zh-CN -i --dry-run /path/to/project
```

默认运行时从 `AUTOGO_HOME/harness`（`AUTOGO_HOME` 未设置时为 `~/.autogo`）加载。资源根缺失、Manifest 无效、文件哈希不匹配或语言不可用时，会在写入目标项目前失败，不使用编译期资源兜底。

### 2.1 安全选项

安装和更新支持只预览不写入：

```bash
autogo -i --dry-run
```

另外支持：

```bash
autogo -i --force
autogo -i --no-migrate-legacy
```

- `--force`：先备份，再替换本地修改过的 Harness 管理文件；
- `--no-migrate-legacy`：跳过可安全识别的旧 Harness 控制面迁移。

未指定 `--install`、参数错误或未知 Agent 时，命令会以非零状态退出。

查看帮助或版本不需要指定动作：

```bash
autogo --help
autogo --version
```

## 3. Agent 适配结果

AutoGo 维护一套通用 Harness 资源。Agent 参数只决定目标路径、治理文件名和 Manifest 归属，不会生成两套不同的工作流正文。

20 个 Skill 不各自维护重复的“后续路由”章节。主流程、失败回流和旁路能力统一记录在项目根 `AGENTS.md` 或 `CLAUDE.md` 的“标准运行循环与 Skill 路由”章节，减少多处同步造成的漂移。

### 3.1 Codex

Codex 是默认 Agent。`autogo -i` 始终安装完整 Harness，结果为：

```text
project/
├── AGENTS.md
├── .agents/
│   ├── README.md
│   ├── INDEX.md
│   ├── skills/autogo-<name>/SKILL.md
│   ├── workflows/
│   ├── templates/
│   └── internal/
├── .autogo/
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
├── .claude/
│   ├── README.md
│   ├── INDEX.md
│   ├── skills/autogo-<name>/SKILL.md
│   ├── workflows/
│   ├── templates/
│   └── internal/
├── .autogo/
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

两种适配都直接安装 catalog 中的全部材料，包括 20 个完整 Skill、工作流、模板、辅助脚本，以及 10 个标准 docs 工作域的 README/INDEX；不存在“简洁版/完整版”安装模式，也不会随着项目推进再切换 Harness 版本。所有 Skill 的目录名和 frontmatter `name` 都使用 `autogo-` 前缀，例如 `autogo-change-intake`，避免与项目或其他发行方的同名 Skill 冲突。[Agent Skills 规范](https://agentskills.io/specification)只要求用于发现与触发的 `name` 和 `description`，因此 AutoGo Skill 不再携带自定义 `metadata`。Claude Code 的 Skill 不再是指向 `.agents/skills/` 的包装文件，也不额外安装 `continue` 或 `evo` 别名 Skill。

docs 工作区的 `README.md` 和 `INDEX.md` 是 create-if-missing 初始化文件：缺失时由 `autogo -i` 创建，已有文件及其权限始终保留，之后由项目和 Agent 共同维护。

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

备份和冲突候选位于 `.autogo/backups/` 与 `.autogo/conflicts/`，按 Agent 和安装批次隔离。更新一个 Agent 时，不会认领或改写另一个 Agent 的专属管理文件。

## 4. 安装后的日常使用

用户仍通过自然语言使用 Agent：

```text
"根据这个需求完成实现并闭环验证。"
"修复这个问题，分析根因并补回归测试。"
"按 autogo-work-continue 恢复现场并继续。"
"按 autogo-harness-evolve 复盘并提出演进建议。"
```

Harness 引导 Agent 完成：

```text
读取或初始化 PROGRESS.md
→ 对账真实状态并建立 Objective → Plan → Spec
→ 从父 Plan 领取一个 ready Spec
→ 选择最小充分 Skill 路径
→ 编码、测试、Review、E2E 和部署准备
→ 按 Evidence 更新 Spec 验收与 Plan Checklist
→ 回写 PROGRESS.md
→ 领取下一 ready Spec，直到完成、阻塞或 Human Gate
```

显式调用恢复或演进能力时使用完整名称 `autogo-work-continue` 与 `autogo-harness-evolve`。AutoGo 不生成无前缀别名；用户也可以直接用自然语言表达同样的意图。

首次进入已安装 Harness 的项目时，可以告诉 Agent：

```text
"按 autogo-harness-init 理解当前项目并初始化必要的项目事实，然后继续这个需求。"
```

`autogo-harness-init` 会先读取真实项目，只在确有领域特殊性时创建局部治理文件，并在已初始化的 docs 工作区中只创建当前任务需要的具体制品。

## 5. 完整 Harness 与项目状态边界

“完整安装”指治理区块、全部 Skill、工作流、模板、辅助脚本和完整 docs 工作区骨架一次性全部安装。项目任务状态和项目专属规则必须来自真实工作，不能由安装器提前伪造，因此首次安装仍不创建：

```text
./harness
harness.cmd
.harness/
PROGRESS.md
WORKGRAPH.yaml
任意业务组件的治理文件
具体 Spec、Plan、Bug、Review 等任务制品
```

`PROGRESS.md` 在首次真实工作生命周期开始时由 Agent 创建并持续维护；`WORKGRAPH.yaml`、具体 docs 制品和组件治理文件仍按实际风险和项目结构创建。安装器只初始化标准工作域及其 README/INDEX，不伪造任何任务状态。

## 6. 渐进式形式化

| 风险或复杂度 | 默认状态与制品 |
|---|---|
| R0 | 在 `PROGRESS.md` 维护最小 Plan/Spec 状态；通常不创建独立长篇文档 |
| R1 | 在 Progress 下维护 Plan/Spec；使用原生 Todo、轻量 Plan 或必要 Journal |
| R2 | 在 Progress 下维护 Plan/Spec；按需创建正式 Spec、Design、Plan、Review、E2E |
| R3、多 Agent、多 Worktree | 在 R2 基础上，复杂依赖确有需要时才启用可选 `WORKGRAPH.yaml` |

Plan 是父工作单元，管理子 Spec、依赖、实施 Checklist 和完成汇总。每轮工作从 Progress 读取或领取 Spec，结束前回写实际状态和 Evidence，再继续下一 ready Spec。这些状态由 Agent 根据实际工作维护，不是用户操作界面。

## 7. Harness Skills

```text
autogo-change-intake      autogo-work-continue      autogo-investigate
autogo-spec-write         autogo-spec-review
autogo-solution-design    autogo-design-review
autogo-plan-write         autogo-plan-review
autogo-change-implement   autogo-tdd
autogo-change-review      autogo-e2e-run
autogo-env-manage         autogo-deploy
autogo-change-close       autogo-bug-report         autogo-session-review
autogo-harness-init       autogo-harness-evolve
```

其中：

- Review 型 Skill 默认只读；
- `autogo-harness-init` 负责安装后的项目理解和按需初始化，不负责安装 Harness；
- `autogo-harness-evolve` 默认生成 Proposal，不能自行削弱风险、证据或 Human Gate 约束；
- 每个 Agent 目录都包含相同的 20 个完整 Skill，工作流正文只有一套源码事实源。

## 8. 安装与更新安全

AutoGo 使用托管区块和 SHA-256 Manifest：

1. 保留项目已有治理文件和 docs 内容；
2. 只更新 AutoGo 自己的托管区块；
3. 管理文件未被修改时可以安全升级；
4. 本地修改默认保留，不会静默覆盖；
5. 当前资源与本地修改冲突时，候选文件写入 `.autogo/conflicts/`；
6. 强制替换或迁移前，原文件备份到 `.autogo/backups/`；
7. Manifest 只记录安装生命周期，不参与 Agent 的任务编排。

Manifest 记录 `autogo_version`、`harness_pack`、`locale` 和 `catalog_digest`，不记录 Harness 版本。路径、托管区块名和哈希格式会按所选 Agent 的当前资源清单严格校验；旧 schema 1 Manifest 可就地升级。资源改名或删除时使用显式历史 tombstone，先备份再清理，不能借 Manifest 删除任意项目文件。

默认安装会迁移归属和哈希可以安全确认的旧 Harness 控制面，同时保留：

```text
业务代码和项目文档
PROGRESS.md
WORKGRAPH.yaml
已有 docs 工作区和历史制品
本地修改过的文件
.harness/ 中无法安全判断归属的 Evidence
```

旧项目若先安装 Claude Code，AutoGo 会保留尚未迁移的 `.agents/` 投影和旧 Manifest；等 Codex 安装时再完成对应迁移，不会由一个 Agent 消费另一个 Agent 的旧管理范围。

## 9. 外置 Harness 资源包

Harness 材料直接维护在 `harness/`：`pack.json` 声明资源 ID、类型、作用域、目标路径、文件模式与 SHA-256；语言内容位于 `locales/zh-CN/`，三项不需要翻译的 Python 辅助位于 `common/`。语言是资源包内的一级路由维度，不占用 `~/.autogo` 顶层。

`internal/resources/` 只保留固定资源根解析、资源包加载、locale 规范化、哈希与路径校验；Agent 适配器只保存目标目录和治理文件名映射。Go 源码不再保存 Skill、模板或治理正文。

`make install` 先完整暂存资源包，再整体替换 `~/.autogo/harness/`，不保留多版本目录或激活指针。安装后的 `autogo` 可以离开源码仓库运行，但必须能读取有效的已安装资源包；资源损坏时 fail closed。

从旧布局升级时，默认安装会移除旧的 `~/.autogo/bin/autogo` 和 `~/.autogo/packs/`；如果显式将 `BINDIR` 设为 `AUTOGO_HOME/bin`，则保留并使用该自定义二进制目录。

三项可选机械辅助仍以 Python 脚本形式物化到所选 Agent 的 `internal/` 目录：

- `build_index.py`：更新 docs 工作区索引；
- `resolve_agents.py`：解析受影响路径的治理规则链；
- `validate_harness.py`：检查完整 Harness 资源、Progress 生命周期标记、Plan/Spec 模板关系、Skill 契约和遗留 Runtime。

安装和更新不依赖 Python。只有 Agent 实际调用这些辅助脚本时才需要 Python 3；辅助脚本只使用 Python 标准库。Agent 无法运行脚本时，应直接完成等价操作。

## 10. 测试与验收

完整检查入口是：

```bash
make verify
```

Go 格式、单元测试、竞态检查、静态检查和交叉编译仍在项目根目录执行，构建输出位于 `bin/` 与 `dist/`。`make acceptance` 使用 `temp/autogo-home/` 作为隔离的 `AUTOGO_HOME`、`temp/go-bin/` 作为隔离的 `BINDIR` 完成真实 `make install`，然后从 `temp/` 仅通过 `PATH` 调用已安装二进制。它不会读取仓库资源，只有显式 `--resource-root` 调试用例会直接加载源码包。

端到端验收至少覆盖：

- 从 `temp/` 的 `PATH` 直接调用 `autogo`；
- 默认 Codex、显式 Claude Code，以及同项目共存；
- `zh-CN` 默认/显式选择、尚未发行的 `en-US` 拒绝、资源包缺失 fail closed；
- dry-run、幂等更新和非法 Agent 拒绝；
- 生成项目中的 20 个 `autogo-` 前缀 Skill、Agent 对应目录、模板、工作流文档、治理文件、Manifest 和具体正文；
- 两种 Agent 的 Skill 内容不引用另一种 Agent 的专属路径，共存项目只保留一个共享 docs 区块。

`make verify` 通过 Go 测试覆盖资源哈希和 symlink 拒绝、本地修改保护、force 备份、旧 Manifest 升级、旧版本迁移、Manifest 防伪和事务回滚，并执行隔离 `AUTOGO_HOME` 安装、Linux/macOS amd64/arm64 交叉构建、文件清单和 diff 检查。`temp/` 不属于发行内容；验收后保留隔离安装根与三个生成项目，方便直接检查。

## 11. 核心边界

Harness 明确禁止：

- 建立独立于原生 Agent 的第二控制面；
- 要求用户通过 Harness 命令驱动任务生命周期；
- 强制所有变更创建完整长篇 Spec、Design、Plan、Review 和 Workgraph；
- 安装时扫描目录并机械生成组件规则；
- 让内部辅助代替 Agent 做风险、架构或产品决策；
- 通过降低 Evidence、Human Gate 或不可逆操作约束来提高表面效率。

`autogo` 是安装生命周期工具，不属于上述任务控制面。
