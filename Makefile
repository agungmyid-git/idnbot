# IDNBot — perintah pengembangan. Go 1.27.4 wajib (lihat go.mod).
GO ?= go
BIN := idnbot

.PHONY: build test vet fmt run clean

build:
	CGO_ENABLED=0 $(GO) build -o $(BIN) ./cmd/idnbot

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
