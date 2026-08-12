package resources

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var testCatalog Catalog

func TestMain(main *testing.M) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		fmt.Fprintln(os.Stderr, "resolve resources test source path")
		os.Exit(1)
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", "..", "harness"))
	catalog, err := Load(root, DefaultLocale)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load test Harness pack: %v\n", err)
		os.Exit(1)
	}
	testCatalog = catalog
	os.Exit(main.Run())
}

func Files() []Asset {
	return testCatalog.Files()
}

func Blocks() []Block {
	return testCatalog.Blocks()
}

func Seeds() []Seed {
	return testCatalog.Seeds()
}

func TestCatalogShapeAndContent(t *testing.T) {
	files := Files()
	if got, want := len(files), 44; got != want {
		t.Fatalf("Files() count = %d, want %d", got, want)
	}

	wantKinds := map[string]int{
		"skills/":    30,
		"templates/": 12,
	}
	gotKinds := map[string]int{}
	seen := make(map[string]struct{}, len(files))
	seenIDs := make(map[string]struct{}, len(files))
	for _, asset := range files {
		if asset.ID == "" {
			t.Errorf("asset %q has an empty ID", asset.Path)
		} else if _, ok := seenIDs[asset.ID]; ok {
			t.Errorf("duplicate asset ID %q", asset.ID)
		}
		seenIDs[asset.ID] = struct{}{}
		if _, ok := seen[asset.Path]; ok {
			t.Errorf("duplicate asset path %q", asset.Path)
		}
		seen[asset.Path] = struct{}{}
		if path.IsAbs(asset.Path) || path.Clean(asset.Path) != asset.Path || strings.HasPrefix(asset.Path, "../") {
			t.Errorf("asset path is not relative and clean: %q", asset.Path)
		}
		assertSingleTrailingNewline(t, asset.Path, asset.Content)
		for prefix := range wantKinds {
			if strings.HasPrefix(asset.Path, prefix) {
				gotKinds[prefix]++
			}
		}
		if strings.HasSuffix(asset.Path, ".py") {
			if asset.Mode != ModeExecutable {
				t.Errorf("helper %q mode = %v, want executable", asset.Path, asset.Mode)
			}
		} else if asset.Mode != ModeFile {
			t.Errorf("asset %q mode = %v, want regular file", asset.Path, asset.Mode)
		}
		for _, forbidden := range []string{
			".agents/",
			".claude/",
			"AGENTS.md",
			"CLAUDE.md",
			"skills/<name>/SKILL.md",
			"${CLAUDE_PROJECT_DIR}",
			"Claude compatibility bridge",
			"{{HARNESS_" + "VERSION}}",
			"harness-" + "version",
		} {
			sharedAgentGuide := asset.Path == "README.md" || asset.Path == "INDEX.md"
			if strings.Contains(asset.Content, forbidden) && !sharedAgentGuide {
				t.Errorf("asset %q contains host-specific content %q", asset.Path, forbidden)
			}
		}
		if strings.HasPrefix(asset.Path, "templates/") {
			if strings.HasSuffix(asset.Path, ".tmpl") {
				t.Errorf("reference example retains template suffix: %q", asset.Path)
			}
			if strings.HasPrefix(asset.Content, "---\n") {
				t.Errorf("reference example starts with YAML Front Matter: %q", asset.Path)
			}
			if strings.Contains(asset.Content, "{{") {
				t.Errorf("reference example contains a template variable: %q", asset.Path)
			}
			if strings.Count(asset.Content, "\n") < 10 {
				t.Errorf("reference example is too small to demonstrate a complete document: %q", asset.Path)
			}
		}
	}

	for prefix, want := range wantKinds {
		if got := gotKinds[prefix]; got != want {
			t.Errorf("%s asset count = %d, want %d", prefix, got, want)
		}
	}
	for _, forbiddenPath := range []string{
		"skills/continue/SKILL.md",
		"skills/evo/SKILL.md",
		"templates/project/WORKGRAPH.yaml",
		"templates/workspace/INDEX.md",
		"templates/workspace/README.md",
		"workflows/RISK-WORKFLOWS.md",
	} {
		if _, ok := seen[forbiddenPath]; ok {
			t.Errorf("forbidden asset was included: %q", forbiddenPath)
		}
	}
	for _, requiredPath := range []string{
		"templates/component/component-agent-contract.md",
		"templates/project/project-context.md",
		"skills/autogo-doc-index/scripts/build_index.py",
		"skills/autogo-rally/scripts/rally.py",
		"skills/autogo-instruction-resolve/scripts/resolve_agents.py",
		"skills/autogo-harness-validate/scripts/validate_harness.py",
	} {
		if _, ok := seen[requiredPath]; !ok {
			t.Errorf("required asset is missing: %q", requiredPath)
		}
	}
	for _, asset := range files {
		if strings.HasPrefix(asset.Path, "internal/") {
			t.Errorf("shared internal asset is forbidden: %q", asset.Path)
		}
		if !strings.HasSuffix(asset.Path, ".py") {
			continue
		}
		parts := strings.Split(asset.Path, "/")
		if len(parts) < 4 || parts[0] != "skills" || parts[2] != "scripts" {
			t.Errorf("Python script is not self-contained by an owner Skill: %q", asset.Path)
			continue
		}
		ownerPath := strings.Join(parts[:2], "/") + "/SKILL.md"
		if _, ok := seen[ownerPath]; !ok {
			t.Errorf("Python script owner Skill is missing: %q", ownerPath)
			continue
		}
		var ownerContent string
		for _, candidate := range files {
			if candidate.Path == ownerPath {
				ownerContent = candidate.Content
				break
			}
		}
		if !strings.Contains(ownerContent, "{{AGENT_DIR}}/"+asset.Path) {
			t.Errorf("owner Skill %q does not reference bundled script %q", ownerPath, asset.Path)
		}
	}
}

