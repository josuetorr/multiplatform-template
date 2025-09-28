# .PHONY: tw-build
# tw-build:
# 	pnpm run tw:build
#
# .PHONY: tw-watch
# tw-watch:
# 	pnpm run tw:watch
#
# .PHONY: templ-watch
# templ-watch:
# 	templ generate --watch
#
# .PHONY: templ-generate
# templ-generate:
# 	templ generate

.PHONY: api-dev
api-dev:
	go build -o ./tmp/main ./cmd/api/main.go && air

.PHONY: dev
dev:
	make -j 3 tw-watch templ-watch api-dev

.PHONY: docker-dev
docker-dev:
	docker compose -f .docker/docker-compose.yml --env-file .dev.env up -d
