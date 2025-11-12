PROJECT_ID := formidable-byte-89507
NAME := abema-log-exporter

DOCKER_REGISTRY=asia.gcr.io/formidable-byte-89507/
DOCKER_IMAGE=${DOCKER_REGISTRY}abema-log-schema:latest
DOCKER_RUN=docker run --rm -v $(shell pwd):/go/src/github.com/abema/abema-log-schema $(DOCKER_IMAGE)

AVSC_LIST := $(shell find ./avsc -maxdepth 1 -type f | sed 's!^.*/!!')

all: clean go

clean:
	rm -rf go

.PHONY: go
go:
	mkdir ./go
	for f in ${AVSC_LIST}; do \
		mkdir ./go/$${f%%.*}; \
		gogen-avro -package="$${f%%.*}" "./go/$${f%%.*}" "./avsc/$${f}"; \
		SCHEMA=$${f%%.*} ./hack/gogen-schema-version.sh; \
	done

.PHONY: gogen-avro
gogen-avro:
	gogen-avro -package=sample ./go ./gateway_log.avsc

.PHONY: docker-build
docker-build: DOCKER_TAG ?= latest
docker-build:
	docker build -t ${DOCKER_IMAGE} .

.PHONY: docker-pull
docker-pull:
	docker pull $(DOCKER_IMAGE)

.PHONY: docker-push
docker-push:
	docker push $(DOCKER_IMAGE)

docker-%:
	$(DOCKER_RUN) make $*

.PHONY: test-copy
test-copy:
	DRY_RUN=true ENV_DEV=true ./hack/copy-avsc.sh
