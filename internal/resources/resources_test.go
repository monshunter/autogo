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
	if got, want := len(files), 43; got != want {
		t.Fatalf("Files() count = %d, want %d", got, want)
	}

	wantKinds := map[string]int{
		"skills/":    20,
		"templates/": 16,
		"workflows/": 1,
		"internal/":  4,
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
			if strings.Contains(asset.Content, forbidden) {
				t.Errorf("asset %q contains host-specific content %q", asset.Path, forbidden)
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
	} {
		if _, ok := seen[forbiddenPath]; ok {
			t.Errorf("legacy alias was included: %q", forbiddenPath)
		}
	}
	for _, requiredPath := range []string{
		"templates/component/{{INSTRUCTIONS_FILE}}.tmpl",
		"templates/project/{{INSTRUCTIONS_FILE}}.project-context.md.tmpl",
		"internal/build_index.py",
		"internal/resolve_agents.py",
		"internal/validate_harness.py",
	} {
		if _, ok := seen[requiredPath]; !ok {
			t.Errorf("required asset is missing: %q", requiredPath)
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
	if !validSHA256(testCatalog.Digest) {
		t.Fatalf("invalid catalog digest: %q", testCatalog.Digest)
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

func TestLoadRejectsCorruptAndSymlinkedResources(t *testing.T) {
	t.Run("checksum mismatch", func(t *testing.T) {
		root := copyTestPack(t)
		path := filepath.Join(root, "locales", "zh-CN", "README.md")
		if err := os.WriteFile(path, []byte("corrupt\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(root, DefaultLocale); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
			t.Fatalf("corrupt resource error = %v", err)
		}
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
		"## 1. 项目概述 & 项目结构",
		"由 LLM 在首次接入项目或本节尚未填充时",
		"```mermaid",
	} {
		if !strings.Contains(rootContract, required) {
			t.Errorf("root contract does not contain %q", required)
		}
	}

	skillNames := make([]string, 0, 20)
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
			skillNames = append(skillNames, parts[1])
		}
	}

	if got, want := len(skillNames), 20; got != want {
		t.Fatalf("skill count = %d, want %d", got, want)
	}
	for _, skillName := range skillNames {
		if !strings.Contains(rootContract, skillName) {
			t.Errorf("root contract skill graph does not cover %q", skillName)
		}
	}
}

func TestProgressDrivenPlanSpecLifecycleContract(t *testing.T) {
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
		"Objective → Plan → Spec",
		"Plan 管理 Spec 的统一生命周期",
		"每轮工作固定执行",
		"U[用户目标] --> PG[读取或初始化 PROGRESS.md]",
		"当前 Spec 关闭后汇总父 Plan",
		"文档的 draft/review/approved/superseded 表示制品生命周期",
		"仍有 ready Spec?",
	} {
		if !strings.Contains(rootContract, required) {
			t.Errorf("root lifecycle contract does not contain %q", required)
		}
	}
	for _, forbidden := range []string{
		"Objective/Workstream/Change",
		"仅跨阶段、跨会话或需要全局视图时维护根",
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

	assertAssetContains(
		"templates/project/PROGRESS.md.tmpl",
		"- Objective:", "- Plan:", "- Spec:",
		"## Objectives, Plans, and Child Specs", "## Plan / Spec Registry", "Plan Artifact", "Spec Artifact",
	)
	assertAssetContains(
		"templates/documents/plan.md.tmpl",
		"managed_specs:", "## 子 Spec 与依赖", "Child Spec / Acceptance", "## Checklist",
	)
	assertAssetContains(
		"templates/documents/spec.md.tmpl",
		"parent_plan:", "AC-001", "## 验收 Evidence",
	)
	assertAssetContains(
		"templates/project/WORKGRAPH.yaml.tmpl",
		"kind: plan", "parent: OBJ-001", "kind: spec", "parent: PLAN-001",
	)
	assertAssetContains(
		"internal/validate_harness.py",
		"LIFECYCLE_SKILLS", "ROOT_LIFECYCLE", "LIFECYCLE_TEMPLATE", "SKILL_LIFECYCLE",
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
		"autogo-change-close",
	} {
		assertAssetContains("skills/"+skill+"/SKILL.md", "Progress")
	}
	assertAssetContains("skills/autogo-plan-write/SKILL.md", "managed_specs", "Child Spec / Acceptance ID")
	assertAssetContains("skills/autogo-change-implement/SKILL.md", "验证成功后才勾选")
	assertAssetContains("skills/autogo-tdd/SKILL.md", "Red/Green", "才勾选对应 Plan Item/Spec AC")
	assertAssetContains("skills/autogo-change-close/SKILL.md", "将依赖已满足的 queued Spec 转为 ready")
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
	legacyNames := make([]string, 0, 20)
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
			for _, line := range strings.Split(strings.TrimSpace(frontMatterParts[1]), "\n") {
				key, _, ok := strings.Cut(line, ":")
				if !ok {
					t.Errorf("skill %q has invalid front matter line %q", skillName, line)
					continue
				}
				keys[strings.TrimSpace(key)] = struct{}{}
			}
			if _, ok := keys["name"]; !ok {
				t.Errorf("skill %q front matter has no name", skillName)
			}
			if _, ok := keys["description"]; !ok {
				t.Errorf("skill %q front matter has no description", skillName)
			}
			if len(keys) != 2 {
				t.Errorf("skill %q front matter keys = %v, want only name and description", skillName, keys)
			}
		}
		legacyNames = append(legacyNames, strings.TrimPrefix(skillName, "autogo-"))
	}
	if got, want := len(legacyNames), 20; got != want {
		t.Fatalf("skill count = %d, want %d", got, want)
	}

	for _, asset := range Files() {
		for _, candidate := range []string{asset.ID, asset.Path, asset.Content, render.Replace(asset.Content)} {
			for _, legacyName := range legacyNames {
				if containsBareSkillName(candidate, legacyName) {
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

func TestDocsWorkspaceSeedCatalog(t *testing.T) {
	seeds := Seeds()
	if got, want := len(seeds), 20; got != want {
		t.Fatalf("Seeds() count = %d, want %d", got, want)
	}

	want := make(map[string]struct{}, 20)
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
