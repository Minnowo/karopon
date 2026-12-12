
VERSION := $(shell git describe --tags --abbrev=0)
COMMIT  := $(shell git rev-parse --verify HEAD)
DATE    := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

LDFLAGS := -s -w
LDFLAGS += -X main.BuildMode=prod
LDFLAGS += -X main.BuildDate=$(DATE)
LDFLAGS += -X main.BuildCommit=$(COMMIT)
LDFLAGS += -X main.BuildVersion=$(VERSION)

TAGS    := netgo osusergo

UI       := ./src/ui
ASSETS   := ./src/assets
SITE_SRC := ./main.go
SITE_DST := ./main.o

NODE_IMAGE     ?= node:22-trixie-slim
GOLANGCI_IMAGE ?= golangci/golangci-lint:v2.15.0
GO_IMAGE       ?= golang:1.25-trixie

HOST_UID := $(shell id -u)
HOST_GID := $(shell id -g)

HOST_GOPATH := $(CURDIR)/.docker-home/go
HOST_CACHE  := $(CURDIR)/.docker-home/.cache

# Run everything inside docker
DOCKER_RUN := docker run -it --rm \
	-u $(HOST_UID):$(HOST_GID) \
	-v "$(CURDIR):/work" \
	-e HOME=/work/.docker-home

NPM := $(DOCKER_RUN) -w /work/src/ui \
	-e npm_config_update_notifier=false \
	$(NODE_IMAGE) npm

GOLANGCI := $(DOCKER_RUN) -w /work \
	-v "$(HOST_GOPATH)/pkg/mod:/gomod" \
	-v "$(HOST_CACHE)/go-build:/gocache" \
	-e GOMODCACHE=/gomod \
	-e GOCACHE=/gocache \
	-e GOLANGCI_LINT_CACHE=/work/.docker-home/.cache/golangci-lint \
	$(GOLANGCI_IMAGE) golangci-lint

GO = $(DOCKER_RUN) --init --network host -w /work \
	-e TINI_KILL_PROCESS_GROUP=1 -e GOPATH=/work/.docker-home/go \
	-e CGO_ENABLED -e GOOS -e GOARCH \
	-e LOG_LEVEL -e SESSION_SECRET -e TEST_POSTGRES_DSN \
	$(GO_IMAGE) go


.PHONY: download-tools
download-tools:
	docker pull $(NODE_IMAGE)
	docker pull $(GOLANGCI_IMAGE)
	docker pull $(GO_IMAGE)

.PHONY: install-go
install-go:
	$(GO) mod download

.PHONY: install-js
install-js:
	$(NPM) ci

# Reinstall UI dependencies only when the lockfile changes.
$(UI)/node_modules: $(UI)/package-lock.json
	$(NPM) ci
	touch $@

.PHONY: generate
generate: $(UI)/node_modules
	$(NPM) run build

# Regenerate docs/api-error-codes.md from the api_err_* messages in src/ui/src/i18n/en.ts.
.PHONY: error-codes
error-codes: $(UI)/node_modules
	$(NPM) run error-codes

.PHONY: format
format: format-go format-js

.PHONY: format-js
format-js: $(UI)/node_modules
	$(NPM) exec -- prettier . --write

.PHONY: format-go
format-go:
	mkdir -p "$(HOST_GOPATH)/pkg/mod" "$(HOST_CACHE)/go-build"
	$(GOLANGCI) fmt

# Run every check. Read-only: nothing is reformatted or fixed in place.
# Must pass before a commit. Postgres tests run only if TEST_POSTGRES_DSN is set.
.PHONY: check
check: check-ascii check-go-lint check-go-test
	@echo "==> all checks passed"

.PHONY: check-ascii
# Translation files are the one exception (AGENTS.md rule 1).
ASCII_EXEMPT := ^(src/ui/src/i18n/ja\.ts|android/app/src/main/res/values-ja/strings\.xml)$$

