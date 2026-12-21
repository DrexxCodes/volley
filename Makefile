# Volley developer commands. Requires Go 1.24+, Node 20+ and the Wails CLI:
#   go install github.com/wailsapp/wails/v2/cmd/wails@latest

.PHONY: setup dev build test test-go test-js typecheck fmt clean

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

test: test-go test-js

# The scripting package needs goja, so it is tested by the JS prelude test
# below plus the full build. Everything else runs here.
test-go:
	go test -race -count=1 ./backend/...

test-js:
	node --test backend/scripting/prelude.test.mjs

typecheck:
	cd frontend && npm run typecheck

fmt:
	gofmt -w backend main.go yaml.go

clean:
	rm -rf build/bin frontend/dist/* frontend/node_modules
	touch frontend/dist/.gitkeep
