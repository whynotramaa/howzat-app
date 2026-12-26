TYGO := go run github.com/gzuidhof/tygo@v0.2.21
BIOME := web/node_modules/.bin/biome

.PHONY: dev install types format build check check-format check-vet check-go check-lint check-auth check-web

dev:
	./deploy/dev.sh

install:
	cd web && bun install --frozen-lockfile
	cd auth && bun install --frozen-lockfile

types:
	$(TYGO) generate

format:
	gofmt -w engine server speech web/wasm
	$(BIOME) check --write .

check:
	$(MAKE) -j4 --output-sync=target check-format check-vet check-go check-lint check-auth check-web

check-format:
	@test -z "$$(gofmt -l engine server speech web/wasm)" || { gofmt -l engine server speech web/wasm; exit 1; }

check-vet:
	go vet ./...

check-go:
	go test -race ./...

check-lint:
	$(BIOME) ci .

check-auth:
	cd auth && bun run typecheck

check-web:
	cd web && bun run build

build:
	go build -o bin/ ./server/cmd/api ./speech/cmd/speech
	cd web && bun run build