func TestChineseMVPCatalogMetadata(t *testing.T) {
	if err := Validate(testPackRoot(t)); err != nil {
		t.Fatal(err)
	}
	if testCatalog.PackName != "core" {
		t.Fatalf("unexpected pack identity: %#v", testCatalog)
	}
	if testCatalog.Locale != DefaultLocale {
		t.Fatalf("unexpected MVP locale: %q", testCatalog.Locale)
	}
	if DefaultLocale != "zh-CN" {
		t.Fatalf("default locale = %q, want zh-CN", DefaultLocale)
	}
	for _, asset := range testCatalog.Files() {
		for _, token := range []string{"{{AUTOGO_" + "VERSION}}", "{{HARNESS_" + "VERSION}}"} {
			if strings.Contains(asset.Content, token) {
				t.Errorf("asset %q retains version token %q", asset.Path, token)
			}
		}
	}
}

func TestLoadRejectsUnavailableEnglishLocale(t *testing.T) {
	root := testPackRoot(t)
	if _, err := Load(root, "en-US"); err == nil || !strings.Contains(err.Error(), "supported: zh-CN") {
		t.Fatalf("English MVP rejection = %v", err)
	}
}

func TestLoadAcceptsChangedContentAndRejectsSymlinkedResources(t *testing.T) {
	t.Run("changed content", func(t *testing.T) {
		root := copyTestPack(t)
		path := filepath.Join(root, "locales", "zh-CN", "README.md")
		const changed = "changed without catalog checksum\n"
		if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
			t.Fatal(err)
		}
		catalog, err := Load(root, DefaultLocale)
		if err != nil {
			t.Fatalf("load changed resource: %v", err)
		}
		for _, asset := range catalog.Files() {
			if asset.ID == "README.md" && asset.Content == changed {
				return
			}
		}
		t.Fatal("changed resource content was not loaded")
	})

	t.Run("symlink", func(t *testing.T) {
		root := copyTestPack(t)
		path := filepath.Join(root, "locales", "zh-CN", "README.md")
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(testPackRoot(t), "locales", "zh-CN", "README.md"), path); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(root, DefaultLocale); err == nil || !strings.Contains(err.Error(), "symlink") {
			t.Fatalf("symlinked resource error = %v", err)
		}
	})
}

func TestResolveInstalledPackRoot(t *testing.T) {
	home := t.TempDir()
	installed := filepath.Join(home, "harness")
	copyDirectory(t, testPackRoot(t), installed)
	t.Setenv(ResourceRootEnvironment, "")
	t.Setenv(HomeEnvironment, home)
	resolved, err := ResolveRoot("")
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(installed)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != want {
		t.Fatalf("resolved root = %q, want %q", resolved, want)
	}
	if _, err := Load(resolved, "zh"); err != nil {
		t.Fatal(err)
	}
}

func TestSkillRoutingLivesOnlyInRootContract(t *testing.T) {
	const routeHeading = "## 后续路由"
	render := strings.NewReplacer(
		"{{AGENT_DIR}}", ".agent-test",
		"{{INSTRUCTIONS_FILE}}", "INSTRUCTIONS.md",
	)

	var rootContract string
	for _, block := range Blocks() {
		if block.Name == "ROOT-CONTRACT" {
			rootContract = block.Content
			break
		}
	}
	if rootContract == "" {
		t.Fatal("root contract is missing")
	}
	for _, required := range []string{
		"## 1. 项目概述与项目结构",
		"由 Agent 在首次接入项目或本节尚未填充时",
		"## 4. Fast / Standard 路由",
		"## 5. Standard 主循环与 Skill 路由",
		"Observe → Understand → Decide → Act → Verify → Reconcile → Close",
		"autogo-plan-write<br/>至少一份正式 Plan",
		"按 description 与当前事实调用所需能力",
		"autogo-deploy<br/>预检 / Human Gate / 部署后验证",
		"autogo-session-review<br/>NO_EVOLUTION 或 EVO",
		"autogo-work-journal<br/>Fast delivery",
		"autogo-work-journal<br/>Commit 前恢复上下文",
		"从最近仍然必要的 Plan Review",
		"单个 Skill 只拥有局部能力判断",
	} {
		if !strings.Contains(rootContract, required) {
			t.Errorf("root contract does not contain %q", required)
		}
	}

	skillCount := 0
	for _, asset := range Files() {
		if strings.HasPrefix(asset.Path, "skills/") && strings.HasSuffix(asset.Path, "/SKILL.md") {
			if strings.Contains(asset.Content, routeHeading) {
				t.Errorf("skill %q contains route section", asset.Path)
			}
			if strings.Contains(render.Replace(asset.Content), routeHeading) {
				t.Errorf("rendered skill %q contains route section", asset.Path)
			}
			parts := strings.Split(asset.Path, "/")
			if len(parts) != 3 {
				t.Errorf("unexpected skill path %q", asset.Path)
				continue
			}
			skillCount++
			for _, globalHeading := range []string{"## 4. Fast / Standard 路由", "## 5. Standard 主循环与 Skill 路由"} {
				if strings.Contains(asset.Content, globalHeading) {
					t.Errorf("skill %q duplicates global workflow heading %q", asset.Path, globalHeading)
				}
			}
		}
	}

	if got, want := skillCount, 25; got != want {
		t.Fatalf("skill count = %d, want %d", got, want)
	}
}

