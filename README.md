# Personal Agent Harness v0.1.1

一套面向 Codex、Claude Code 等原生 AI Agent 的工程 Harness。它通过根/组件 `AGENTS.md`、20 个 Skill、风险工作流、模板和少量可选机械辅助，提高 Agent 从需求理解、设计、编码、验证到复盘演进的长期自主交付能力。

v0.1.1 是对 v0.1.0 运行模型的纠偏版本：

> **Agent 是唯一控制面；Harness 只提供治理、Skill、模板和可选辅助。**

目标项目中不会安装项目根 `./harness`，不会要求用户手工执行 Work、Doc、Component CRUD，也不会在安装阶段创建 `PROGRESS.md`、`WORKGRAPH.yaml`、大量 docs 子目录或组件 `AGENTS.md`。

完整设计见 [`SPEC.md`](SPEC.md)。

---

## 1. 一键安装

要求：Python 3.10+。安装器只使用 Python 标准库。

macOS / Linux：

```bash
unzip agent-harness-v0.1.1.zip
cd agent-harness-v0.1.1
./install.sh /path/to/your/project
```

安装到当前项目：

```bash
./install.sh .
```

预览而不写入：

```bash
./install.sh /path/to/your/project --dry-run
```

Windows PowerShell：

```powershell
.\install.ps1 -Target C:\path\to\project
```

安装器完成后退出，不会在目标项目中留下用户可见 Runtime 或长期运行命令。

---

## 2. 安装后的日常使用

用户继续以自然语言使用原生 Agent：

```text
“根据这个需求完成实现并闭环验证。”
“修复这个问题，分析根因并补回归测试。”
“/continue”
“/evo”
```

Agent 应自动完成：

```text
理解目标和边界
→ 评估 R0–R3 风险
→ 选择最小充分 Skill 路径
→ 按需创建或更新 Spec / Design / Plan / Progress
→ 编码、测试、Review、E2E、部署准备
→ 对账、记录 Evidence、关闭任务
```

用户不需要先运行：

```text
harness work create
harness doc new
harness component init
harness work close
```

这些命令在 v0.1.1 中不存在。

首次进入一个已安装 Harness 的项目时，可以直接告诉 Agent：

```text
“按 harness-init 理解并最小化初始化当前项目，然后继续这个需求。”
```

`harness-init` 会先阅读真实项目，按需补充根 `AGENTS.md` 的项目事实上下文，再只为确有领域特殊性的语义组件创建局部 `AGENTS.md`，并只在当前工作真正需要时创建 docs 工作区。

---

## 3. 最小安装结果

```text
project/
├── AGENTS.md                       # 安全插入 Harness 根治理区块
├── .agents/                         # Codex / canonical Agent Skills
│   ├── VERSION
│   ├── HARNESS-MANIFEST.json       # 仅用于安装/更新/卸载安全
│   ├── README.md
│   ├── INDEX.md
│   ├── skills/<name>/SKILL.md      # 20 个 Agent Skill
│   ├── workflows/                  # 风险工作流与 Skill Graph
│   ├── templates/                  # 组件、工作区、文档、可选进度模板
│   └── internal/                   # 可选机械辅助，不是控制面
├── CLAUDE.md                       # 只包含读取 AGENTS 的兼容桥
├── .claude/skills/<name>/SKILL.md  # 20 个委托包装 + continue/evo 手动别名
└── docs/
    ├── AGENTS.md                   # docs 作用域规则
    └── README.md                   # 最小入口说明
```

新安装**不会**创建：

```text
./harness
harness.cmd
.harness/runtime/
PROGRESS.md
WORKGRAPH.yaml
docs/specs/
docs/plans/
frontend/AGENTS.md
backend/AGENTS.md
```

后五类制品只有在任务风险和项目事实需要时，才由 Agent 自动创建。

---

## 4. 渐进式形式化

| 风险/复杂度 | 默认状态与制品 |
|---|---|
| R0 | 不建立任务状态，直接执行和基础验证 |
| R1 | Agent 原生 Todo、轻量 Plan 或必要 Journal |
| R2 | 按需创建 Spec、Design、Plan、Review、E2E；仅跨阶段、跨会话或需要全局视图时维护根 `PROGRESS.md` |
| R3 / 多 Agent / 多 Worktree | 在 R2 基础上，复杂依赖确有需要时才启用可选 `WORKGRAPH.yaml` |

