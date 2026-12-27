TYGO := go run github.com/gzuidhof/tygo@v0.2.21
BIOME := web/node_modules/.bin/biome

.PHONY: dev install engine types format build release apk deploy check check-format check-vet check-go check-lint check-auth check-web check-e2e

dev:
	./deploy/dev.sh

install:
	cd web && bun install --frozen-lockfile
	cd auth && bun install --frozen-lockfile

engine:
	mkdir -p web/src/engine
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/src/engine/
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o web/src/engine/engine.wasm ./web/wasm

types:
	$(TYGO) generate
	cd web && bun scripts/tokens.ts
	cd web && bun scripts/art.ts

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

check-web: engine
	cd web && bun run build

build: engine
	go build -o bin/ ./server/cmd/api ./server/cmd/howzat ./speech/cmd/speech
	cd web && bun run build

release: engine
	cd web && bun run build
	rm -rf release
	mkdir -p release/web release/bin release/lib
	go build -trimpath -ldflags="-s -w" -o release/bin/ ./server/cmd/api ./server/cmd/howzat
	CGO_LDFLAGS='-Wl,-rpath,$$ORIGIN/../lib' go build -trimpath -ldflags="-s -w" -o release/bin/ ./speech/cmd/speech
	cp "$$(go list -m -f '{{.Dir}}' github.com/k2-fsa/sherpa-onnx-go-linux)/lib/$$(uname -m)-unknown-linux-gnu/"*.so release/lib/
	chmod 644 release/lib/*.so
	cp -R deploy .env.example release/
	cp -R web/dist release/web/dist
	cd auth && bun build src/index.ts --compile --outfile ../release/bin/auth

apk: engine
	cd web && bun run build
	cd android && gradle -Pserver="$(SERVER)" -Prelease="$(or $(VERSION),0.1.0)" :app:lintRelease :app:assembleRelease

deploy:
	./deploy/deploy.sh $(HOST)

check-e2e: build
	auth/node_modules/.bin/tsc -p e2e
	bun test e2e
