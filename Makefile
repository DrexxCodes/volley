# Volley developer commands. Requires Go 1.24+, Node 20+ and the Wails CLI:
#   go install github.com/wailsapp/wails/v2/cmd/wails@latest

.PHONY: setup dev build test test-go test-js test-cloud dev-relay dev-web typecheck fmt clean

# One-time (and after dependency changes): fetch Go and npm dependencies.
setup:
	go get github.com/wailsapp/wails/v2@latest github.com/dop251/goja@latest gopkg.in/yaml.v3@latest
	go mod tidy
	cd frontend && npm install

# Live development window with hot reload for the React UI.
dev:
	wails dev

# Production build, binary lands in build/bin.
build:
	wails build

test: test-go test-js test-cloud

# The scripting package needs goja, so it is tested by the JS prelude test
# below plus the full build. Everything else runs here.
test-go:
	go test -race -count=1 ./backend/...

# Relay (edge and worker) tests. They need no database: the dev file store is used.
test-cloud:
	go test -race -count=1 ./cloud/... ./backend/tunnel/... ./backend/cloud/...

# Local relay with the dev file store on port 8080. Tunnel URLs look like
# http://name.localhost:8080 and the dev token is dev-token-volley.
dev-relay:
	RELAY_DEV=1 RELAY_ROLE=edge,worker RELAY_REGION=local PORT=8080 go run ./cloud/relay/cmd/relay

# Cloud website (Next.js). Copy cloud/web/.env.example to .env.local first.
dev-web:
	cd cloud/web && npm install && npm run dev

test-js:
	node --test backend/scripting/prelude.test.mjs

typecheck:
	cd frontend && npm run typecheck

fmt:
	gofmt -w backend main.go yaml.go

clean:
	rm -rf build/bin frontend/dist/* frontend/node_modules
	touch frontend/dist/.gitkeep