func TestProgressTracksOnlyObjectivesAndPlans(t *testing.T) {
	assets := make(map[string]string)
	for _, asset := range Files() {
		assets[asset.Path] = asset.Content
	}

	var rootContract string
	for _, block := range Blocks() {
		if block.Name == "ROOT-CONTRACT" {
			rootContract = block.Content
			break
		}
	}
	if rootContract == "" {
		t.Fatal("root contract is missing")
	}
	for _, required := range []string{
		"Fast = 明确 AND 局部 AND 可逆 AND 可验",
		"不因操作类型、目标环境或运行状态变化自动进入 Standard",
		"已在准入时确认的受控运行状态更新不是升级理由",
		"实施最小改动或行为不变部署",
		"不创建 Objective、正式 Plan 或正式 Review",
		"Fast 不创建 Objective",
		"Observe → Understand → Decide → Act → Verify → Reconcile → Close",
		"autogo-change-intake<br/>Objective / Scope",
		"autogo-plan-write<br/>至少一份正式 Plan",
		"按 description 与当前事实调用所需能力",
		"autogo-change-review",
		"Reconcile 到对应 owner",
		"autogo-deploy<br/>预检 / Human Gate / 部署后验证",
		"autogo-session-review<br/>NO_EVOLUTION 或 EVO",
		"autogo-work-journal<br/>Fast delivery",
		"autogo-work-journal<br/>Commit 前恢复上下文",
		"CREATE | UPDATE | REFERENCE | NOT_NEEDED",
		"Type | Boundary ID | Decision | Target | Reason",
		"同类型每个 Boundary 最多一个 active owner",
		"SCN-*",
		"autogo-change-close",
		"从最近仍然必要的 Plan Review",
		"立即创建至少一份 `PLAN-<编号>.md`",
		"第一条 Phase Item 执行前通过 Plan Review",
		"实现和定向验证后的 Change Review",
		"`FAIL`：定位不一致，修订对应 owner",
		"普通失败不自动回滚",
		"`Waiting` 时 Objective 保持 `正在处理`",
		"`Cancelled` 时先在 Journal 记录取消",
		"自动选择同一 Objective 的下一未完成 Plan",
		"Plan 和 `PROGRESS.md` 不写 Evidence",
	} {
		if !strings.Contains(rootContract, required) {
			t.Errorf("root lifecycle contract does not contain %q", required)
		}
	}
	for _, forbidden := range []string{
		"R0", "R1", "R2", "R3",
		"不改变公共契约、持久数据语义、依赖、运行环境、安全权限或生产状态",
		"需要正式 Plan 时",
		"需要正式 Plan?",
		"正式 Plan 存在时",
		"回写结果 / Evidence / PROGRESS.md",
		"失败立即回滚",
	} {
		if strings.Contains(rootContract, forbidden) {
			t.Errorf("root lifecycle contract retains obsolete rule %q", forbidden)
		}
	}

	assertAssetContains := func(path string, required ...string) {
		t.Helper()
		content, ok := assets[path]
		if !ok {
			t.Fatalf("required lifecycle asset is missing: %q", path)
		}
		for _, token := range required {
			if !strings.Contains(content, token) {
				t.Errorf("lifecycle asset %q does not contain %q", path, token)
			}
		}
	}

	progress := ""
	for _, seed := range Seeds() {
		if seed.Path == "PROGRESS.md" {
			progress = seed.Content
			break
		}
	}
	for _, required := range []string{
		"## 使用规则", "## 格式样例", "## Objectives", "ID: OBJ-001", "Objective: 完成示例功能", "Status: 正在处理", "Plans:",
		"- [x] [PLAN-001：完成基础实现](docs/plans/PLAN-001.md)", "- [ ] [PLAN-002：完成验证与收口](docs/plans/PLAN-002.md)",
		"`还没开始`", "`正在处理`", "`已完成`", "追加一个 Objective 区块",
	} {
		if !strings.Contains(progress, required) {
			t.Errorf("root PROGRESS.md seed does not contain %q", required)
		}
	}
	if rules, example, objectives := strings.Index(progress, "## 使用规则"), strings.Index(progress, "## 格式样例"), strings.Index(progress, "## Objectives"); !(rules < example && example < objectives) {
		t.Errorf("root PROGRESS.md sections are not ordered as rules, example, Objectives")
	}
	if objectives := strings.Index(progress, "## Objectives"); objectives < 0 || strings.TrimSpace(progress[objectives+len("## Objectives"):]) != "" {
		t.Errorf("root PROGRESS.md seed must keep the real Objectives area empty")
	}
	for _, forbidden := range []string{
		"## Plans", "| ID | Objective", "## Specs", "## Blockers", "## Evidence", "Current Spec", "Spec IDs", "AC / Evidence", "Next Action", "Human Gate",
	} {
		if strings.Contains(progress, forbidden) {
			t.Errorf("root PROGRESS.md seed contains Plan-internal detail %q", forbidden)
		}
	}
	assertAssetContains(
		"templates/documents/plan.md",
		"## 目标与范围", "## Phase 1：", "- [ ] 1.1 ", "## Phase 3：",
	)
	plan := assets["templates/documents/plan.md"]
	for _, forbidden := range []string{"## 子 Spec 与依赖", "## 执行步骤", "## 核对清单", "PLAN-ITEM", "Evidence", "恢复点", "Checkpoint", "Done When", "失败处理", "逐项回滚"} {
		if strings.Contains(plan, forbidden) {
			t.Errorf("Plan reference example contains retired execution-control content %q", forbidden)
		}
	}
	assertAssetContains(
		"templates/documents/spec.md",
		"Boundary ID：", "Owner boundary：", "Status：active", "Created by Plan：", "AC-001", "## 验收证据",
	)
	assertAssetContains("templates/documents/design.md", "Boundary ID：", "Owner boundary：", "Status：active", "Created by Plan：")
	assertAssetContains("templates/documents/review.md", "## Spec/Design decision matrix", "Type | Boundary ID | Decision | Target | Reason", "CREATE | UPDATE | REFERENCE | NOT_NEEDED")
	assertAssetContains("templates/documents/scenario.md", "# SCN-001：", "关联验收：", "## 交互能力", "显式工具约束：", "## 自动化入口", "后台状态：")
	assertAssetContains("templates/documents/journal.md", "记录类型：delivery", "路由：Standard", "Fast 使用相同公共章节", "Session Review：NO_EVOLUTION", "## 预期 Commit subject")
	assertAssetContains(
		"skills/autogo-harness-validate/scripts/validate_harness.py",
		"ROOT_WORKFLOW_MARKERS", "DOCS_WORKFLOW_MARKERS", "SKILL_WORKFLOW_MARKERS", "ROOT_RETIRED_RISK", "REFERENCE_EXAMPLE",
	)

	for _, skill := range []string{
		"autogo-harness-init",
		"autogo-change-intake",
		"autogo-work-continue",
		"autogo-investigate",
		"autogo-spec-write",
		"autogo-spec-review",
		"autogo-solution-design",
		"autogo-design-review",
		"autogo-plan-write",
		"autogo-plan-review",
		"autogo-change-implement",
		"autogo-tdd",
		"autogo-change-review",
		"autogo-env-manage",
		"autogo-e2e-run",
		"autogo-deploy",
		"autogo-session-review",
		"autogo-work-journal",
		"autogo-change-close",
	} {
		assertAssetContains("skills/"+skill+"/SKILL.md", "Progress")
	}
	assertAssetContains("skills/autogo-change-intake/SKILL.md", "Fast 也不调用本 Skill", "至少一份正式 Plan", "第一条 Phase Item")
	assertAssetContains("skills/autogo-plan-write/SKILL.md", "不能把正式 Plan 视为可选", "## Phase N：标题", "Review 通过前不执行第一条 Item")
	assertAssetContains("skills/autogo-plan-review/SKILL.md", "才允许执行第一条 Item", "实质调整后必须重新审查", "CREATE | UPDATE | REFERENCE | NOT_NEEDED", "Boundary ID", "默认使用 `UPDATE`")
	assertAssetContains("skills/autogo-spec-write/SKILL.md", "Boundary ID", "Created by Plan", "REFERENCE", "同一个 `Boundary ID` 最多一份 active Spec")
	assertAssetContains("skills/autogo-spec-review/SKILL.md", "CREATE | UPDATE | REFERENCE | NOT_NEEDED", "active/superseded", "同类型 active 唯一性")
	assertAssetContains("skills/autogo-solution-design/SKILL.md", "CREATE | UPDATE | REFERENCE | NOT_NEEDED", "Boundary ID", "Plan 不成为长期 Design owner")
	assertAssetContains("skills/autogo-design-review/SKILL.md", "CREATE | UPDATE | REFERENCE | NOT_NEEDED", "active/superseded", "同类型 active 唯一性")
	assertAssetContains("skills/autogo-change-implement/SKILL.md", "Fast 未创建 Objective、Plan、Review 或 Session Review", "Standard 的 Progress 与正式制品事实一致", "Fast 与 Standard 的 Journal")
	assertAssetContains("skills/autogo-tdd/SKILL.md", "Red/Green", "Fast 只保留测试 Evidence")
	assertAssetContains("skills/autogo-change-review/SKILL.md", "进入 Reconcile", "不因普通失败自动回滚", "standalone Review-only", "项目状态也完全只读", "SCN-*", "实际交互能力", "显式工具约束")
	assertAssetContains("skills/autogo-e2e-run/SKILL.md", "前端功能验收", "显式工具约束", "不得静默替换", "浏览器控制", "桌面 UI 控制", "同一 `SCN-*`")
	assertAssetContains("skills/autogo-work-continue/SKILL.md", "Fast 使用用户授权和轻量目标", "Standard 才读取 Progress", "Fast 不创建、恢复或要求 Objective、Plan、Review 和 Standard trace", "新的独立 Fast 请求没有因历史 Objective、Plan 或部署记录升级 Standard", "最近一次 Plan Review", "存在下一 Plan 时立即继续")
	assertAssetContains("skills/autogo-session-review/SKILL.md", "NO_EVOLUTION | OBSERVATION | CANDIDATE | PROPOSAL", "每个 Standard Commit 前")
	assertAssetContains("skills/autogo-work-journal/SKILL.md", "记录类型为 `delivery`、`handoff` 或 `cancel`", "路由：Fast | Standard", "Fast 不创建或要求 Objective、Plan、Review、Session Review 或 delivery trace", "Session Review：NO_EVOLUTION", "不回填 Commit hash")
	if strings.Contains(assets["skills/autogo-work-journal/SKILL.md"], "Fast 默认不调用") {
		t.Error("work-journal still excludes Fast")
	}
	assertAssetContains("skills/autogo-change-close/SKILL.md", "Waiting", "Cancelled", "下一未完成 Plan", "原子 Commit", "Fast 直接按根合同对账", "validate_delivery_trace.py", "--mode strict")
	assertAssetContains("skills/autogo-change-close/scripts/validate_delivery_trace.py", "DECISION_MATRIX_MISSING", "UPDATE_DIFF_MISMATCH", "ACTIVE_OWNER_DUPLICATE", "SUPERSEDED_TARGET_INVALID", "SCENARIO_LINK_MISSING", "JOURNAL_DELIVERY_MISSING", "SESSION_REVIEW_MISSING")
	assertAssetContains("skills/autogo-env-manage/SKILL.md", "Fast 从用户授权和轻量目标读取环境操作", "不因调用本 Skill 自动升级 Standard", "Fast 不创建或要求 Objective、Plan、Review 或 Standard 环境制品")
	assertAssetContains("skills/autogo-deploy/SKILL.md", "调用本 Skill 不自动进入 Standard", "Fast 从用户授权和轻量目标读取部署任务", "不改变产品定义行为", "普通失败不自动回滚", "真实状态受损")

	closeSteps := strings.SplitN(assets["skills/autogo-change-close/SKILL.md"], "## 执行步骤", 2)
	if len(closeSteps) != 2 {
		t.Fatal("change-close has no execution steps")
	}
	previous := -1
	for _, marker := range []string{"autogo-session-review", "autogo-work-journal", "--mode strict", "原子 Commit"} {
		position := strings.Index(closeSteps[1], marker)
		if position < 0 || position <= previous {
			t.Errorf("change-close marker %q is missing or out of order", marker)
		}
		previous = position
	}
	for _, marker := range []string{"`handoff`", "`cancel`", "不得继续 Journal 或 Commit"} {
		combined := assets["skills/autogo-change-close/SKILL.md"] + assets["skills/autogo-session-review/SKILL.md"] + assets["skills/autogo-work-journal/SKILL.md"]
		if !strings.Contains(combined, marker) {
			t.Errorf("Standard close replay marker is missing: %q", marker)
		}
	}
}

