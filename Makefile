.DEFAULT_GOAL := help
GO ?= go

.PHONY: help
help: ## Muestra esta ayuda
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

.PHONY: todos
todos: ## Lista los TODO(Mxx) pendientes
	@grep -rn "TODO(M" --include=*.go --include=*.py --include=*.ts . || echo "🎉 No quedan TODOs"

.PHONY: check-m01
check-m01: ## Verifica el módulo M01 (katas de Go)
	cd katas && $(GO) vet ./... && $(GO) test -race -count=1 ./...

.PHONY: check-m02
check-m02: ## Verifica el módulo M02 (catalog-svc)
	cd services/catalog && $(GO) vet ./... && $(GO) test -race -count=1 ./...

.PHONY: run-catalog
run-catalog: ## Arranca catalog-svc en :8081
	cd services/catalog && $(GO) run ./cmd/catalog
