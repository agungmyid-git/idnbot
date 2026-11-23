# IDNBot — perintah pengembangan. Go 1.27.4 wajib (lihat go.mod).
GO ?= go
BIN := idnbot

.PHONY: build test vet fmt run clean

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

clean:
	rm -f $(BIN) idnbot.db*