func TestRallyRecoveryContract(t *testing.T) {
	assets := make(map[string]string)
	for _, asset := range Files() {
		assets[asset.Path] = asset.Content
	}

	skill := assets["skills/autogo-rally/SKILL.md"]
	for _, required := range []string{
		"类型：Recovery Micro-Skill",
		"属于真实边界时不触发 Rally",
		"python3 {{AGENT_DIR}}/skills/autogo-rally/scripts/rally.py",
		"立即执行该行动",
		"不改变当前目标、风险或工作流权限",
	} {
		if !strings.Contains(skill, required) {
			t.Errorf("Rally skill does not contain %q", required)
		}
	}

	helper := assets["skills/autogo-rally/scripts/rally.py"]
	for _, required := range []string{"secrets.choice", "--category", "--prefix", "has no workflow authority"} {
		if !strings.Contains(helper, required) {
			t.Errorf("Rally helper does not contain %q", required)
		}
	}

	for _, block := range Blocks() {
		if block.Name != "ROOT-CONTRACT" {
			continue
		}
		for _, required := range []string{"Rally 只帮助 Agent 重新锚定目标", "不能掩盖 Human Gate"} {
			if !strings.Contains(block.Content, required) {
				t.Errorf("root contract does not contain Rally marker %q", required)
			}
		}
		return
	}
	t.Fatal("root contract is missing")
}

