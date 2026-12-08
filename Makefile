APP         := mimixbox
PREPARE_UT  := test/ut/prepareUnitTest.sh
INSTALLER   := scripts/installer.sh
MK_JAIL     := scripts/mkJailForDebianFamily.sh
RELEASE     := scripts/release.sh
# Canonical version source: the latest git tag (without its leading "v"),
# falling back to "dev" outside a tagged checkout. Injected into the binary so
# `mimixbox --version` matches the tag it was built from.
VERSION     := $(shell v=$$(git describe --tags --abbrev=0 2>/dev/null | sed 's/^v//'); echo "$${v:-dev}")
LDFLAGS     := -s -w -X github.com/nao1215/mimixbox/internal/version.Version=$(VERSION)

build:  ## Build the mimixbox binary
	go build -ldflags="$(LDFLAGS)" -trimpath -o $(APP) cmd/mimixbox/main.go
	$(MAKE) licenses

clean: ## Clean project
	-rm mimixbox
	-rm -rf vendor
	-rm cover.*
	-rm -rf /tmp/mimixbox/ut/*
	-rm -rf release
	-rm -rf dist
	-rm -rf licenses
	-rm -rf $(E2E_BIN_DIR)
	-rm -rf .coverage

docker: ## Run container for testing mimixbox
	docker image build -t mimixbox/test:latest .
	docker container run --rm -it mimixbox/test:latest

install: ## Install mimixbox (with symbolic links) on your system
	$(INSTALLER)

full-install: ## Install mimixbox and create symbolic links for every applet
	# Intentionally does NOT depend on the "build" target: the installer is
	# frequently invoked under sudo (e.g. "make build && sudo make full-install"),
	# and a sudo-stripped PATH may not
	# expose the Go toolchain. Run "make build" first; the installer also has a
	# Git-checkout build fallback when the binary is absent.
	-$(INSTALLER)
	# Operate on the exact binary just installed by the installer (not a PATH
	# lookup of whatever "mimixbox" the host happens to provide), so the applet
	# symlinks are guaranteed to target the freshly built binary.
	/usr/local/bin/$(APP) --full-install /usr/local/bin

remove: ## Remove mimixbox-symbolic link
	# Use the installed binary by absolute path rather than a PATH lookup.
	/usr/local/bin/$(APP) --remove /usr/local/bin

test: pre_ut  ## Run unit tests with coverage (writes cover.out / cover.html)
	@go test -cover ./... -coverpkg=./... -coverprofile=cover.out; status=$$?; \
	go tool cover -html=cover.out -o cover.html || true; \
	rm -rf /tmp/mimixbox/ut/*; \
	exit $$status

# --parallel 1 on purpose (atago defaults to NumCPU): kill-family scenarios
# (killall/pkill/pgrep) signal processes BY NAME, so running them alongside
# other scenarios' `sleep` processes would be a cross-scenario race
# (ShellSpec was sequential too).
e2e: ## Run the atago end-to-end tests against MimixBox applets in an isolated PATH
	./e2e/run.sh --parallel 1

# Combine unit-test coverage with self-hosted E2E coverage into one cover.out.
# Builds a `go build -cover` mimixbox, runs the atago E2E suite so every applet
# invocation contributes covdata, then merges it with unit covdata. Scratch
# under .coverage/ (gitignored); only cover.out / cover.html are kept. Override
# scenario concurrency with PARALLEL (defaults to 1, matching `make e2e`).
coverage: ## Combine unit + self-hosted E2E coverage into cover.out / cover.html
	env PARALLEL=$(PARALLEL) sh ./scripts/coverage.sh

lint: ## Run golangci-lint
	golangci-lint run ./...

tools: ## Install the development tools this repo drives (atago, himorime)
	# @latest on purpose: the specs follow the newest atago, locally and in CI
	# (the "Install atago" steps in .github/workflows/ install the latest
	# release too), so a new atago that breaks a spec shows up at once.
	go install github.com/nao1215/atago@latest
	go install github.com/nao1215/himorime@latest

bench: ## Measure mimixbox with the himorime suite in bench/ (requires himorime on PATH)
	himorime run bench

bench-compare: ## Compare main with the working tree on the himorime suite (BASE=main)
	himorime compare --against $${BASE:-main} bench

demo: build ## Re-record assets/demo.gif from assets/demo.tape (needs vhs)
	# `vhs` exits 0 even when every command on screen fails, so what keeps the
	# demo honest is TestDemoTapeCommandsStillWork, not this target.
	PATH="$(CURDIR):$$PATH" vhs assets/demo.tape

generate: ## Regenerate code (applet registry) and the command list in doc/commands.md
	go generate ./...
	$(MAKE) command-list

command-list: ## Regenerate the command list in doc/commands.md from the applet table
	go run ./cmd/genlist

jail:  ## Make jail environment for testing chroot/ischroot
	$(MK_JAIL)

release: ## Make release files.
	$(RELEASE)

licenses: ## Collect dependency license texts into third_party_licenses/ (needs go-licenses v2)
	# `make build` runs this, so a machine without go-licenses (the Docker test
	# image, a contributor's checkout) only gets a warning. A release cannot ship
	# without the texts: GoReleaser runs the script itself as a before hook, and
	# scripts/check_release_archive.sh fails an archive that lacks them.
	@if command -v go-licenses >/dev/null 2>&1; then \
		./scripts/third_party_licenses.sh; \
	else \
		echo "WARNING: go-licenses not found; skipping dependency license collection."; \
		echo "         Install it with: go install github.com/google/go-licenses/v2@v2.0.1"; \
	fi

pre_ut:
	@echo "Make files for test at test directory."
	-@rm -rf /tmp/mimixbox/ut/*
	@$(PREPARE_UT)

# Backwards-compatible aliases for the previous target names.
ut: test  ## Alias for "make test"
it: e2e  ## Alias for "make e2e"

.DEFAULT_GOAL := help
.PHONY: build clean docker install full-install remove test e2e coverage lint tools bench bench-compare demo generate command-list jail release licenses pre_ut ut it help

help:
	@grep -E '^[0-9a-zA-Z_-]+[[:blank:]]*:.*?## .*$$' $(MAKEFILE_LIST) | sort \
	| awk 'BEGIN {FS = ":.*?## "}; {printf "\033[1;32m%-15s\033[0m %s\n", $$1, $$2}'
