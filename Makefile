# ==================================================================================== #
# DOCKER
# ==================================================================================== #

## build: build all docker images
.PHONY: build
build:
	@docker compose build

## up: start services
.PHONY: up
up:
	@docker compose up --no-attach riverui --no-attach browserless

## upprod: start services (production profile)
.PHONY: upprod
upprod:
	@docker compose --profile production up --no-attach riverui --no-attach browserless

## rebuild: start services with full rebuild (no cache)
.PHONY: rebuild
rebuild:
	@docker compose build --no-cache
	@docker compose up -V --force-recreate

## down: stop services
.PHONY: down
down:
	@docker compose down

## clean: remove Docker images and anonymous volumes
.PHONY: clean
clean:
	@docker compose down --rmi all -v

## dbclean: remove postgres data volume
.PHONY: dbclean
dbclean:
	@docker compose down
	@docker volume rm bootstrap_postgres_data 2>/dev/null || true
	@echo "Database volumes cleaned"

# ==================================================================================== #
# VALIDATION (simulates GitHub Actions CI)
# ==================================================================================== #

## validate: run full CI validation (client + server)
.PHONY: validate
validate: validate-client validate-server
	@echo "✓ All validations passed"

## validate-client: run client checks (install + lint + build)
.PHONY: validate-client
validate-client:
	@echo "=== Client Validation ==="
	@cd client && pnpm install
	@cd client && pnpm run lint
	@cd client && pnpm run build
	@echo "✓ Client validation passed"

## validate-server: run server checks (install + critic + security + build)
.PHONY: validate-server
validate-server:
	@echo "=== Server Validation ==="
	@cd server && $(MAKE) install
	@cd server && $(MAKE) critic
	@cd server && $(MAKE) security
	@cd server && $(MAKE) build
	@echo "✓ Server validation passed"