func TestLegacyManualSkillAliasesAreNotPublished(t *testing.T) {
	for _, asset := range Files() {
		for _, alias := range []string{"continue", "evo"} {
			if containsManualSkillAlias(asset.Content, alias) {
				t.Errorf("asset %q publishes retired alias %q", asset.Path, alias)
			}
		}
	}
	for _, block := range Blocks() {
		for _, alias := range []string{"continue", "evo"} {
			if containsManualSkillAlias(block.Content, alias) {
				t.Errorf("block %q publishes retired alias %q", block.Name, alias)
			}
		}
	}
}

func TestSkillNamesFollowAgentSkillsSpecification(t *testing.T) {
	render := strings.NewReplacer(
		"{{AGENT_DIR}}", ".agent-test",
		"{{INSTRUCTIONS_FILE}}", "INSTRUCTIONS.md",
	)
	legacyNames := make([]string, 0, 25)
	for _, asset := range Files() {
		if !strings.HasPrefix(asset.Path, "skills/") || !strings.HasSuffix(asset.Path, "/SKILL.md") {
			continue
		}
		parts := strings.Split(asset.Path, "/")
		if len(parts) != 3 {
			t.Errorf("unexpected skill path %q", asset.Path)
			continue
		}
		skillName := parts[1]
		if !strings.HasPrefix(skillName, "autogo-") {
			t.Errorf("skill directory %q lacks autogo namespace", skillName)
			continue
		}
		if !validAgentSkillName(skillName) {
			t.Errorf("skill directory %q violates Agent Skills naming rules", skillName)
		}
		if asset.ID != asset.Path {
			t.Errorf("skill %q ID = %q, want path", skillName, asset.ID)
		}
		if !strings.Contains(asset.Content, "\nname: "+skillName+"\n") {
			t.Errorf("skill %q front matter name does not match its directory", skillName)
		}
		frontMatterParts := strings.SplitN(asset.Content, "---\n", 3)
		if len(frontMatterParts) != 3 {
			t.Errorf("skill %q has invalid front matter delimiters", skillName)
		} else {
			keys := make(map[string]struct{})
			values := make(map[string]string)
			for _, line := range strings.Split(strings.TrimSpace(frontMatterParts[1]), "\n") {
				key, value, ok := strings.Cut(line, ":")
				if !ok {
					t.Errorf("skill %q has invalid front matter line %q", skillName, line)
					continue
				}
				key = strings.TrimSpace(key)
				keys[key] = struct{}{}
				values[key] = strings.Trim(strings.TrimSpace(value), "\"'")
			}
			if _, ok := keys["name"]; !ok {
				t.Errorf("skill %q front matter has no name", skillName)
			}
			if _, ok := keys["description"]; !ok {
				t.Errorf("skill %q front matter has no description", skillName)
			} else if !strings.Contains(values["description"], "时使用") && !strings.Contains(values["description"], "前使用") && !strings.Contains(values["description"], "后使用") {
				t.Errorf("skill %q description does not state when to use the Skill", skillName)
			}
			if len(keys) != 2 {
				t.Errorf("skill %q front matter keys = %v, want only name and description", skillName, keys)
			}
		}
		if strings.Contains(asset.Content, "\n## 触发条件\n") {
			t.Errorf("skill %q keeps usage conditions in the post-trigger body", skillName)
		}
		legacyNames = append(legacyNames, strings.TrimPrefix(skillName, "autogo-"))
	}
	if got, want := len(legacyNames), 25; got != want {
		t.Fatalf("skill count = %d, want %d", got, want)
	}

	for _, asset := range Files() {
		for _, candidate := range []string{asset.ID, asset.Path, asset.Content, render.Replace(asset.Content)} {
			for _, legacyName := range legacyNames {
				normalizedCandidate := strings.ReplaceAll(candidate, legacyName+".py", "")
				if containsBareSkillName(normalizedCandidate, legacyName) {
					t.Errorf("asset %q contains bare legacy skill reference %q", asset.Path, legacyName)
				}
			}
		}
	}
	for _, block := range Blocks() {
		for _, candidate := range []string{block.Content, render.Replace(block.Content)} {
			for _, legacyName := range legacyNames {
				if containsBareSkillName(candidate, legacyName) {
					t.Errorf("block %q contains bare legacy skill reference %q", block.Name, legacyName)
				}
			}
		}
	}
}

