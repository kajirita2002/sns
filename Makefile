GO ?= go
GOOS := $(shell $(GO) env GOOS)
GOARCH := $(shell $(GO) env GOARCH)
BIN := $(abspath ./bin/$(GOOS)_$(GOARCH))
GOTOOLCHAIN ?= go1.24.0
GO_ENV ?= GOPATH=$(GOPATH) CGO_ENABLED=0 GOPRIVATE="github.com/kajirita2002/sns" GOTOOLCHAIN=$(GOTOOLCHAIN) GOBIN=$(BIN)

GRAPHQL_LINTER_CONFIG ?= .graphql-schema-linterrc.yml

BUF_VERSION := v1.50.0
$(BIN)/buf-$(BUF_VERSION):
	unlink $(BIN)/buf || true
	curl -sSL "https://github.com/bufbuild/buf/releases/download/$(BUF_VERSION)/buf-$(shell uname -s)-$(shell uname -m)" -o "${BIN}/buf"
	chmod +x "${BIN}/buf"
	mv $(BIN)/buf $(BIN)/buf-$(BUF_VERSION)
	ln -s $(BIN)/buf-$(BUF_VERSION) $(BIN)/buf

PROTOC_GEN_GOFAST_VERSION := v1.3.2
$(BIN)/protoc-gen-gofast-$(PROTOC_GEN_GOFAST_VERSION):
	unlink $(BIN)/protoc-gen-gofast || true
	$(GO_ENV) ${GO} install github.com/gogo/protobuf/protoc-gen-gofast@$(PROTOC_GEN_GOFAST_VERSION)
	mv $(BIN)/protoc-gen-gofast $(BIN)/protoc-gen-gofast-$(PROTOC_GEN_GOFAST_VERSION)
	ln -s $(BIN)/protoc-gen-gofast-$(PROTOC_GEN_GOFAST_VERSION) $(BIN)/protoc-gen-gofast

MOCKGEN_VERSION := 0.5.0
$(BIN)/mockgen-$(MOCKGEN_VERSION):
	unlink $(BIN)/mockgen || true
	$(GO_ENV) ${GO} install go.uber.org/mock/mockgen@v$(MOCKGEN_VERSION)
	mv $(BIN)/mockgen $(BIN)/mockgen-$(MOCKGEN_VERSION)
	ln -s $(BIN)/mockgen-$(MOCKGEN_VERSION) $(BIN)/mockgen

STRINGER_VERSION := v0.30.0
$(BIN)/stringer-$(STRINGER_VERSION):
	unlink $(BIN)/stringer || true
	$(GO_ENV) ${GO} install golang.org/x/tools/cmd/stringer@$(STRINGER_VERSION)
	mv $(BIN)/stringer $(BIN)/stringer-$(STRINGER_VERSION)
	ln -s $(BIN)/stringer-$(STRINGER_VERSION) $(BIN)/stringer

MSGP_VERSION := $(shell ${GO} mod download -json | jq -r '. | select(.Path == "github.com/tinylib/msgp") | .Version')
$(BIN)/msgp-$(MSGP_VERSION):
	unlink $(BIN)/msgp || true
	${GO_ENV} ${GO} install -mod=mod github.com/tinylib/msgp@$(MSGP_VERSION)
	mv $(BIN)/msgp $(BIN)/msgp-$(MSGP_VERSION)
	ln -s $(BIN)/msgp-$(MSGP_VERSION) $(BIN)/msgp

GOIMPORTS_VERSION := v0.30.0
$(BIN)/goimports-$(GOIMPORTS_VERSION):
	unlink $(BIN)/goimports || true
	$(GO_ENV) ${GO} install golang.org/x/tools/cmd/goimports@$(GOIMPORTS_VERSION)
	mv $(BIN)/goimports $(BIN)/goimports-$(GOIMPORTS_VERSION)
	ln -s $(BIN)/goimports-$(GOIMPORTS_VERSION) $(BIN)/goimports

GOFUMPT_VERSION := v0.7.0
$(BIN)/gofumpt-$(GOFUMPT_VERSION):
	unlink $(BIN)/gofumpt || true
	$(GO_ENV) ${GO} install mvdan.cc/gofumpt@$(GOFUMPT_VERSION)
	mv $(BIN)/gofumpt $(BIN)/gofumpt-$(GOFUMPT_VERSION)
	ln -s $(BIN)/gofumpt-$(GOFUMPT_VERSION) $(BIN)/gofumpt


GQLGEN_VERSION := v0.17.68
$(BIN)/gqlgen-$(GQLGEN_VERSION):
	unlink $(BIN)/gqlgen || true
	$(GO_ENV) ${GO} install github.com/99designs/gqlgen@$(GQLGEN_VERSION)
	mv $(BIN)/gqlgen $(BIN)/gqlgen-$(GQLGEN_VERSION)
	ln -s $(BIN)/gqlgen-$(GQLGEN_VERSION) $(BIN)/gqlgen

