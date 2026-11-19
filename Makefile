.PHONY: setup doctor check check-fast build run test lint format typecheck vet logs bench clean hooks tidy

setup:
	./scripts/setup

doctor:
	./scripts/doctor

check:
	./scripts/check

check-fast:
	./scripts/check --fast

build:
	go build ./...

run:
	go run ./cmd/vibe

test:
	go test ./...

lint:
	gofmt -l cmd internal tests $(test -d web && echo web) && go vet ./...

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
