REPO_DIR := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
BINARY := autogo
AUTOGO_HOME ?= $(HOME)/.autogo
BINDIR ?= $(AUTOGO_HOME)/bin
PACK_NAME := core
PACK_VERSION := $(shell cat VERSION)
PACK_SOURCE := $(REPO_DIR)/harness
PACK_BASE := $(AUTOGO_HOME)/packs/$(PACK_NAME)
PACK_DIR := $(PACK_BASE)/$(PACK_VERSION)
BUILD_DIR := $(REPO_DIR)/bin
DIST_DIR := $(REPO_DIR)/dist
TEMP_DIR := $(REPO_DIR)/temp
ACCEPTANCE_HOME := $(TEMP_DIR)/autogo-home
ACCEPTANCE_PATH := PATH="$(ACCEPTANCE_HOME)/bin:$$PATH" AUTOGO_HOME="$(ACCEPTANCE_HOME)"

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
	test -n "$(AUTOGO_HOME)" && test "$(AUTOGO_HOME)" != "/"
	test -n "$(PACK_DIR)" && test "$(PACK_DIR)" != "/"
	mkdir -p "$(BINDIR)" "$(PACK_BASE)"
	go build -o "$(BINDIR)/.$(BINARY).tmp" ./cmd/autogo
	pack_stage="$$(mktemp -d "$(PACK_BASE)/.$(PACK_VERSION).XXXXXX")"; \
		cp -R "$(PACK_SOURCE)/." "$$pack_stage/"; \
		rm -rf "$(PACK_DIR)"; \
		mv "$$pack_stage" "$(PACK_DIR)"
	active_stage="$$(mktemp "$(PACK_BASE)/.active.XXXXXX")"; \
		printf '{\n  "version": "$(PACK_VERSION)"\n}\n' > "$$active_stage"; \
		mv "$$active_stage" "$(PACK_BASE)/active.json"
	mv "$(BINDIR)/.$(BINARY).tmp" "$(BINDIR)/$(BINARY)"

resource-check:
	go test -count=1 ./internal/resources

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
	cd "$(TEMP_DIR)" && rm -rf autogo-home codex-project claude-project coexist-project dry-run-project invalid-project gocache gomodcache tmp
	$(MAKE) install AUTOGO_HOME="$(ACCEPTANCE_HOME)"
	$(MAKE) install AUTOGO_HOME="$(ACCEPTANCE_HOME)"
	cd "$(TEMP_DIR)" && test -x autogo-home/bin/autogo
	cd "$(TEMP_DIR)" && test -f autogo-home/packs/core/$(PACK_VERSION)/pack.json
	cd "$(TEMP_DIR)" && grep -q '"version": "$(PACK_VERSION)"' autogo-home/packs/core/active.json
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo --version
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo --lang zh-CN --install --target codex-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --agent claude-code claude-project
	cd "$(TEMP_DIR)" && test -f codex-project/AGENTS.md && test -f codex-project/docs/AGENTS.md
	cd "$(TEMP_DIR)" && test -f claude-project/CLAUDE.md && test -f claude-project/docs/CLAUDE.md
	cd "$(TEMP_DIR)" && test ! -e codex-project/.claude && test ! -e claude-project/.agents
	cd "$(TEMP_DIR)" && test -f codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && test -f claude-project/.autogo/manifests/claude-code.json
	cd "$(TEMP_DIR)" && grep -q '"schema_version": 2' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && grep -q '"harness_pack": "core"' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && grep -q '"harness_version": "$(PACK_VERSION)"' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && grep -q '"locale": "zh-CN"' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && grep -Eq '"catalog_digest": "[0-9a-f]{64}"' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && test "$$(find codex-project/.agents/skills -type f -name SKILL.md | wc -l | tr -d ' ')" = 20
	cd "$(TEMP_DIR)" && test "$$(find claude-project/.claude/skills -type f -name SKILL.md | wc -l | tr -d ' ')" = 20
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
	cd "$(TEMP_DIR)" && grep -q 'harness-version: "$(PACK_VERSION)"' codex-project/.agents/skills/autogo-change-intake/SKILL.md
	cd "$(TEMP_DIR)" && grep -q 'harness-version: "$(PACK_VERSION)"' claude-project/.claude/skills/autogo-change-intake/SKILL.md
	cd "$(TEMP_DIR)" && ! grep -R -F -q '\u0060' codex-project/.agents claude-project/.claude
	cd "$(TEMP_DIR)" && ! grep -R -q '^## 后续路由$$' codex-project/.agents/skills claude-project/.claude/skills
	cd "$(TEMP_DIR)" && ! grep -R -E -q '/(continue|evo)([^[:alnum:]_-]|$$)' codex-project/.agents claude-project/.claude
	cd "$(TEMP_DIR)" && ! grep -R -F -q '.agents/' claude-project/.claude
	cd "$(TEMP_DIR)" && ! grep -R -F -q '.claude/' codex-project/.agents
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i codex-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --agent claude-code claude-project
	cd "$(TEMP_DIR)" && if command -v python3 >/dev/null 2>&1; then python3 codex-project/.agents/internal/validate_harness.py --root codex-project --strict; fi
	cd "$(TEMP_DIR)" && if command -v python3 >/dev/null 2>&1; then python3 claude-project/.claude/internal/validate_harness.py --root claude-project --strict; fi
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i coexist-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --agent claude-code coexist-project
	cd "$(TEMP_DIR)" && test -f coexist-project/.autogo/manifests/codex.json && test -f coexist-project/.autogo/manifests/claude-code.json
	cd "$(TEMP_DIR)" && test "$$(grep -c 'AGENT-HARNESS:BEGIN DOCS-README' coexist-project/docs/README.md)" = 1
	cd "$(TEMP_DIR)" && test ! -e dry-run-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo -i --dry-run dry-run-project
	cd "$(TEMP_DIR)" && test ! -e dry-run-project
	cd "$(TEMP_DIR)" && ! env AUTOGO_HOME="$(TEMP_DIR)/missing-home" PATH="$(ACCEPTANCE_HOME)/bin:$$PATH" autogo -i --dry-run invalid-project
	cd "$(TEMP_DIR)" && ! env $(ACCEPTANCE_PATH) autogo -i --lang en-US invalid-project
	cd "$(TEMP_DIR)" && env PATH="$(ACCEPTANCE_HOME)/bin:$$PATH" autogo -i --resource-root "$(PACK_SOURCE)" --dry-run dry-run-project
	cd "$(TEMP_DIR)" && ! env $(ACCEPTANCE_PATH) autogo -i --agent cursor invalid-project

manifest-check:
	if command -v shasum >/dev/null 2>&1; then LC_ALL=C shasum -a 256 -c FILE-MANIFEST.sha256; else LC_ALL=C sha256sum -c FILE-MANIFEST.sha256; fi

verify: format-check test race vet cross-build acceptance manifest-check
	git diff --check

clean-build:
	rm -rf "$(BUILD_DIR)" "$(DIST_DIR)"

clean-temp: prepare-temp
	cd "$(TEMP_DIR)" && rm -rf autogo-home codex-project claude-project coexist-project dry-run-project invalid-project gocache gomodcache tmp
