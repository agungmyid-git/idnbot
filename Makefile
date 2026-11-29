# IDNBot — perintah pengembangan. Go 1.27.4 wajib (lihat go.mod).
GO ?= go
BIN := idnbot

.PHONY: build test vet fmt run clean dist

build:
	# Biner statis (ADR-005) + strip simbol debug (DEF-007: 28,5 MB → 19,5 MB, terukur 23 Nov 2026).
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o $(BIN) ./cmd/idnbot

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

run: build
	./$(BIN)

# Biner siap pakai untuk Windows/Mac/Linux (tanpa perlu memasang Go):
# unduh, jalankan, lalu browser membuka halaman Setup.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
PLATFORMS := linux/amd64 linux/arm64 linux/arm darwin/amd64 darwin/arm64 windows/amd64
dist:
	mkdir -p dist
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; ext=""; [ "$$os" = windows ] && ext=".exe"; \
		out="dist/idnbot-$(VERSION)-$$os-$$arch$$ext"; \
		echo "build $$out"; \
		CGO_ENABLED=0 GOARM=7 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -ldflags="-s -w" -o "$$out" ./cmd/idnbot || exit 1; \
	done
	@echo "build dist/idnbot-$(VERSION)-windows-amd64-bg.exe (tanpa jendela)"
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w -H=windowsgui" -o "dist/idnbot-$(VERSION)-windows-amd64-bg.exe" ./cmd/idnbot
	cd dist && sha256sum idnbot-$(VERSION)-* > SHA256SUMS.txt

clean:
	rm -f $(BIN) idnbot.db*
