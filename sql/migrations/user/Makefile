HOST ?= media-alloydb-primary.xd.c3.abema.io
ENV ?= dev

ifeq ($(ENV), prd)
	HOST = media-alloydb-primary.xp.c3.abema.io
endif

.PHONY: migrate-up
migrate-up:
	migrate -path . -database "postgres://editor:$(POSTGRES_PASSWORD)@${HOST}/media?sslmode=disable" up 1

.PHONY: migrate-down
migrate-down:
	migrate -path . -database "postgres://editor:$(POSTGRES_PASSWORD)@${HOST}/media?sslmode=disable" down 1

.PHONY: version
version:
	migrate -path . -database "postgres://editor:$(POSTGRES_PASSWORD)@${HOST}/media?sslmode=disable" version
