REPO_DIR := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
BINARY := autogo
AUTOGO_HOME ?= $(HOME)/.autogo
GO_INSTALL_BIN := $(shell gobin="$$(go env GOBIN)"; if test -n "$$gobin"; then printf '%s\n' "$$gobin"; else gopath="$$(go env GOPATH)"; printf '%s\n' "$${gopath%%:*}/bin"; fi)
BINDIR ?= $(GO_INSTALL_BIN)
PACK_SOURCE := $(REPO_DIR)/harness
HARNESS_DIR := $(AUTOGO_HOME)/harness
BUILD_DIR := $(REPO_DIR)/bin
DIST_DIR := $(REPO_DIR)/dist
TEMP_DIR := $(REPO_DIR)/temp
ACCEPTANCE_HOME := $(TEMP_DIR)/autogo-home
ACCEPTANCE_BIN := $(TEMP_DIR)/go-bin
ACCEPTANCE_PATH := PATH="$(ACCEPTANCE_BIN):$$PATH" AUTOGO_HOME="$(ACCEPTANCE_HOME)"
DOC_WORKSPACES := architecture bugs decisions harness/evolution journal operations plans reviews scenarios specs

.PHONY: build cross-build install resource-check format-check test race vet acceptance clean-build clean-temp prepare-temp

build:
	mkdir -p "$(BUILD_DIR)"
	go build -o "$(BUILD_DIR)/$(BINARY)" ./cmd/autogo

cross-build:
	mkdir -p "$(DIST_DIR)"
	GOOS=linux GOARCH=amd64 go build -o "$(DIST_DIR)/autogo-linux-amd64" ./cmd/autogo
	GOOS=linux GOARCH=arm64 go build -o "$(DIST_DIR)/autogo-linux-arm64" ./cmd/autogo
	GOOS=darwin GOARCH=amd64 go build -o "$(DIST_DIR)/autogo-darwin-amd64" ./cmd/autogo
	GOOS=darwin GOARCH=arm64 go build -o "$(DIST_DIR)/autogo-darwin-arm64" ./cmd/autogo

install: resource-check
	@if test -z "$(AUTOGO_HOME)" || test "$(AUTOGO_HOME)" = "/"; then printf 'ERROR: unsafe AUTOGO_HOME: %s\n' "$(AUTOGO_HOME)" >&2; exit 1; fi
	@if test -z "$(HARNESS_DIR)" || test "$(HARNESS_DIR)" = "/"; then printf 'ERROR: unsafe HARNESS_DIR: %s\n' "$(HARNESS_DIR)" >&2; exit 1; fi
	@if test -z "$(BINDIR)" || test "$(BINDIR)" = "/"; then printf 'ERROR: unsafe BINDIR: %s\n' "$(BINDIR)" >&2; exit 1; fi
	@mkdir -p "$(BINDIR)" "$(AUTOGO_HOME)"
	@set -eu; \
		binary_stage="$(BINDIR)/.$(BINARY).tmp"; \
		harness_stage="$$(mktemp -d "$(AUTOGO_HOME)/.harness.XXXXXX")"; \
		trap 'rm -rf "$$harness_stage" "$$binary_stage"' EXIT HUP INT TERM; \
		go build -o "$$binary_stage" ./cmd/autogo; \
		cp -R "$(PACK_SOURCE)/." "$$harness_stage/"; \
		if test "$(BINDIR)" != "$(AUTOGO_HOME)/bin"; then \
			rm -f "$(AUTOGO_HOME)/bin/$(BINARY)" "$(AUTOGO_HOME)/bin/.$(BINARY).tmp"; \
			rmdir "$(AUTOGO_HOME)/bin" 2>/dev/null || true; \
		fi; \
		rm -rf "$(AUTOGO_HOME)/packs"; \
		rm -rf "$(HARNESS_DIR)"; \
		mv "$$harness_stage" "$(HARNESS_DIR)"; \
		mv "$$binary_stage" "$(BINDIR)/$(BINARY)"; \
		trap - EXIT HUP INT TERM
	@printf 'AutoGo installed successfully\n  binary: %s\n  harness: %s\n' "$(BINDIR)/$(BINARY)" "$(HARNESS_DIR)"

resource-check:
	@log="$$(mktemp)"; \
		trap 'rm -f "$$log"' EXIT HUP INT TERM; \
		if ! go test -count=1 ./internal/resources >"$$log" 2>&1; then cat "$$log"; exit 1; fi

