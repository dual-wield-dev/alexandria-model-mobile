# Alexandria Mobile Model — npm-free frontend + Go server builds.
# Frontend tools are standalone CLIs pinned into .tools/ (gitignored).

APP_NAME        := amm
MODULE          := github.com/dual-wield-dev/alexandria-model-mobile
VERSION         ?= 0.1.0
PORT            ?= 8780

TOOLS_DIR       := .tools
ESBUILD_VERSION := 0.28.2
TAILWIND_VERSION := 4.3.5

UNAME_S := $(shell uname -s)
UNAME_M := $(shell uname -m)

ifeq ($(UNAME_S),Linux)
  ESBUILD_PKG := linux-x64
  TAILWIND_ASSET := tailwindcss-linux-x64
  ifeq ($(UNAME_M),aarch64)
    ESBUILD_PKG := linux-arm64
    TAILWIND_ASSET := tailwindcss-linux-arm64
  endif
else ifeq ($(UNAME_S),Darwin)
  ESBUILD_PKG := darwin-x64
  TAILWIND_ASSET := tailwindcss-macos-x64
  ifeq ($(UNAME_M),arm64)
    ESBUILD_PKG := darwin-arm64
    TAILWIND_ASSET := tailwindcss-macos-arm64
  endif
else
  ESBUILD_PKG := linux-x64
  TAILWIND_ASSET := tailwindcss-linux-x64
endif

ESBUILD  := $(TOOLS_DIR)/esbuild
TAILWIND := $(TOOLS_DIR)/tailwindcss

.PHONY: all tools frontend server test vet build run clean check-npm-free

all: frontend server

## tools: download pinned standalone esbuild + Tailwind CSS v4 CLIs into .tools/
tools: $(ESBUILD) $(TAILWIND)

$(ESBUILD):
	@mkdir -p $(TOOLS_DIR)
	@echo "Downloading esbuild $(ESBUILD_VERSION) ($(ESBUILD_PKG))..."
	@curl -fsSL "https://registry.npmjs.org/@esbuild/$(ESBUILD_PKG)/-/$(ESBUILD_PKG)-$(ESBUILD_VERSION).tgz" \
		| tar -xz -C $(TOOLS_DIR) --strip-components=2 package/bin/esbuild
	@chmod +x $(ESBUILD)
	@$(ESBUILD) --version

$(TAILWIND):
	@mkdir -p $(TOOLS_DIR)
	@echo "Downloading Tailwind CSS $(TAILWIND_VERSION) ($(TAILWIND_ASSET))..."
	@curl -fsSL -o $(TAILWIND) \
		"https://github.com/tailwindlabs/tailwindcss/releases/download/v$(TAILWIND_VERSION)/$(TAILWIND_ASSET)"
	@chmod +x $(TAILWIND)
	@$(TAILWIND) --help >/dev/null

## frontend: compile TypeScript + Tailwind into frontend/dist (no npm)
frontend: tools
	@mkdir -p frontend/dist/icons
	$(TAILWIND) -i frontend/src/input.css -o frontend/dist/app.css --minify
	$(ESBUILD) frontend/src/main.ts --bundle --outfile=frontend/dist/app.js --format=esm --target=es2020 --minify
	cp frontend/static/index.html frontend/dist/index.html
	cp frontend/static/manifest.webmanifest frontend/dist/manifest.webmanifest
	cp frontend/static/sw.js frontend/dist/sw.js
	cp frontend/static/icons/* frontend/dist/icons/
	@echo "Frontend assets written to frontend/dist/"

## server: build the HTTP/PWA binary (requires frontend/dist)
server: frontend
	@mkdir -p bin
	go build -ldflags "-X main.version=$(VERSION)" -o bin/$(APP_NAME)-server ./cmd/server

## run: build and start the local server on PORT (default 8780)
run: server
	PORT=$(PORT) ./bin/$(APP_NAME)-server

vet:
	go vet ./...

test:
	go test -race ./...

build: frontend
	go build ./...

## check-npm-free: fail if package.json, package-lock.json, or node_modules exist
check-npm-free:
	@if find . -name package.json -o -name package-lock.json -o -name node_modules | grep -v '^./.git' | grep .; then \
		echo "npm artifacts found; this repo must stay npm-free"; exit 1; \
	fi
	@echo "npm-free check passed"

clean:
	rm -rf bin frontend/dist/app.js frontend/dist/app.css
