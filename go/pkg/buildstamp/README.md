# ビルド情報 (`buildstamp`) パッケージガイドライン

## 1. 概要

`buildstamp` パッケージは、Goのバイナリにビルド時の情報（バージョン、コミットハッシュ、ビルド時刻など）を埋め込むための仕組みを提供します。
これにより、実行中のアプリケーションが自身のバージョン情報をログに出力したり、監視システムに公開したりすることが可能になります。

## 2. 責務

- ビルドプロセス中に `-ldflags -X` オプションを通じて、バージョン情報などの値をパッケージ内の変数に設定する。
- 埋め込まれたビルド情報を取得するための関数（`Version()`, `BuildCommitHash()`など）を提供する。

## 3. 基本的な使い方

### ビルドフラグの設定

Goのビルドコマンドを実行する際に、`-ldflags` を使って値を注入します。
CI/CDパイプラインで、ビルド時に動的に値を設定するのが一般的です。

```bash
# MakefileやCIのスクリプトでの使用例

# Gitから情報を取得
BUILD_VERSION    := $(shell git describe --tags --always)
BUILD_BRANCH     := $(shell git rev-parse --abbrev-ref HEAD)
BUILD_TIMESTAMP  := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
BUILD_COMMIT_HASH:= $(shell git rev-parse HEAD)

# ldflagsを組み立てる
LDFLAGS = -ldflags="\
    -X 'github.com/kajirita2002/sns/go/pkg/buildstamp.buildVersion=$(BUILD_VERSION)' \
    -X 'github.com/kajirita2002/sns/go/pkg/buildstamp.buildBranch=$(BUILD_BRANCH)' \
    -X 'github.com/kajirita2002/sns/go/pkg/buildstamp.buildTimestamp=$(BUILD_TIMESTAMP)' \
    -X 'github.com/kajirita2002/sns/go/pkg/buildstamp.buildCommitHash=$(BUILD_COMMIT_HASH)' \
"

# ビルドコマンド
go build $(LDFLAGS) -o my-app ./cmd/my-app
```

### アプリケーションでの利用

アプリケーションの起動時などに、埋め込まれた情報をログに出力します。

```go
import (
    "context"
    "github.com/kajirita2002/sns/go/pkg/buildstamp"
    "github.com/kajirita2002/sns/go/pkg/log"
)

func main() {
    logger := log.New()
    logger.Info(context.Background(), "Application starting",
        log.String("version", buildstamp.Version()),
        log.String("commit", buildstamp.BuildCommitHash()),
        log.String("build_time", buildstamp.BuildTimestamp()),
    )
    // ...
}
```

## 4. 主要な関数

- **`Version() string`**: `v1.2.3` のようなセマンティックバージョニング形式のバージョン文字列を返します。
- **`BuildVersion() string`**: ビルドバージョン全体（例: `service/microservice/v1.2.3`）を返します。
- **`BuildBranch() string`**: ビルドされたGitブランチ名を返します。
- **`BuildTimestamp() string`**: ビルドされた日時（UTC）を返します。
- **`BuildCommitHash() string`**: ビルドされたGitのコミットハッシュを返します。
- **`BuildRepository() string`**: ビルドされたリポジトリのURLを返します。
- **`String() string`**: 主要なビルド情報を整形した単一の文字列を返します。