format-check:
	test -z "$$(gofmt -l ./cmd ./internal)"

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

prepare-temp:
	mkdir -p "$(TEMP_DIR)"

acceptance: prepare-temp
	cd "$(TEMP_DIR)" && rm -rf autogo-home go-bin codex-project claude-project coexist-project dry-run-project invalid-project gocache gomodcache tmp install-output.txt
	mkdir -p "$(ACCEPTANCE_HOME)/bin" "$(ACCEPTANCE_HOME)/packs/core/retired-layout"
	touch "$(ACCEPTANCE_HOME)/bin/autogo" "$(ACCEPTANCE_HOME)/packs/core/retired-layout/pack.json"
	@$(MAKE) install AUTOGO_HOME="$(ACCEPTANCE_HOME)" BINDIR="$(ACCEPTANCE_BIN)" >"$(TEMP_DIR)/install-output.txt"
	@grep -qx 'AutoGo installed successfully' "$(TEMP_DIR)/install-output.txt"
	@grep -qx '  binary: $(ACCEPTANCE_BIN)/autogo' "$(TEMP_DIR)/install-output.txt"
	@grep -qx '  harness: $(ACCEPTANCE_HOME)/harness' "$(TEMP_DIR)/install-output.txt"
	@test "$$(wc -l < "$(TEMP_DIR)/install-output.txt" | tr -d ' ')" = 3
	touch "$(ACCEPTANCE_HOME)/harness/stale-resource"
	$(MAKE) install AUTOGO_HOME="$(ACCEPTANCE_HOME)" BINDIR="$(ACCEPTANCE_BIN)"
	cd "$(TEMP_DIR)" && test -x go-bin/autogo
	cd "$(TEMP_DIR)" && test -f autogo-home/harness/pack.json
	cd "$(TEMP_DIR)" && ! grep -q '"version":' autogo-home/harness/pack.json
	cd "$(TEMP_DIR)" && test ! -e autogo-home/harness/stale-resource
	cd "$(TEMP_DIR)" && test ! -e autogo-home/bin && test ! -e autogo-home/packs
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo --version
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo --lang zh-CN --install --target codex-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --agent claude-code claude-project
	cd "$(TEMP_DIR)" && test -f codex-project/AGENTS.md && test -f codex-project/docs/AGENTS.md
	cd "$(TEMP_DIR)" && test -f claude-project/CLAUDE.md && test -f claude-project/docs/CLAUDE.md
	cd "$(TEMP_DIR)" && for workspace in $(DOC_WORKSPACES); do test -f "codex-project/docs/$$workspace/README.md" && test -f "codex-project/docs/$$workspace/INDEX.md"; done
	cd "$(TEMP_DIR)" && for workspace in $(DOC_WORKSPACES); do test -f "claude-project/docs/$$workspace/README.md" && test -f "claude-project/docs/$$workspace/INDEX.md"; done
	cd "$(TEMP_DIR)" && test "$$(find codex-project/docs -mindepth 2 -type f \( -name README.md -o -name INDEX.md \) | wc -l | tr -d ' ')" = 20
	cd "$(TEMP_DIR)" && test "$$(find claude-project/docs -mindepth 2 -type f \( -name README.md -o -name INDEX.md \) | wc -l | tr -d ' ')" = 20
	cd "$(TEMP_DIR)" && test -f codex-project/PROGRESS.md && test -f claude-project/PROGRESS.md
	cd "$(TEMP_DIR)" && grep -q '^## 使用规则$$' codex-project/PROGRESS.md && grep -q '^## 格式样例$$' codex-project/PROGRESS.md && grep -q '^## Objectives$$' claude-project/PROGRESS.md && grep -q '^- \[x\] \[PLAN-001：完成基础实现\]' codex-project/PROGRESS.md && grep -q '^- \[ \] \[PLAN-002：完成验证与收口\]' codex-project/PROGRESS.md
	cd "$(TEMP_DIR)" && test "$$(grep -n '^## 使用规则$$' codex-project/PROGRESS.md | cut -d: -f1)" -lt "$$(grep -n '^## 格式样例$$' codex-project/PROGRESS.md | cut -d: -f1)" && test "$$(grep -n '^## 格式样例$$' codex-project/PROGRESS.md | cut -d: -f1)" -lt "$$(grep -n '^## Objectives$$' codex-project/PROGRESS.md | cut -d: -f1)"
	cd "$(TEMP_DIR)" && ! grep -E -q '^## (Plans|Specs|Blockers|Evidence)|^\| ID \| Objective|Current Spec|Next Action|Human Gate' codex-project/PROGRESS.md && ! grep -E -q '^## (Plans|Specs|Blockers|Evidence)|^\| ID \| Objective|Current Spec|Next Action|Human Gate' claude-project/PROGRESS.md
	cd "$(TEMP_DIR)" && test ! -e codex-project/WORKGRAPH.yaml && test ! -e codex-project/docs/specs/SPEC-001.md
	cd "$(TEMP_DIR)" && test ! -e codex-project/.claude && test ! -e claude-project/.agents
	cd "$(TEMP_DIR)" && test -f codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && test -f claude-project/.autogo/manifests/claude-code.json
	cd "$(TEMP_DIR)" && grep -q '"schema_version": 2' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && grep -q '"harness_pack": "core"' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && ! grep -q '"harness_[v]ersion":' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && grep -q '"locale": "zh-CN"' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && ! grep -q '"catalog_digest":' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && test "$$(find codex-project/.agents/skills -type f -name SKILL.md | wc -l | tr -d ' ')" = 25
	cd "$(TEMP_DIR)" && test "$$(find claude-project/.claude/skills -type f -name SKILL.md | wc -l | tr -d ' ')" = 25
	cd "$(TEMP_DIR)" && test "$$(find codex-project/.agents -type f | wc -l | tr -d ' ')" = 30
	cd "$(TEMP_DIR)" && test "$$(find claude-project/.claude -type f | wc -l | tr -d ' ')" = 30
	cd "$(TEMP_DIR)" && test "$$(find codex-project/.agents -mindepth 1 -maxdepth 1 | wc -l | tr -d ' ')" = 1 && test -d codex-project/.agents/skills
	cd "$(TEMP_DIR)" && test "$$(find claude-project/.claude -mindepth 1 -maxdepth 1 | wc -l | tr -d ' ')" = 1 && test -d claude-project/.claude/skills
	cd "$(TEMP_DIR)" && test ! -e codex-project/.agents/internal && test ! -e claude-project/.claude/internal
	cd "$(TEMP_DIR)" && test -f codex-project/.autogo/README.md && test -f codex-project/.autogo/INDEX.md
	cd "$(TEMP_DIR)" && test -f claude-project/.autogo/README.md && test -f claude-project/.autogo/INDEX.md
	cd "$(TEMP_DIR)" && test ! -e codex-project/.autogo/templates/project/PROGRESS.md && test ! -e codex-project/.autogo/templates/project/WORKGRAPH.yaml && test ! -e codex-project/.autogo/templates/workspace && test ! -e codex-project/.autogo/workflows
	cd "$(TEMP_DIR)" && test ! -e claude-project/.autogo/templates/project/PROGRESS.md && test ! -e claude-project/.autogo/templates/project/WORKGRAPH.yaml && test ! -e claude-project/.autogo/templates/workspace && test ! -e claude-project/.autogo/workflows
	cd "$(TEMP_DIR)" && test ! -e codex-project/.autogo/backups && test ! -e claude-project/.autogo/backups
	cd "$(TEMP_DIR)" && test "$$(find codex-project/.agents -type f -name '*.py' | wc -l | tr -d ' ')" = 5 && test "$$(find claude-project/.claude -type f -name '*.py' | wc -l | tr -d ' ')" = 5
	cd "$(TEMP_DIR)" && test -x codex-project/.agents/skills/autogo-rally/scripts/rally.py && test -x claude-project/.claude/skills/autogo-rally/scripts/rally.py
	cd "$(TEMP_DIR)" && test -x codex-project/.agents/skills/autogo-change-close/scripts/validate_delivery_trace.py && test -x claude-project/.claude/skills/autogo-change-close/scripts/validate_delivery_trace.py
	cd "$(TEMP_DIR)" && if command -v python3 >/dev/null 2>&1; then codex_output="$$(python3 codex-project/.agents/skills/autogo-rally/scripts/rally.py --category engineering --prefix 'RALLY: ')"; claude_output="$$(python3 claude-project/.claude/skills/autogo-rally/scripts/rally.py --category calm --prefix 'RALLY: ')"; case "$$codex_output" in 'RALLY: '*) ;; *) exit 1 ;; esac; case "$$claude_output" in 'RALLY: '*) ;; *) exit 1 ;; esac; fi
	cd "$(TEMP_DIR)" && test ! -e codex-project/.agents/VERSION && test ! -e claude-project/.claude/VERSION
	cd "$(TEMP_DIR)" && grep -q 'Fast = 明确 AND 局部 AND 可逆 AND 可验' codex-project/AGENTS.md && grep -q 'Fast = 明确 AND 局部 AND 可逆 AND 可验' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && grep -q '不因操作类型、目标环境或运行状态变化自动进入 Standard' codex-project/AGENTS.md && grep -q '已在准入时确认的受控运行状态更新不是升级理由' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && grep -q '实施最小改动或行为不变部署' codex-project/AGENTS.md && grep -q '实施最小改动或行为不变部署' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && grep -q 'Observe → Understand → Decide → Act → Verify → Reconcile → Close' codex-project/AGENTS.md && grep -q 'Observe → Understand → Decide → Act → Verify → Reconcile → Close' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && grep -q 'autogo-plan-write<br/>至少一份正式 Plan' codex-project/AGENTS.md && grep -q 'autogo-deploy<br/>预检 / Human Gate / 部署后验证' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && grep -q 'autogo-session-review<br/>NO_EVOLUTION 或 EVO' codex-project/AGENTS.md && grep -q 'autogo-work-journal<br/>Commit 前恢复上下文' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && grep -q 'autogo-work-journal<br/>Fast delivery' codex-project/AGENTS.md && grep -q 'Fast 在 Commit 前直接调用 `autogo-work-journal`' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && grep -q '不创建 Objective、正式 Plan 或正式 Review' codex-project/AGENTS.md && grep -q '第一条 Phase Item 执行前通过 Plan Review' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && grep -q '实现和定向验证后的 Change Review' codex-project/AGENTS.md && grep -q '普通失败不自动回滚' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && grep -q '`Waiting` 时 Objective 保持 `正在处理`' codex-project/AGENTS.md && grep -q '`Cancelled` 时先在 Journal 记录取消' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && ! grep -R -E -q '(^|[^[:alnum:]_])R[0-3]([^[:alnum:]_]|$$)' codex-project/AGENTS.md codex-project/.agents/skills claude-project/CLAUDE.md claude-project/.claude/skills
	cd "$(TEMP_DIR)" && grep -q '^## Phase 1：' codex-project/.autogo/templates/documents/plan.md && grep -q '^- \[ \] 1.1 ' claude-project/.autogo/templates/documents/plan.md
	cd "$(TEMP_DIR)" && ! grep -E -q 'PLAN-ITEM|Evidence|恢复点|Checkpoint|Done When|失败处理|逐项回滚' codex-project/.autogo/templates/documents/plan.md && ! grep -E -q 'PLAN-ITEM|Evidence|恢复点|Checkpoint|Done When|失败处理|逐项回滚' claude-project/.autogo/templates/documents/plan.md
	cd "$(TEMP_DIR)" && grep -q '^Boundary ID：' codex-project/.autogo/templates/documents/spec.md && grep -q '^Created by Plan：' claude-project/.autogo/templates/documents/spec.md
	cd "$(TEMP_DIR)" && test -z "$$(find codex-project/.autogo/templates claude-project/.autogo/templates -type f -name '*.tmpl' -print -quit)"
	cd "$(TEMP_DIR)" && ! grep -R -E -q '\{\{[^{}]+\}\}' codex-project/.autogo/templates claude-project/.autogo/templates
	cd "$(TEMP_DIR)" && ! grep -R -l '^---$$' codex-project/.autogo/templates claude-project/.autogo/templates
	cd "$(TEMP_DIR)" && grep -q '才勾选对应 Phase Item' codex-project/.agents/skills/autogo-tdd/SKILL.md && grep -q '才勾选对应 Phase Item' claude-project/.claude/skills/autogo-tdd/SKILL.md
	cd "$(TEMP_DIR)" && grep -q '勾选为 `\[x\]`' codex-project/.agents/skills/autogo-change-close/SKILL.md && grep -q '勾选为 `\[x\]`' claude-project/.claude/skills/autogo-change-close/SKILL.md
	cd "$(TEMP_DIR)" && grep -q 'Fast 也不调用本 Skill' codex-project/.agents/skills/autogo-change-intake/SKILL.md && grep -q '至少一份正式 Plan' claude-project/.claude/skills/autogo-change-intake/SKILL.md
	cd "$(TEMP_DIR)" && grep -q '不能把正式 Plan 视为可选' codex-project/.agents/skills/autogo-plan-write/SKILL.md && grep -q '才允许执行第一条 Item' claude-project/.claude/skills/autogo-plan-review/SKILL.md
	cd "$(TEMP_DIR)" && grep -q 'CREATE | UPDATE | REFERENCE | NOT_NEEDED' codex-project/.agents/skills/autogo-plan-review/SKILL.md && grep -q 'Spec/Design decision matrix' claude-project/.claude/skills/autogo-change-close/SKILL.md && grep -q 'Session Review：NO_EVOLUTION' claude-project/.claude/skills/autogo-work-journal/SKILL.md
	cd "$(TEMP_DIR)" && grep -q '路由：Fast | Standard' codex-project/.agents/skills/autogo-work-journal/SKILL.md && grep -q 'Fast 不创建或要求 Objective、Plan、Review、Session Review 或 delivery trace' claude-project/.claude/skills/autogo-work-journal/SKILL.md
	cd "$(TEMP_DIR)" && ! grep -q 'Fast 默认不调用' codex-project/.agents/skills/autogo-work-journal/SKILL.md && ! grep -q 'Fast 默认不调用' claude-project/.claude/skills/autogo-work-journal/SKILL.md
	cd "$(TEMP_DIR)" && grep -q '不因普通失败自动回滚' codex-project/.agents/skills/autogo-change-review/SKILL.md && grep -q '存在下一 Plan 时立即继续' claude-project/.claude/skills/autogo-work-continue/SKILL.md
	cd "$(TEMP_DIR)" && grep -q 'Fast 使用用户授权和轻量目标' codex-project/.agents/skills/autogo-work-continue/SKILL.md && grep -q '新的独立 Fast 请求没有因历史 Objective、Plan 或部署记录升级 Standard' claude-project/.claude/skills/autogo-work-continue/SKILL.md
	cd "$(TEMP_DIR)" && grep -q 'Fast 从用户授权和轻量目标读取环境操作' codex-project/.agents/skills/autogo-env-manage/SKILL.md && grep -q '不因调用本 Skill 自动升级 Standard' claude-project/.claude/skills/autogo-env-manage/SKILL.md
	cd "$(TEMP_DIR)" && grep -q '调用本 Skill 不自动进入 Standard' codex-project/.agents/skills/autogo-deploy/SKILL.md && grep -q 'Fast 从用户授权和轻量目标读取部署任务' claude-project/.claude/skills/autogo-deploy/SKILL.md
	cd "$(TEMP_DIR)" && grep -q '显式工具约束' codex-project/.agents/skills/autogo-e2e-run/SKILL.md && grep -q '不得静默替换' claude-project/.claude/skills/autogo-e2e-run/SKILL.md
	cd "$(TEMP_DIR)" && grep -q '只有场景同时跨越 Web 与非浏览器 UI 时才组合' codex-project/.agents/skills/autogo-e2e-run/SKILL.md && grep -q '同一 `SCN-\*`' claude-project/.claude/skills/autogo-e2e-run/SKILL.md
	cd "$(TEMP_DIR)" && grep -q '实际交互能力' codex-project/.agents/skills/autogo-change-review/SKILL.md && grep -q '显式工具约束' claude-project/.claude/skills/autogo-change-review/SKILL.md
	cd "$(TEMP_DIR)" && grep -q '^## 交互能力$$' codex-project/.autogo/templates/documents/scenario.md && grep -q '显式工具约束：' claude-project/.autogo/templates/documents/scenario.md
	cd "$(TEMP_DIR)" && if command -v python3 >/dev/null 2>&1; then python3 codex-project/.agents/skills/autogo-change-close/scripts/validate_delivery_trace.py --help >/dev/null && python3 claude-project/.claude/skills/autogo-change-close/scripts/validate_delivery_trace.py --help >/dev/null; fi
	cd "$(TEMP_DIR)" && for dir in codex-project/.agents/skills/*; do name="$${dir##*/}"; case "$$name" in autogo-*) ;; *) exit 1 ;; esac; grep -q "^name: $$name$$" "$$dir/SKILL.md"; done
	cd "$(TEMP_DIR)" && for dir in claude-project/.claude/skills/*; do name="$${dir##*/}"; case "$$name" in autogo-*) ;; *) exit 1 ;; esac; grep -q "^name: $$name$$" "$$dir/SKILL.md"; done
	cd "$(TEMP_DIR)" && test -f codex-project/.autogo/templates/component/component-agent-contract.md
	cd "$(TEMP_DIR)" && test -f claude-project/.autogo/templates/component/component-agent-contract.md
	cd "$(TEMP_DIR)" && test ! -e codex-project/.agents/workflows/SKILL-GRAPH.md
	cd "$(TEMP_DIR)" && test ! -e claude-project/.claude/workflows/SKILL-GRAPH.md
	cd "$(TEMP_DIR)" && ! grep -R -q '^metadata:' codex-project/.agents/skills claude-project/.claude/skills
	cd "$(TEMP_DIR)" && ! grep -R -F -q '\u0060' codex-project/.agents claude-project/.claude
	cd "$(TEMP_DIR)" && ! grep -R -q '^## 后续路由$$' codex-project/.agents/skills claude-project/.claude/skills
	cd "$(TEMP_DIR)" && ! grep -R -E -q '/(continue|evo)([^[:alnum:]_-]|$$)' codex-project/.agents claude-project/.claude
	cd "$(TEMP_DIR)" && ! grep -R -F -q '.agents/' claude-project/.claude
	cd "$(TEMP_DIR)" && ! grep -R -F -q '.claude/' codex-project/.agents
	cd "$(TEMP_DIR)" && printf '%s\n' '# Project-owned Specs rules' > codex-project/docs/specs/README.md
	cd "$(TEMP_DIR)" && printf '%s\n' '' 'project-owned state' >> codex-project/PROGRESS.md && chmod 0600 codex-project/PROGRESS.md
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i codex-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --force codex-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --agent claude-code claude-project
	cd "$(TEMP_DIR)" && grep -qx '# Project-owned Specs rules' codex-project/docs/specs/README.md
	cd "$(TEMP_DIR)" && grep -qx 'project-owned state' codex-project/PROGRESS.md && mode="$$(stat -c '%a' codex-project/PROGRESS.md 2>/dev/null || stat -f '%Lp' codex-project/PROGRESS.md)" && test "$$mode" = 600
	cd "$(TEMP_DIR)" && if command -v python3 >/dev/null 2>&1; then python3 codex-project/.agents/skills/autogo-harness-validate/scripts/validate_harness.py --root codex-project --strict; fi
	cd "$(TEMP_DIR)" && if command -v python3 >/dev/null 2>&1; then python3 claude-project/.claude/skills/autogo-harness-validate/scripts/validate_harness.py --root claude-project --strict; fi
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i coexist-project
	cd "$(TEMP_DIR)" && printf '%s\n' '' 'shared state' >> coexist-project/PROGRESS.md
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --agent claude-code coexist-project
	cd "$(TEMP_DIR)" && test -f coexist-project/.autogo/manifests/codex.json && test -f coexist-project/.autogo/manifests/claude-code.json
	cd "$(TEMP_DIR)" && test "$$(find coexist-project/.agents -mindepth 1 -maxdepth 1 | wc -l | tr -d ' ')" = 1 && test "$$(find coexist-project/.claude -mindepth 1 -maxdepth 1 | wc -l | tr -d ' ')" = 1
	cd "$(TEMP_DIR)" && test ! -e coexist-project/.autogo/backups
	cd "$(TEMP_DIR)" && grep -qx 'shared state' coexist-project/PROGRESS.md
	cd "$(TEMP_DIR)" && test "$$(grep -c 'AGENT-HARNESS:BEGIN DOCS-README' coexist-project/docs/README.md)" = 1
	cd "$(TEMP_DIR)" && test ! -e dry-run-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --dry-run dry-run-project
	cd "$(TEMP_DIR)" && test ! -e dry-run-project
	cd "$(TEMP_DIR)" && ! env AUTOGO_HOME="$(TEMP_DIR)/missing-home" PATH="$(ACCEPTANCE_BIN):$$PATH" autogo -i --dry-run invalid-project
	cd "$(TEMP_DIR)" && ! env $(ACCEPTANCE_PATH) autogo -i --lang en-US invalid-project
	cd "$(TEMP_DIR)" && env PATH="$(ACCEPTANCE_BIN):$$PATH" autogo -i --resource-root "$(PACK_SOURCE)" --dry-run dry-run-project
	cd "$(TEMP_DIR)" && ! env $(ACCEPTANCE_PATH) autogo -i --agent cursor invalid-project

clean-build:
	rm -rf "$(BUILD_DIR)" "$(DIST_DIR)"

clean-temp: prepare-temp
	cd "$(TEMP_DIR)" && rm -rf autogo-home go-bin codex-project claude-project coexist-project dry-run-project invalid-project gocache gomodcache tmp install-output.txt
