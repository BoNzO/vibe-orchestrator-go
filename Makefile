export GOTOOLCHAIN := local
.PHONY: setup doctor check check-fast check-live check-browser tools build run test lint format typecheck vet logs bench clean hooks tidy dist pilot-dist
VERSION := $(shell cat CORE_VERSION)
LDFLAGS := -X github.com/BoNzO/vibe-boilerplate-go/internal/cli.buildVersion=$(VERSION)

setup:
	./scripts/setup

doctor:
	./scripts/doctor

check:
	./scripts/check

check-fast:
	./scripts/check --fast

# check-live drives the real OpenCode CLI through a mock provider
# (ADR-0015). Not part of `check`: needs the binary and network for the
# provider package. Blocking at release, never on a pull request.
check-live:
	VIBE_LIVE=1 go test -count=1 -timeout 10m ./tests/live/

# check-browser is the optional Mission Control browser proof (Phase 2B).
# It stays outside `make check` and CI: it needs Node 22, Go 1.27.5,
# Playwright 1.66.1, its matching Chromium and video/trace support.
# Provision once with: cd tests/browser && npm ci && npx playwright install chromium
check-browser:
	node tests/browser/proof.cjs

# tools installs the exact linters the gate requires. Pinned so the gate
# is reproducible; bump together with .github/workflows/ci.yml.
GOLANGCI_VERSION := v2.15.0
STATICCHECK_VERSION := 2026.2.2
GOVULNCHECK_VERSION := v1.10.0
GITLEAKS_VERSION := v8.18.4
DEADCODE_VERSION := v0.53.0

tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)
	go install honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION)
	go install golang.org/x/tools/cmd/deadcode@$(DEADCODE_VERSION)
	go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	go install github.com/zricethezav/gitleaks/v8@$(GITLEAKS_VERSION)
	@echo "tools installed in $$(go env GOPATH)/bin"

build:
	go build -ldflags "$(LDFLAGS)" ./...

# dist cross-compiles release binaries (pure Go, no CGO) and writes
# SHA-256 checksums next to them. Release with: make dist, verify the
# checksums, then tag v$(VERSION).
dist:
	mkdir -p dist
	for os in linux darwin windows; do \
	  for arch in amd64 arm64; do \
	    ext=""; if [ "$$os" = windows ]; then ext=".exe"; fi; \
	    CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -ldflags "$(LDFLAGS)" \
	      -o dist/vibe-$(VERSION)-$$os-$$arch$$ext ./cmd/vibe || exit 1; \
	  done; \
	done
	cd dist && (command -v sha256sum >/dev/null && sha256sum vibe-* > SHA256SUMS.txt || shasum -a 256 vibe-* > SHA256SUMS.txt) && cat SHA256SUMS.txt

# Build the signed bundle for the private Darwin ARM64 pilot.
pilot-dist:
	./scripts/pilot-dist

run:
	go run ./cmd/vibe

test:
	go test ./...

lint:
	@files="$$(gofmt -l cmd internal tests $$(test -d web && echo web))" || exit; \
	  if [ -n "$$files" ]; then printf '%s\n' "$$files"; exit 1; fi
	go vet ./...

format:
	gofmt -w cmd internal tests $(test -d web && echo web)

typecheck: vet
vet:
	go vet ./...

tidy:
	go mod tidy

logs:
	./scripts/logs

bench:
	./scripts/bench

clean:
	rm -rf bin/ dist/ coverage.out coverage.html .bench/

hooks:
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-commit scripts/* 2>/dev/null || true
	@echo "hooks installed (.githooks/pre-commit + scripts/*)"
