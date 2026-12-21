SHELL := /bin/sh
ROOT := $(CURDIR)

.PHONY: test build build-web check run-api backup openapi clean placeholders

test:
	cd backend && go test ./...

build:
	mkdir -p bin
	cd backend && CGO_ENABLED=0 go build -trimpath -o ../bin/sitefactory ./cmd/sitefactory
	cd backend && CGO_ENABLED=0 go build -trimpath -o ../bin/sitefactory-backup ./cmd/sitefactory-backup

build-web:
	cd web && npm ci && npm run build

check: test build-web portability

portability:
	./scripts/check-portability.sh

# Scan a built SiteFactory workspace for launch-blocking placeholders.
# Usage: make placeholders SITE=workspaces/project-1/dist
placeholders:
	python3 scripts/check-placeholders.py $(or $(SITE),workspaces/project-1/dist)

run-api: build
	SITEFACTORY_ROOT=$(ROOT) SITEFACTORY_DB_PATH=$(ROOT)/data/sitefactory.db SITEFACTORY_RULES_DIR=$(ROOT)/backend/rules ./bin/sitefactory serve

backup: build
	./bin/sitefactory-backup --db $(or $(DB),./data/sitefactory.db) --out $(or $(OUT),./backups/sitefactory.db)

openapi: build
	./bin/sitefactory openapi > docs/openapi.yaml

clean:
	rm -rf bin web/dist
