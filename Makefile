include .env
export

# Disable Git Bash / MSYS path translation so args like `-prefix /v1` are not
# silently rewritten to `C:/Program Files/Git/v1`. No-op on cmd / PowerShell /
# native bash, but required when `make` is invoked under Git Bash.
MSYS_NO_PATHCONV := 1
MSYS2_ARG_CONV_EXCL := *

.PHONY: gen gen-core gen-api gen-code gen-jet gen-model gen-patch gen-openapi gen-permission migrate migrate-non-linear apply apply-existing apply-non-linear diff hash

gen: gen-core gen-api

gen-core: gen-jet gen-model gen-patch gen-code

gen-api: gen-permission gen-openapi

gen-permission:
	go run ./cmd/codegen/permission

gen-code:
	go generate ./core/code/

gen-jet:
	go run github.com/go-jet/jet/v2/cmd/jet \
		-dsn="postgresql://$(DATABASE_USERNAME):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=$(DATABASE_SSL_MODE)" \
		-ignore-views="pg_stat_statements,pg_stat_statements_info" \
		-path=./database

gen-model:
	go run ./cmd/codegen/model

gen-patch:
	go run ./cmd/codegen/patch

OPENAPI_TITLE   ?= Zakiverse API
OPENAPI_VERSION ?= 1.0.0
OPENAPI_PREFIX  ?= /v1
OPENAPI_SERVER  ?= http://localhost:8080

gen-openapi:
	go run ./cmd/codegen/openapi \
		-title "$(OPENAPI_TITLE)" \
		-version "$(OPENAPI_VERSION)" \
		-prefix "$(OPENAPI_PREFIX)" \
		-server "$(OPENAPI_SERVER)"

migrate: diff apply
migrate-non-linear: diff apply-non-linear

apply:
	atlas migrate apply \
		--url "postgresql://$(DATABASE_USERNAME):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=$(DATABASE_SSL_MODE)" \
		--dir "file://database/migrations/"

# Once, for a database created before migrations existed. It holds what the
# baseline file creates, so only the later files run.
apply-existing:
	atlas migrate apply \
		--url "postgresql://$(DATABASE_USERNAME):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=$(DATABASE_SSL_MODE)" \
		--dir "file://database/migrations/" \
		--baseline 20260415000000

apply-non-linear:
	atlas migrate apply \
		--url "postgresql://$(DATABASE_USERNAME):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=$(DATABASE_SSL_MODE)" \
		--dir "file://database/migrations/" \
		--exec-order non-linear

diff:
	atlas migrate diff \
		--to "file://database/schema/" \
		--dev-url "postgresql://$(DATABASE_USERNAME):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(TEMP_DATABASE_NAME)?sslmode=$(DATABASE_SSL_MODE)" \
		--dir "file://database/migrations/"

hash:
	atlas migrate hash \
		--dir "file://database/migrations/"