.PHONY: generate-proto
generate-proto: ## proto ファイルから Go コードを生成する (差分のみ)
generate-proto: $(BIN)/protoc-gen-gofast-$(PROTOC_GEN_GOFAST_VERSION) $(BIN)/buf-$(BUF_VERSION) generate-deps
	$(MAKE) format-proto
	CI="" $(MAKE) lint-proto
	@for dir in $$(find ./proto/codegen -name "buf.gen.yaml" | xargs -n 1 dirname) ; do \
		echo "in $${dir}"; \
		(cd "$${dir}" && PATH="$(BIN):$(PATH)" $(BIN)/buf generate); \
	done
	@for dir in $$(find . -name "buf.gen.yaml" -not -path "./proto/codegen/*" | xargs -n 1 dirname) ; do \
		echo "in $${dir}"; \
		(cd "$${dir}" && PATH="$(BIN):$(PATH)" $(BIN)/buf generate); \
	done
	for file in $$(find "./go/services" -name "*.pb.go" | xargs grep -l "^type.*interface") ; do \
		if grep -q '//go:generate mockgen' "$${file}"; then \
			continue; \
		fi; \
		TMP_FILE=$$(mktemp) && \
		echo '//go:generate mockgen -destination=./mock/$$GOFILE -package=mock_$$GOPACKAGE -source=$$GOFILE' > $${TMP_FILE} && \
		cat $${file} >> $${TMP_FILE} && \
		cat $${TMP_FILE} > $${file}; \
	done
	for file in $$(find "./protogo" -name "*.pb.go" | xargs grep -l "^type.*interface") ; do \
		if grep -q '//go:generate mockgen' "$${file}"; then \
			continue; \
		fi; \
		TMP_FILE=$$(mktemp) && \
		FILE_NAME=$$(basename $$file) && \
		PKG_NAME="$$(basename $$(dirname $$file))mock" && \
		echo "//go:generate mockgen -destination=./$${PKG_NAME}/$${FILE_NAME} -package=$${PKG_NAME} -source=$${FILE_NAME}" > $${TMP_FILE} && \
		cat $${file} >> $${TMP_FILE} && \
		cat $${TMP_FILE} > $${file}; \
	done
ifndef CI
	$(MAKE) generate
endif

.PHONY: generate
generate: ## go generate を実行する (差分のみ)
generate: generate-deps
	@for dir in $$(find ./go/services -maxdepth 1 -type d | sed '1,1d' | sed 's@./@@') go/pkg; do \
		if [ -n "$$(git diff --name-only origin/main "$${dir}")" ]; then \
			echo "go generate ./$${dir}/..." && \
			PATH="$(BIN):$(PATH)" ${GO_ENV} ${GO} generate "./$${dir}/..." || exit 1; \
		fi; \
	done
	cd ./protogo && PATH="$(BIN):$(PATH)" ${GO_ENV} ${GO} generate ./...
	$(MAKE) fmt


.PHONY: generate-deps
generate-deps: ## go generate に必要なツールをインストールする
generate-deps: $(BIN)/mockgen-$(MOCKGEN_VERSION) $(BIN)/stringer-$(STRINGER_VERSION) $(BIN)/msgp-$(MSGP_VERSION)

.PHONY: format-proto
format-proto: ## proto ファイルをフォーマットする
	@CLANG_FORMAT_VERSION=$$(clang-format --version | grep -oE '[0-9]+' | head -n1); \
	if [ "$${CLANG_FORMAT_VERSION}" -lt 20 ]; then \
		echo "Error: clang-format version 20 or higher is required. Current version: $${CLANG_FORMAT_VERSION}"; \
		exit 1; \
	fi
	clang-format --version
	find ${CURDIR} -name "*.proto" | xargs clang-format -i


.PHONY: lint-proto
lint-proto: ## proto ファイルの lint を実行する
lint-proto: $(BIN)/buf-$(BUF_VERSION)
ifdef CI
	$(BIN)/buf lint | reviewdog -efm="%f:%l:%c:%m" -reporter=github-pr-review -fail-on-error
else
	$(BIN)/buf lint
endif

.PHONY: generate-graphql
generate-graphql: ## GraphQL スキーマから Go コードを生成する
generate-graphql: $(BIN)/gqlgen-$(GQLGEN_VERSION)
	PATH="$(BIN):$(PATH)" $(BIN)/gqlgen generate
	$(MAKE) fmt

.PHONY: fmt
fmt: ## goimports と gofumpt でフォーマットする
fmt: $(BIN)/goimports-$(GOIMPORTS_VERSION) $(BIN)/gofumpt-$(GOFUMPT_VERSION)
	FILES=$$(find ./go -type f -name "*.go" ! -name "*.pb.go" ! -name "*.pb.gw.go" ! -name "*.yo.go") && \
	${GO_ENV} $(BIN)/goimports -local "github.com/kajirita2002" -w $${FILES} && \
	${GO_ENV} gofmt -l -w $${FILES}


.PHONY: list-graphql
list-graphql: ## GraphQL スキーマをリストアップする
list-graphql: $(BIN)/gqlgen-$(GQLGEN_VERSION)
	PATH="$(BIN):$(PATH)" $(BIN)/gqlgen list

.PHONY: list-graphql-types
list-graphql-types: ## GraphQL スキーマの型をリストアップする
list-graphql-types: $(BIN)/gqlgen-$(GQLGEN_VERSION)
	PATH="$(BIN):$(PATH)" $(BIN)/gqlgen list-types