即使创建了 `PROGRESS.md` 或 `WORKGRAPH.yaml`，它们也由 Agent 根据实际工作自动维护，不是用户操作界面。

---

## 5. 内置 Skills

```text
change-intake      work-continue      investigate
spec-write         spec-review
solution-design    design-review
plan-write         plan-review
change-implement   tdd
change-review      e2e-run
env-manage         deploy
change-close       bug-report         session-review
harness-init       harness-evolve
```

其中：

- `/continue` 对应 `work-continue`；
- `/evo` 对应 `harness-evolve`；
- Review 型 Skill 默认只读；
- `harness-init` 是安装后的项目理解与按需初始化，不是安装器；
- `harness-evolve` 默认生成 Proposal，不会无约束自修改治理内核。

兼容策略：`.agents/skills/` 是唯一规范 Skill 源，20 个 Skill 均使用 `name`、`description` 和标准 `metadata` Front Matter。`.claude/skills/` 安装轻量委托包装，并额外提供 `continue`、`evo` 两个手动命令别名；包装通过 `${CLAUDE_PROJECT_DIR}` 读取规范 Skill，不复制工作流正文。`CLAUDE.md` 只负责治理桥接，因此不会维护两套流程。客户端不展示别名时，也可以直接用自然语言要求 Agent 执行 `work-continue` 或 `harness-evolve`。

---

## 6. 安装安全与升级

安装器采用托管区块和文件哈希：

1. 已有根 `AGENTS.md`、`docs/AGENTS.md` 和 `docs/README.md` 内容保留；
2. Harness 只更新自己的托管区块；
3. 已安装文件没有本地修改时可安全升级；
4. 本地修改不会被静默覆盖；
5. 上游版本与本地修改冲突时，建议版本写到 `.agents/.install-conflicts/`；
6. 被替换文件先备份到 `.agents/.install-backups/`；
7. Manifest 仅用于安装生命周期，不参与 Agent 任务编排。

强制备份后替换本地修改的 Harness 管理文件：

```bash
./install.sh /path/to/project --force
```

---

## 7. 从 v0.1.0 升级

直接运行新版安装器：

```bash
./install.sh /path/to/project
```

安装器会在可安全识别时移除旧控制面：

```text
项目根 harness / harness.cmd
.harness/runtime/
.harness/config.yaml
旧 YAML Workflow 和 Schema Runtime 文件
```

同时保留：

```text
已有业务代码和项目文档
PROGRESS.md
WORKGRAPH.yaml
已有 docs 工作区和历史制品
本地修改过的旧文件
.harness/ 中无法安全判断的用户 Evidence
```

不迁移旧运行时：

```bash
./install.sh /path/to/project --no-migrate-legacy
```

v0.1.0 中已有的 `PROGRESS.md` 或 `WORKGRAPH.yaml` 不再是强制事实源；Agent 可在下一次 `/continue` 时对账后决定继续使用、简化或归档。

---

## 8. 卸载

从发行包目录执行：

```bash
./uninstall.sh /path/to/project
```

Windows PowerShell：

```powershell
.\uninstall.ps1 -Target C:\path\to\project
```

卸载器只删除未被本地修改的 Harness 管理文件和托管区块。它不会删除项目代码、业务文档、`PROGRESS.md`、`WORKGRAPH.yaml` 或 Agent 已产生的实际工作制品。

---

## 9. 可选内部辅助

`.agents/internal/` 中包含：

- `build_index.py`：更新 docs 工作区索引；
- `resolve_agents.py`：解析多个受影响路径的 AGENTS 规则链；
- `validate_harness.py`：检查最小结构、Skill 契约和遗留 Runtime。

这些脚本主要供 Skill 自动调用，不是用户日常入口，也不负责风险评估、任务拆解、状态流转或完成判断。Agent 无法执行脚本时，应直接完成等价操作。

调试时可以手工运行验证器，但这不是正常工作流的前置要求：

```bash
python3 .agents/internal/validate_harness.py --root .
```

---

## 10. 核心边界

Harness 明确禁止：

- 建立独立于原生 Agent 的第二控制面；
- 要求用户通过 Harness 命令驱动任务生命周期；
- 所有变更强制创建 Work Item、Spec、Plan 和 Workgraph；
- 安装时扫描目录并机械生成组件规则；
- 让内部脚本代替 Agent 做风险、架构或产品决策；
- 通过降低 Evidence、Human Gate 或不可逆操作约束来提高表面效率。
