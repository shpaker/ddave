.PHONY: all build test lint fmt run extract shot clean tidy wasm wasm-serve

GAME_BIN := bin/dave
EXTRACT_BIN := bin/daveextract
SHOT := /tmp/dddave.png

# Куда складывается собранная веб-версия.
WEB_DIR := build/web
# Каталог, содержимое которого вшивается в wasm-модуль.
BUNDLE_DATA := internal/infra/bundle/data

all: lint test build

build:
	go build -o $(GAME_BIN) ./cmd/dave
	go build -o $(EXTRACT_BIN) ./cmd/daveextract

test:
	go test ./...

lint:
	go vet ./...
	@out=$$(gofmt -l . | grep -v '^$$' || true); \
	if [ -n "$$out" ]; then echo "gofmt хочет переформатировать:"; echo "$$out"; exit 1; fi

fmt:
	gofmt -w .

run:
	go run ./cmd/dave

# Прогнать экстрактор по оригинальным файлам из original/ в assets/
extract:
	go run ./cmd/daveextract -in original -out assets

# Headless-скриншот: игра крутится без окна, кадр падает в PNG.
shot:
	go run ./tools/vmdriver -pkg ./cmd/dave -ticks 60 -out $(SHOT) > /tmp/dddave-shot.log 2>&1 \
		|| cat /tmp/dddave-shot.log
	@ls -la $(SHOT)

# --- Веб-версия ------------------------------------------------------------
#
# В браузере файловой системы нет, поэтому ресурсы вшиваются прямо в
# wasm-модуль. Сюда копируется только то, что нужно игре: обзорные листы и
# проверочные картинки экстрактора остаются на диске разработчика.
wasm:
	@test -d assets/levels || { echo "нет assets/ — сначала 'make extract'"; exit 1; }
	rm -rf $(BUNDLE_DATA)/assets $(BUNDLE_DATA)/configs
	mkdir -p $(BUNDLE_DATA)/assets $(BUNDLE_DATA)/configs
	cp assets/tiles_*.png assets/tiles_*.json $(BUNDLE_DATA)/assets/
	cp assets/items.toml $(BUNDLE_DATA)/assets/ 2>/dev/null || true
	cp -r assets/levels assets/sounds $(BUNDLE_DATA)/assets/
	cp configs/*.toml $(BUNDLE_DATA)/configs/
	mkdir -p $(WEB_DIR)
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o $(WEB_DIR)/dave.wasm ./cmd/dave
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $(WEB_DIR)/wasm_exec.js
	cp web/index.html $(WEB_DIR)/index.html
	@ls -lh $(WEB_DIR)

# Локально посмотреть веб-версию: http://localhost:8080
wasm-serve: wasm
	@echo "открой http://localhost:8080"
	cd $(WEB_DIR) && python3 -m http.server 8080

tidy:
	go mod tidy

clean:
	rm -rf bin build
	rm -rf $(BUNDLE_DATA)/assets $(BUNDLE_DATA)/configs
