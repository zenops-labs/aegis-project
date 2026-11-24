# Project Aegis — Makefile
#
# Planning, validation and preflight targets only. No application build, no
# deployment, no cloud call happens from this file.
#
# Verified on macOS arm64 with the toolchain recorded in
# coordination/repositories.yaml.

SHELL := /bin/bash
.DEFAULT_GOAL := help

# Temp directory approved for agent use on this machine.
TMP ?= /private/var/folders/qj/_qv7p4nj5xb3pz68k0w9x2rc0000gn/T/opencode

EMULATOR_IMAGE ?= aegis-aws-emulator:local
EMULATOR_PORT ?= 9297

.PHONY: help
help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"; printf "\nProject Aegis — available targets:\n\n"} \
	  /^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 } \
	  /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)
	@echo ""

##@ Validation

.PHONY: validate
validate: ## Run every local check: registry schema, JSON, links, forbidden files
	@ruby scripts/validate.rb

.PHONY: links
links: ## Check relative markdown links only
	@ruby -e 'load "scripts/validate.rb"' 2>/dev/null || ruby scripts/validate.rb

.PHONY: lint-yaml
lint-yaml: ## Parse every YAML file in the repository
	@ruby -ryaml -e 'Dir.glob("**/*.{yaml,yml}").reject{|f| f.include?("/.git/")}.each{|f| begin; YAML.safe_load(File.read(f), aliases: false); rescue => e; puts "FAIL #{f}: #{e.message}"; exit 1; end}; puts "yaml ok"'

##@ Preflight

.PHONY: preflight
preflight: ## Verify the local toolchain on this machine
	@bash scripts/preflight.sh

.PHONY: preflight-windows
preflight-windows: ## Print the command a Windows participant must run
	@echo 'Run in an elevated-free PowerShell:'
	@echo '  powershell -ExecutionPolicy Bypass -File scripts/preflight.ps1'

##@ AWS Emulator (local only, no AWS account, no cost)

.PHONY: emulator-build
emulator-build: ## Build the local emulator image (arm64 host)
	@cd $(TMP)/aws-emulator && docker build -t $(EMULATOR_IMAGE) .

.PHONY: emulator-up
emulator-up: ## Start the emulator on loopback with telemetry disabled
	@docker run -d --rm --name aegis-emulator \
	  --memory=2g --memory-swap=2g \
	  -p 127.0.0.1:$(EMULATOR_PORT):$(EMULATOR_PORT) \
	  -e EMULATOR_TELEMETRY=off \
	  $(EMULATOR_IMAGE) -p $(EMULATOR_PORT)
	@echo "endpoint: https://127.0.0.1:$(EMULATOR_PORT)"
	@echo "health:   https://127.0.0.1:$(EMULATOR_PORT)/__admin/health"

.PHONY: emulator-down
emulator-down: ## Stop the emulator and destroy its in-memory state
	@docker rm -f aegis-emulator 2>/dev/null || true

##@ Guardrails

.PHONY: guard
guard: ## Fail if a forbidden artefact is staged for commit
	@git diff --cached --name-only | grep -E '(\.tfstate|\.tfplan|\.env$$|credentials$$|\.pem$$|kubeconfig$$)' \
	  && { echo "Refusing: forbidden file staged."; exit 1; } || echo "guard ok"

.PHONY: status
status: ## Show repository and task state
	@git status --short --branch
	@echo ""
	@ruby -ryaml -e 'd=YAML.safe_load(File.read("coordination/tasks.yaml"), aliases: false); \
	  d["tasks"].group_by{|t| t["status"]}.sort.each{|s,ts| printf("%-18s %d\n", s, ts.length)}'