check-ascii:
	@echo "==> ascii"
	@files=$$(git ls-files -z --cached --others --exclude-standard \
		| grep -zvE '$(ASCII_EXEMPT)' \
		| xargs -0 grep -IlsP '[^\x00-\x7F]'); \
	if [ -n "$$files" ]; then \
		echo "$$files" | xargs grep -nP '[^\x00-\x7F]'; \
		echo "non-ASCII characters found"; exit 1; \
	fi

.PHONY: check-go-lint
check-go-lint: generate
	@echo "==> go lint"
	mkdir -p "$(HOST_GOPATH)/pkg/mod" "$(HOST_CACHE)/go-build"
	$(GOLANGCI) run

.PHONY: check-go-test
check-go-test: generate
	@echo "==> go test (CGO_ENABLED=0)"
	CGO_ENABLED=0 $(GO) test -count=1 ./...
	@echo "==> go test (CGO_ENABLED=1)"
	CGO_ENABLED=1 $(GO) test -count=1 ./...

.PHONY: check-ui
check-ui: generate
	@echo "==> ui types"
	$(NPM) exec -- tsc --noEmit -p .
	@echo "==> ui lint"
	$(NPM) run lint
	@echo "==> ui test"
	$(NPM) test


DEV_DIR      := ./data/dev
DEV_DB       := $(DEV_DIR)/karopon.db
DEV_USER     := dev
DEV_DB_FLAGS := --database-vendor sqlite --database-conn $(DEV_DB)

.PHONY: dev-db dev-api dev-ui
dev-db: $(DEV_DB)

$(DEV_DB):
	mkdir -p $(DEV_DIR)
	$(GO) run $(SITE_SRC) db create-user $(DEV_DB_FLAGS) -u $(DEV_USER) -p $(DEV_USER)
	$(GO) run $(SITE_SRC) db create-sample-data $(DEV_DB_FLAGS) -u $(DEV_USER) --days 2000

.PHONY: dev-api
dev-api: generate dev-db
	LOG_LEVEL=debug SESSION_SECRET=dev $(GO) run $(SITE_SRC) run $(DEV_DB_FLAGS) --bind 0.0.0.0

.PHONY: dev-ui
dev-ui: $(UI)/node_modules
	$(DOCKER_RUN) --init --network host --name karopon-dev-ui -w /work/src/ui \
		-e KAROPON_LANG \
		$(NODE_IMAGE) npm exec -- vite --host 0.0.0.0 --port 5173 --strictPort

.PHONY: docker-pg
docker-pg:
	docker run -d --name postgres-karopon -p 5432:5432 -e POSTGRES_PASSWORD=postgres -d postgres

.PHONY: docker-mount-android
docker-mount-android:
	mkdir -p .gradle .go-mod-cache .docker-home
	docker run -it --rm \
		--user "$$(id -u):$$(id -g)" \
		-e HOME=/workspace/.docker-home \
		-e GRADLE_USER_HOME=/workspace/.gradle \
		-v "$(PWD):/workspace" \
		-v "$(PWD)/.go-mod-cache:/opt/gopath/pkg/mod" \
		karopon-android-build bash

# Rebuild the web UI and the APK, install it on the running emulator/device.
# Requires that the docker-mount-android container is running.
.PHONY: deploy-android
deploy-android:
	android/scripts/deploy.sh -u

.PHONY: release
release:
	docker build -t karopon:build -f docker/Dockerfile.build docker
	docker run \
		--rm \
		-v /var/run/docker.sock:/var/run/docker.sock \
		-v $$PWD:/work \
		-w /work \
		karopon:build \
		release --skip=validate --clean --snapshot


.PHONY: release-github
release-github:
	docker build -t karopon:build -f docker/Dockerfile.build docker
	docker run \
		--rm \
		-v /var/run/docker.sock:/var/run/docker.sock \
		-v $$PWD:/work \
		-e GITHUB_TOKEN=$$GITHUB_TOKEN \
		-w /work \
		karopon:build \
		release --skip=validate --clean

