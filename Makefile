.PHONY: check proto mocks gen lint-proto-check breaking docker-build test fmt vet \
	install-tools-gen install-tools-lint lint \
	fmt-check tidy-check generated-paths docker-build-temporal-server shared release-guard

.DEFAULT_GOAL := help

# Read out of go.mod so no copy can drift from what CI's setup-go uses.
GEN_TOOLCHAIN := go$(shell sed -n 's/^go //p' go.mod | head -1)
ifeq ($(GEN_TOOLCHAIN),go)
$(error could not read the Go version from go.mod; refusing to run unpinned)
endif
TOOL_PATH := PATH="$(CURDIR)/.bin:$$PATH"

GOLANGCI_LINT_VERSION := v2.14.0
WORKFLOWCHECK_VERSION := v0.7.0
DEADCODE_VERSION := v0.52.0
# Run through npx at this version, as library-temporal-kube does, so no install step can drift.
TWF_VERSION := 0.16.0
TWF := npx -y @temporal-architect/twf@$(TWF_VERSION)

# help, hooks, latest and release come from metacensus/skills' make/release.mk
# at this commit; make fetches it into the gitignored .shared/ when it is missing.
SHARED_REF      := 7e91843ab5a55d55c1b59f9fd2898996aa083c40
SHARED          := .shared/$(SHARED_REF)
HOOKS_DIR       := .githooks
RELEASE_CONFIRM := About to tag and push $$TAG, which publishes the three worker images and temporal-server.
# No default: a release names its TYPE or VERSION.
TYPE            ?=
-include $(SHARED)/release.mk

## shared — fetch the shared make fragment at SHARED_REF
shared: $(SHARED)/release.mk

$(SHARED)/release.mk:
	mkdir -p $(@D) && curl -fsSL https://raw.githubusercontent.com/metacensus/skills/$(SHARED_REF)/make/release.mk -o $@.tmp && mv $@.tmp $@

## install-tools-gen — install buf and protoc plugins into .bin
install-tools-gen:
	@mkdir -p .bin
	@GOTOOLCHAIN=$(GEN_TOOLCHAIN) GOBIN=$(CURDIR)/.bin go install tool

## install-tools-lint — install golangci-lint, workflowcheck and deadcode into .bin
install-tools-lint: install-tools-gen
	@test -x $(CURDIR)/.bin/golangci-lint || \
		GOTOOLCHAIN=$(GEN_TOOLCHAIN) GOBIN=$(CURDIR)/.bin go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	@test -x $(CURDIR)/.bin/workflowcheck || \
		GOTOOLCHAIN=$(GEN_TOOLCHAIN) GOBIN=$(CURDIR)/.bin go install go.temporal.io/sdk/contrib/tools/workflowcheck@$(WORKFLOWCHECK_VERSION)
	@test -x $(CURDIR)/.bin/deadcode || \
		GOTOOLCHAIN=$(GEN_TOOLCHAIN) GOBIN=$(CURDIR)/.bin go install golang.org/x/tools/cmd/deadcode@$(DEADCODE_VERSION)

## proto — regenerate protobuf code
proto: install-tools-gen
	@$(TOOL_PATH) buf generate

## mocks — regenerate mocks
mocks: install-tools-gen
	@GOWORK=off GOTOOLCHAIN=$(GEN_TOOLCHAIN) go generate -run mockery

## gen — proto + mocks
gen: proto mocks

## lint-proto-check — buf lint and format check
lint-proto-check: install-tools-gen
	@$(TOOL_PATH) buf lint
	@$(TOOL_PATH) buf format -d --exit-code

## breaking — buf breaking against origin/main
breaking: install-tools-gen
	@$(TOOL_PATH) buf breaking --against '.git#ref=origin/main'

## fmt — rewrite with gofmt (skip gen/)
fmt:
	@gofmt -w $$(git ls-files '*.go' | grep -v '^gen/')

## fmt-check — fail if gofmt would change anything (skip gen/)
fmt-check:
	@test -z "$$(gofmt -l $$(git ls-files '*.go' | grep -v '^gen/') | tee /dev/stderr)" || (echo 'gofmt dirty; run make fmt' && exit 1)

## vet — go vet, workers and temporal-server
vet:
	@GOTOOLCHAIN=$(GEN_TOOLCHAIN) go vet ./...
	@cd temporal-server && GOWORK=off GOTOOLCHAIN=$(GEN_TOOLCHAIN) go vet ./...

