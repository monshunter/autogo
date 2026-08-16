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
	cd "$(TEMP_DIR)" && rm -rf autogo-home go-bin codex-project claude-project coexist-project en-project dry-run-project invalid-project install-output.txt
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
	cd "$(TEMP_DIR)" && test ! -e autogo-home/harness/stale-resource
	cd "$(TEMP_DIR)" && test ! -e autogo-home/bin && test ! -e autogo-home/packs
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo --version
	cd "$(TEMP_DIR)" && ! env $(ACCEPTANCE_PATH) autogo -i
	cd "$(TEMP_DIR)" && ! env $(ACCEPTANCE_PATH) autogo --install
	mkdir -p "$(TEMP_DIR)/codex-project" "$(TEMP_DIR)/claude-project"
	printf '%s\n' 'preexisting Codex root instructions' > "$(TEMP_DIR)/codex-project/AGENTS.md"
	printf '%s\n' 'preexisting Claude root instructions' > "$(TEMP_DIR)/claude-project/CLAUDE.md"
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo --lang zh-CN --target codex-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo --agent claude-code claude-project
	cd "$(TEMP_DIR)" && test -f codex-project/AGENTS.md && test -f codex-project/docs/AGENTS.md
	cd "$(TEMP_DIR)" && test -f claude-project/CLAUDE.md && test -f claude-project/docs/CLAUDE.md
	cd "$(TEMP_DIR)" && test -f codex-project/PROGRESS.md && test -f claude-project/PROGRESS.md
	cd "$(TEMP_DIR)" && for workspace in $(DOC_WORKSPACES); do test -f "codex-project/docs/$$workspace/README.md" && test -f "codex-project/docs/$$workspace/INDEX.md"; done
	cd "$(TEMP_DIR)" && test "$$(find codex-project/.agents/skills -type f -name SKILL.md | wc -l | tr -d ' ')" = 24
	cd "$(TEMP_DIR)" && test "$$(find claude-project/.claude/skills -type f -name SKILL.md | wc -l | tr -d ' ')" = 24
	cd "$(TEMP_DIR)" && test "$$(find codex-project/.agents -type f -name '*.py' | wc -l | tr -d ' ')" = 3
	cd "$(TEMP_DIR)" && test "$$(find claude-project/.claude -type f -name '*.py' | wc -l | tr -d ' ')" = 3
	cd "$(TEMP_DIR)" && test "$$(find codex-project/.autogo/templates -type f | wc -l | tr -d ' ')" = 12
	cd "$(TEMP_DIR)" && test ! -e codex-project/.agents/skills/autogo-harness-validate
	cd "$(TEMP_DIR)" && test ! -e codex-project/.agents/skills/autogo-change-close/scripts/validate_delivery_trace.py
	cd "$(TEMP_DIR)" && test ! -e codex-project/.agents/internal && test ! -e claude-project/.claude/internal
	cd "$(TEMP_DIR)" && test ! -e codex-project/.autogo/backups && test ! -e codex-project/.autogo/conflicts
	cd "$(TEMP_DIR)" && grep -q '"schema_version": 3' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && ! grep -Eq '"(hash|catalog_digest|harness_version)"' codex-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && grep -q 'Fast = 明确 AND 局部 AND 可逆 AND 可验' codex-project/AGENTS.md
	cd "$(TEMP_DIR)" && grep -q 'autogo-change-review' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && ! grep -q 'preexisting Codex root instructions\|AGENT-HARNESS:BEGIN ROOT-CONTRACT' codex-project/AGENTS.md
	cd "$(TEMP_DIR)" && ! grep -q 'preexisting Claude root instructions\|AGENT-HARNESS:BEGIN ROOT-CONTRACT' claude-project/CLAUDE.md
	cd "$(TEMP_DIR)" && printf '%s\n' '# Project-owned Specs rules' > codex-project/docs/specs/README.md
	cd "$(TEMP_DIR)" && printf '%s\n' 'project-owned state' >> codex-project/PROGRESS.md && chmod 0600 codex-project/PROGRESS.md
	cd "$(TEMP_DIR)" && printf '%s\n' 'local skill edit' >> codex-project/.agents/skills/autogo-change-close/SKILL.md
	cd "$(TEMP_DIR)" && printf '%s\n' 'project-owned-root' >> codex-project/AGENTS.md
	cd "$(TEMP_DIR)" && sed 's/Fast = 明确 AND 局部 AND 可逆 AND 可验/Fast = CORRUPTED/' codex-project/AGENTS.md > codex-project/AGENTS.tmp && mv codex-project/AGENTS.tmp codex-project/AGENTS.md
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo codex-project
	cd "$(TEMP_DIR)" && grep -qx '# Project-owned Specs rules' codex-project/docs/specs/README.md
	cd "$(TEMP_DIR)" && grep -qx 'project-owned state' codex-project/PROGRESS.md
	cd "$(TEMP_DIR)" && mode="$$(stat -c '%a' codex-project/PROGRESS.md 2>/dev/null || stat -f '%Lp' codex-project/PROGRESS.md)" && test "$$mode" = 600
	cd "$(TEMP_DIR)" && ! grep -q 'local skill edit' codex-project/.agents/skills/autogo-change-close/SKILL.md
	cd "$(TEMP_DIR)" && grep -q 'Fast = 明确 AND 局部 AND 可逆 AND 可验' codex-project/AGENTS.md
	cd "$(TEMP_DIR)" && ! grep -q 'project-owned-root\|AGENT-HARNESS:BEGIN ROOT-CONTRACT' codex-project/AGENTS.md
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo coexist-project
	cd "$(TEMP_DIR)" && printf '%s\n' 'shared state' >> coexist-project/PROGRESS.md
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo --agent claude-code coexist-project
	cd "$(TEMP_DIR)" && test -f coexist-project/.autogo/manifests/codex.json && test -f coexist-project/.autogo/manifests/claude-code.json
	cd "$(TEMP_DIR)" && grep -qx 'shared state' coexist-project/PROGRESS.md
	cd "$(TEMP_DIR)" && test "$$(grep -c 'AGENT-HARNESS:BEGIN DOCS-README' coexist-project/docs/README.md)" = 1
	cd "$(TEMP_DIR)" && test ! -e dry-run-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo --dry-run dry-run-project
	cd "$(TEMP_DIR)" && test ! -e dry-run-project
	cd "$(TEMP_DIR)" && ! env AUTOGO_HOME="$(TEMP_DIR)/missing-home" PATH="$(ACCEPTANCE_BIN):$$PATH" autogo --dry-run invalid-project
	cd "$(TEMP_DIR)" && $(ACCEPTANCE_PATH) autogo --lang en-US en-project
	cd "$(TEMP_DIR)" && test -f en-project/AGENTS.md && test -f en-project/docs/AGENTS.md
	cd "$(TEMP_DIR)" && test "$$(find en-project/.agents/skills -type f -name SKILL.md | wc -l | tr -d ' ')" = 24
	cd "$(TEMP_DIR)" && test ! -e en-project/.autogo/backups
	cd "$(TEMP_DIR)" && grep -q '"locale": "en-US"' en-project/.autogo/manifests/codex.json
	cd "$(TEMP_DIR)" && grep -q 'Fast = Clear AND Local AND Reversible AND Verifiable' en-project/AGENTS.md
	cd "$(TEMP_DIR)" && env PATH="$(ACCEPTANCE_BIN):$$PATH" autogo --resource-root "$(PACK_SOURCE)" --dry-run dry-run-project
	cd "$(TEMP_DIR)" && ! env $(ACCEPTANCE_PATH) autogo --agent cursor invalid-project

clean-build:
	rm -rf "$(BUILD_DIR)" "$(DIST_DIR)"

clean-temp: prepare-temp
	cd "$(TEMP_DIR)" && rm -rf autogo-home go-bin codex-project claude-project coexist-project en-project dry-run-project invalid-project gocache gomodcache tmp install-output.txt
