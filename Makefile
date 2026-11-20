.PHONY: setup doctor check check-fast build run test lint format typecheck vet logs bench clean hooks tidy dist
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