func TestBlockCatalog(t *testing.T) {
	blocks := Blocks()
	if got, want := len(blocks), 3; got != want {
		t.Fatalf("Blocks() count = %d, want %d", got, want)
	}

	want := map[string]string{
		"{{INSTRUCTIONS_FILE}}":      "ROOT-CONTRACT",
		"docs/{{INSTRUCTIONS_FILE}}": "DOCS-CONTRACT",
		"docs/README.md":             "DOCS-README",
	}
	seenIDs := make(map[string]struct{}, len(blocks))
	for _, block := range blocks {
		if block.ID == "" {
			t.Errorf("block %q has an empty ID", block.Name)
		} else if _, ok := seenIDs[block.ID]; ok {
			t.Errorf("duplicate block ID %q", block.ID)
		}
		seenIDs[block.ID] = struct{}{}
		if got, ok := want[block.Path]; !ok || got != block.Name {
			t.Errorf("unexpected block target/name: %q %q", block.Path, block.Name)
		}
		assertSingleTrailingNewline(t, block.Path+"#"+block.Name, block.Content)
		if block.Name == "DOCS-README" && strings.Contains(block.Content, "{{") {
			t.Errorf("docs README block must be agent-neutral, got tokenized content")
		}
		if strings.Contains(block.Content, "Claude compatibility bridge") {
			t.Errorf("legacy Claude bridge content remains in block %q", block.Name)
		}
	}
}

