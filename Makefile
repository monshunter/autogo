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

.PHONY: build cross-build install resource-check format-check test race vet acceptance manifest-check verify clean-build clean-temp prepare-temp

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
	cd "$(TEMP_DIR)" && test ! -e codex-project/PROGRESS.md && test ! -e codex-project/WORKGRAPH.yaml && test ! -e codex-project/docs/specs/SPEC-001.md
	cd "$(TEMP_DIR)" && test ! -e codex-project/.claude && test ! -e claude-project/.agents
	cd "$(TEMP_DIR)" && test -f codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && test -f claude-project/.autogo/manifests/claude-code.json
	cd "$(TEMP_DIR)" && grep -q '"schema_version": 2' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && grep -q '"harness_pack": "core"' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && ! grep -q '"harness_[v]ersion":' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && grep -q '"locale": "zh-CN"' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && grep -Eq '"catalog_digest": "[0-9a-f]{64}"' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && test "$$(find codex-project/.agents/skills -type f -name SKILL.md | wc -l | tr -d ' ')" = 20
	cd "$(TEMP_DIR)" && test "$$(find claude-project/.claude/skills -type f -name SKILL.md | wc -l | tr -d ' ')" = 20
	cd "$(TEMP_DIR)" && test "$$(find codex-project/.agents -type f | wc -l | tr -d ' ')" = 43
	cd "$(TEMP_DIR)" && test "$$(find claude-project/.claude -type f | wc -l | tr -d ' ')" = 43
	cd "$(TEMP_DIR)" && test ! -e codex-project/.agents/VERSION && test ! -e claude-project/.claude/VERSION
	cd "$(TEMP_DIR)" && grep -q 'Objective → Plan → Spec' codex-project/AGENTS.md && grep -q 'Objective → Plan → Spec' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && grep -q 'managed_specs:' codex-project/.agents/templates/documents/plan.md.tmpl && grep -q 'managed_specs:' claude-project/.claude/templates/documents/plan.md.tmpl
	cd "$(TEMP_DIR)" && grep -q 'parent_plan:' codex-project/.agents/templates/documents/spec.md.tmpl && grep -q 'parent_plan:' claude-project/.claude/templates/documents/spec.md.tmpl
	cd "$(TEMP_DIR)" && grep -q '才勾选对应 Plan Item/Spec AC' codex-project/.agents/skills/autogo-tdd/SKILL.md && grep -q '才勾选对应 Plan Item/Spec AC' claude-project/.claude/skills/autogo-tdd/SKILL.md
	cd "$(TEMP_DIR)" && grep -q '将依赖已满足的 queued Spec 转为 ready' codex-project/.agents/skills/autogo-change-close/SKILL.md && grep -q '将依赖已满足的 queued Spec 转为 ready' claude-project/.claude/skills/autogo-change-close/SKILL.md
	cd "$(TEMP_DIR)" && for dir in codex-project/.agents/skills/*; do name="$${dir##*/}"; case "$$name" in autogo-*) ;; *) exit 1 ;; esac; grep -q "^name: $$name$$" "$$dir/SKILL.md"; grep -q "$$name" codex-project/AGENTS.md; done
	cd "$(TEMP_DIR)" && for dir in claude-project/.claude/skills/*; do name="$${dir##*/}"; case "$$name" in autogo-*) ;; *) exit 1 ;; esac; grep -q "^name: $$name$$" "$$dir/SKILL.md"; grep -q "$$name" claude-project/CLAUDE.md; done
	cd "$(TEMP_DIR)" && test -f codex-project/.agents/templates/component/AGENTS.md.tmpl
	cd "$(TEMP_DIR)" && test -f claude-project/.claude/templates/component/CLAUDE.md.tmpl
	cd "$(TEMP_DIR)" && test ! -e codex-project/.agents/workflows/SKILL-GRAPH.md
	cd "$(TEMP_DIR)" && test ! -e claude-project/.claude/workflows/SKILL-GRAPH.md
	cd "$(TEMP_DIR)" && ! grep -R -q '^metadata:' codex-project/.agents/skills claude-project/.claude/skills
	cd "$(TEMP_DIR)" && ! grep -R -F -q '\u0060' codex-project/.agents claude-project/.claude
	cd "$(TEMP_DIR)" && ! grep -R -q '^## 后续路由$$' codex-project/.agents/skills claude-project/.claude/skills
	cd "$(TEMP_DIR)" && ! grep -R -E -q '/(continue|evo)([^[:alnum:]_-]|$$)' codex-project/.agents claude-project/.claude
	cd "$(TEMP_DIR)" && ! grep -R -F -q '.agents/' claude-project/.claude
	cd "$(TEMP_DIR)" && ! grep -R -F -q '.claude/' codex-project/.agents
	cd "$(TEMP_DIR)" && printf '%s\n' '# Project-owned Specs rules' > codex-project/docs/specs/README.md
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i codex-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --agent claude-code claude-project
	cd "$(TEMP_DIR)" && grep -qx '# Project-owned Specs rules' codex-project/docs/specs/README.md
	cd "$(TEMP_DIR)" && if command -v python3 >/dev/null 2>&1; then python3 codex-project/.agents/internal/validate_harness.py --root codex-project --strict; fi
	cd "$(TEMP_DIR)" && if command -v python3 >/dev/null 2>&1; then python3 claude-project/.claude/internal/validate_harness.py --root claude-project --strict; fi
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i coexist-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --agent claude-code coexist-project
	cd "$(TEMP_DIR)" && test -f coexist-project/.autogo/manifests/codex.json && test -f coexist-project/.autogo/manifests/claude-code.json
	cd "$(TEMP_DIR)" && test "$$(grep -c 'AGENT-HARNESS:BEGIN DOCS-README' coexist-project/docs/README.md)" = 1
	cd "$(TEMP_DIR)" && test ! -e dry-run-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --dry-run dry-run-project
	cd "$(TEMP_DIR)" && test ! -e dry-run-project
	cd "$(TEMP_DIR)" && ! env AUTOGO_HOME="$(TEMP_DIR)/missing-home" PATH="$(ACCEPTANCE_BIN):$$PATH" autogo -i --dry-run invalid-project
	cd "$(TEMP_DIR)" && ! env $(ACCEPTANCE_PATH) autogo -i --lang en-US invalid-project
	cd "$(TEMP_DIR)" && env PATH="$(ACCEPTANCE_BIN):$$PATH" autogo -i --resource-root "$(PACK_SOURCE)" --dry-run dry-run-project
	cd "$(TEMP_DIR)" && ! env $(ACCEPTANCE_PATH) autogo -i --agent cursor invalid-project

manifest-check:
	if command -v shasum >/dev/null 2>&1; then LC_ALL=C shasum -a 256 -c FILE-MANIFEST.sha256; else LC_ALL=C sha256sum -c FILE-MANIFEST.sha256; fi

verify: format-check test race vet cross-build acceptance manifest-check
	git diff --check

clean-build:
	rm -rf "$(BUILD_DIR)" "$(DIST_DIR)"

clean-temp: prepare-temp
	cd "$(TEMP_DIR)" && rm -rf autogo-home go-bin codex-project claude-project coexist-project dry-run-project invalid-project gocache gomodcache tmp install-output.txt