## test — unit tests, workers and temporal-server
test:
	@GOTOOLCHAIN=$(GEN_TOOLCHAIN) go test ./...
	@cd temporal-server && GOWORK=off GOTOOLCHAIN=$(GEN_TOOLCHAIN) go test ./...

## lint — proto lint, fmt check, vet, golangci-lint, workflowcheck and deadcode (tests counted as roots), workers; temporal-server
lint: lint-proto-check install-tools-lint
	@test -z "$$(gofmt -l $$(git ls-files '*.go' | grep -v '^gen/') | tee /dev/stderr)"
	@$(MAKE) vet
	@GOTOOLCHAIN=$(GEN_TOOLCHAIN) $(TOOL_PATH) golangci-lint run ./cmd/... ./lib/...
	@# workflowcheck's roots are ./cmd and ./lib, where the workflows are written; it follows
	@# their calls into gen/, which is generated and holds none of its own, and temporal-server
	@# is the Temporal server itself, a separate module with no workflows.
	@GOTOOLCHAIN=$(GEN_TOOLCHAIN) $(TOOL_PATH) workflowcheck -config workflowcheck.config.yaml -single-line -show-pos ./cmd/... ./lib/...
	@out=$$(GOTOOLCHAIN=$(GEN_TOOLCHAIN) $(TOOL_PATH) deadcode -test ./...) || exit 1; \
		test -z "$$out" || { echo "$$out"; exit 1; }
	@cd temporal-server && GOWORK=off GOTOOLCHAIN=$(GEN_TOOLCHAIN) $(TOOL_PATH) golangci-lint run ./...

## tidy-check — go mod tidy leaves both modules' go.mod and go.sum unchanged
tidy-check:
	@GOTOOLCHAIN=$(GEN_TOOLCHAIN) go mod tidy
	@cd temporal-server && GOWORK=off GOTOOLCHAIN=$(GEN_TOOLCHAIN) go mod tidy
	@git diff --exit-code -- go.mod go.sum temporal-server/go.mod temporal-server/go.sum || (echo 'go.mod dirty; run go mod tidy' && exit 1)

## check — proto/mocks freshness, twf design, helm lint, tidy, lint, unit tests
check: shared lint
	@$(TOOL_PATH) buf generate
	@git diff --exit-code -- gen proto || (echo 'proto gen dirty; run make proto' && exit 1)
	@GOWORK=off GOTOOLCHAIN=$(GEN_TOOLCHAIN) go generate -run mockery
	@git diff --exit-code -- mocks || (echo 'mocks dirty; run make mocks' && exit 1)
	@TWF="$(TWF)" scripts/check-twf.sh
	@bash -c 'for chart in helm/fabric/*; do \
		if [ -f "$$chart/Chart.yaml" ]; then \
			echo "  Linting $$chart..."; \
			if [ -f "$$chart/values.example.yaml" ]; then \
				helm lint "$$chart" -f "$$chart/values.example.yaml"; \
			else \
				helm lint "$$chart"; \
			fi; \
		fi; \
	done'
	@$(MAKE) tidy-check
	@$(MAKE) test

## docker-build — build the three worker images for this machine
docker-build:
	docker build --build-arg VERSION=local -f cmd/workers/infra/Dockerfile -t metacensus/worker-infra:local .
	docker build -f cmd/workers/fabric/Dockerfile -t metacensus/worker-fabric:local .
	docker build -f cmd/workers/shard/Dockerfile -t metacensus/worker-fabric-shard:local .

## docker-build-temporal-server — build metacensus/temporal-server, tagged with the go.temporal.io/server version it embeds
docker-build-temporal-server:
	@v=$$(cd temporal-server && GOWORK=off go list -m -f '{{.Version}}' go.temporal.io/server | sed 's/^v//'); \
	docker build --provenance=false --build-arg TEMPORAL_VERSION=$$v -t docker.io/metacensus/temporal-server:$$v temporal-server

# What `gen` writes, named once so `check` and the pre-commit hook agree.
generated-paths:
	@echo gen proto/README.md mocks

## release-guard — fetch origin's tags, then refuse a release while the tree is dirty or HEAD is off origin/main
release-guard:
	@set -e; \
	git fetch -q --tags origin main; \
	if [ -n "$$(git status --porcelain)" ]; then \
		echo "Error: working tree is dirty; commit or clean it before releasing"; \
		exit 1; \
	fi; \
	if ! git merge-base --is-ancestor HEAD origin/main; then \
		echo "Error: HEAD is not on origin/main; refusing to tag"; \
		exit 1; \
	fi