func TestProjectSeedCatalog(t *testing.T) {
	seeds := Seeds()
	if got, want := len(seeds), 21; got != want {
		t.Fatalf("Seeds() count = %d, want %d", got, want)
	}

	want := make(map[string]struct{}, 21)
	want["PROGRESS.md"] = struct{}{}
	for _, workspace := range []string{
		"architecture",
		"bugs",
		"decisions",
		"harness/evolution",
		"journal",
		"operations",
		"plans",
		"reviews",
		"scenarios",
		"specs",
	} {
		for _, filename := range []string{"README.md", "INDEX.md"} {
			want[path.Join("docs", workspace, filename)] = struct{}{}
		}
	}
	seen := make(map[string]struct{}, len(seeds))
	for _, seed := range seeds {
		if _, ok := want[seed.Path]; !ok {
			t.Errorf("unexpected project seed path %q", seed.Path)
		}
		if _, duplicate := seen[seed.Path]; duplicate {
			t.Errorf("duplicate project seed path %q", seed.Path)
		}
		seen[seed.Path] = struct{}{}
		if seed.Mode != ModeFile {
			t.Errorf("project seed %q mode = %v, want regular file", seed.Path, seed.Mode)
		}
		assertSingleTrailingNewline(t, seed.Path, seed.Content)
	}
	for required := range want {
		if _, ok := seen[required]; !ok {
			t.Errorf("missing project seed %q", required)
		}
	}
}

func TestSourceDoesNotContainLegacyBacktickMarker(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve resources test source path")
	}
	legacyMarker := "{{AUTO" + "GO_RAW_BACKTICK}}"
	err := filepath.Walk(filepath.Dir(filename), func(filename string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || filepath.Ext(filename) != ".go" {
			return nil
		}
		content, err := os.ReadFile(filename)
		if err != nil {
			return err
		}
		if strings.Contains(string(content), legacyMarker) {
			t.Errorf("Go source %q contains legacy backtick marker", filename)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan resource Go sources: %v", err)
	}
}

func TestHarnessBodiesAreNotGoPackages(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve resources test source path")
	}
	resourceCodeRoot := filepath.Dir(filename)
	for _, directory := range []string{"blocks", "guides", "helpers", "skills", "templates", "workflows"} {
		path := filepath.Join(resourceCodeRoot, directory)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("Harness material Go package still exists at %s: %v", path, err)
		}
	}
}

func TestExternalCatalogContentHasNoSourceEscapes(t *testing.T) {
	encodedBacktick := "\\" + "u0060"
	legacyMarker := "{{AUTO" + "GO_RAW_BACKTICK}}"
	render := strings.NewReplacer(
		"{{AGENT_DIR}}", ".agent-test",
		"{{INSTRUCTIONS_FILE}}", "INSTRUCTIONS.md",
	)
	assertDecoded := func(name, content string) {
		t.Helper()
		for _, forbidden := range []string{encodedBacktick, legacyMarker} {
			if strings.Contains(content, forbidden) {
				t.Errorf("%s exposes source-only backtick encoding %q", name, forbidden)
			}
			if candidate := render.Replace(content); strings.Contains(candidate, forbidden) {
				t.Errorf("rendered installation candidate %s contains %q", name, forbidden)
			}
		}
	}

	seenBacktick := false
	for _, asset := range Files() {
		assertDecoded("asset "+asset.Path, asset.Content)
		seenBacktick = seenBacktick || strings.Contains(asset.Content, "`")
	}
	for _, block := range Blocks() {
		assertDecoded("block "+block.Name, block.Content)
		seenBacktick = seenBacktick || strings.Contains(block.Content, "`")
	}
	for _, seed := range Seeds() {
		assertDecoded("seed "+seed.Path, seed.Content)
		seenBacktick = seenBacktick || strings.Contains(seed.Content, "`")
	}
	if !seenBacktick {
		t.Fatal("catalog contains no restored Markdown backticks")
	}
}

