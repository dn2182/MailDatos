.PHONY: dev test lint swagger db-init db-procs build-ui build deploy seed help-sync install uninstall

BIN     := bin/maildatos
PREFIX  ?= /usr/local
DB_URL  ?= $(shell grep '^MD_DB_URL=' .env 2>/dev/null | cut -d= -f2-)
VERSION ?= dev
LDFLAGS := -s -w -X main.version=$(VERSION)

dev:
	go run ./cmd/maildatos serve

test:
	go test ./...

lint:
	go vet ./...
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

swagger:
	swag init -g cmd/maildatos/main.go -o internal/adapter/http/apidocs

db-init:
	MD_DB_URL="$(DB_URL)" go run ./cmd/maildatos db-migrate

db-procs:
	for f in SQL/procs/*.sql; do psql "$(DB_URL)" -v ON_ERROR_STOP=1 -q -f $$f; done

help-sync:
	cp ../docs/RESEND_SETUP.md internal/adapter/http/handlers/helpcontent/RESEND_SETUP.md

build-ui:
	pnpm --dir ../www install
	pnpm --dir ../www build
	@touch internal/adapter/http/webui/dist/.gitkeep

build: build-ui help-sync
	go build -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/maildatos

deploy:
	ARCH="$(ARCH)" VERSION="$(VERSION)" ../scripts/make_deploy.sh

seed:
	go run ./cmd/maildatos seed-admin $(ARGS)

install: build
	install -d $(PREFIX)/bin
	install -m 755 $(BIN) $(PREFIX)/bin/maildatos
	@echo "installed $(PREFIX)/bin/maildatos — configure via env/.env, then: maildatos serve"

uninstall:
	rm -f $(PREFIX)/bin/maildatos
	@echo "removed $(PREFIX)/bin/maildatos (database and .env left untouched)"