func TestCatalogAccessorsReturnCopies(t *testing.T) {
	files := Files()
	files[0].Path = "changed"
	if Files()[0].Path == "changed" {
		t.Fatal("Files() exposes mutable catalog slice")
	}

	blocks := Blocks()
	blocks[0].Path = "changed"
	if Blocks()[0].Path == "changed" {
		t.Fatal("Blocks() exposes mutable catalog slice")
	}

	seeds := Seeds()
	seeds[0].Path = "changed"
	if Seeds()[0].Path == "changed" {
		t.Fatal("Seeds() exposes mutable catalog slice")
	}
}

func TestEmbeddedPythonHelpersCompileAfterRendering(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is unavailable")
	}

	render := strings.NewReplacer(
		"{{AGENT_DIR}}", ".agent-test",
		"{{INSTRUCTIONS_FILE}}", "INSTRUCTIONS.md",
	)
	for _, asset := range Files() {
		if !strings.HasSuffix(asset.Path, ".py") {
			continue
		}
		name := filepath.Base(asset.Path)
		filename := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(filename, []byte(render.Replace(asset.Content)), asset.Mode); err != nil {
			t.Fatalf("write rendered helper %s: %v", asset.Path, err)
		}
		command := exec.Command(python, "-m", "py_compile", filename)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("compile rendered helper %s: %v\n%s", asset.Path, err, output)
		}
	}
}

func TestRallyHelperBehavior(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is unavailable")
	}

	var helper Asset
	for _, asset := range Files() {
		if asset.Path == "skills/autogo-rally/scripts/rally.py" {
			helper = asset
			break
		}
	}
	if helper.Path == "" {
		t.Fatal("Rally helper is missing")
	}

	filename := filepath.Join(t.TempDir(), "rally.py")
	if err := os.WriteFile(filename, []byte(helper.Content), helper.Mode); err != nil {
		t.Fatal(err)
	}
	probe := `
import runpy
import subprocess
import sys

path = sys.argv[1]
namespace = runpy.run_path(path)
messages = namespace["MESSAGES"]
prefix = "RALLY: "

for category, expected in messages.items():
    result = subprocess.run(
        [sys.executable, path, "--category", category, "--prefix", prefix],
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    output = result.stdout.rstrip("\n")
    assert output.startswith(prefix), output
    assert output[len(prefix):] in expected, (category, output)

default = subprocess.run([sys.executable, path], capture_output=True, text=True)
assert default.returncode == 0, default.stderr
assert default.stdout.rstrip("\n") in {
    message for category_messages in messages.values() for message in category_messages
}

invalid = subprocess.run(
    [sys.executable, path, "--category", "invalid"],
    capture_output=True,
    text=True,
)
assert invalid.returncode != 0
`
	command := exec.Command(python, "-c", probe, filename)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("Rally helper behavior: %v\n%s", err, output)
	}
}

func assertSingleTrailingNewline(t *testing.T, name, content string) {
	t.Helper()
	if !strings.HasSuffix(content, "\n") || strings.HasSuffix(content, "\n\n") {
		t.Errorf("%s must end with exactly one newline", name)
	}
}

func validAgentSkillName(name string) bool {
	if len(name) == 0 || len(name) > 64 || name[0] == '-' || name[len(name)-1] == '-' || strings.Contains(name, "--") {
		return false
	}
	for _, character := range []byte(name) {
		if character != '-' && (character < 'a' || character > 'z') && (character < '0' || character > '9') {
			return false
		}
	}
	return true
}

func containsBareSkillName(content, skillName string) bool {
	for offset := 0; offset <= len(content)-len(skillName); {
		index := strings.Index(content[offset:], skillName)
		if index < 0 {
			return false
		}
		index += offset
		before := index == 0 || !skillNameCharacter(content[index-1])
		afterIndex := index + len(skillName)
		after := afterIndex == len(content) || !skillNameCharacter(content[afterIndex])
		if before && after {
			return true
		}
		offset = index + len(skillName)
	}
	return false
}

func skillNameCharacter(character byte) bool {
	return character == '-' || character >= 'a' && character <= 'z' || character >= '0' && character <= '9'
}

func containsManualSkillAlias(content, alias string) bool {
	needle := "/" + alias
	for offset := 0; offset <= len(content)-len(needle); {
		index := strings.Index(content[offset:], needle)
		if index < 0 {
			return false
		}
		index += offset
		after := index + len(needle)
		if after == len(content) || !skillNameCharacter(content[after]) {
			return true
		}
		offset = after
	}
	return false
}

func testPackRoot(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve resources test source path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(filename), "..", "..", "harness"))
}

func copyTestPack(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "pack")
	copyDirectory(t, testPackRoot(t), root)
	return root
}

func copyDirectory(t *testing.T, source, target string) {
	t.Helper()
	err := filepath.Walk(source, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, relative)
		if info.IsDir() {
			return os.MkdirAll(destination, info.Mode().Perm())
		}
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		defer input.Close()
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			return err
		}
		output, err := os.OpenFile(destination, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode().Perm())
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(output, input)
		closeErr := output.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if err != nil {
		t.Fatal(err)
	}
}
