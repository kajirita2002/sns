# ベースコンフィグ (`baseconfig`) パッケージガイドライン

## 1. 概要

`baseconfig` パッケージは、アプリケーションの基本的な設定項目を定義する、自動生成されたGoの構造体を提供します。
これらの設定は `proto/baseconfig` ディレクトリ内の `.proto` ファイルから生成され、アプリケーションの起動と挙動に必要な様々なパラメータ（ロギング、トレーシング、プロファイリング、フィーチャーフラグなど）を網羅しています。

**このパッケージのファイルは手動で編集しないでください。** 設定の変更は、対応する `.proto` ファイルを修正し、コードジェネレータを実行することで行います。

## 2. 責務

- アプリケーションの横断的関心事に関する設定項目を型安全なGoの構造体として提供する。
- 設定のデフォルト値を定義する。
- 設定のバリデーションルールを定義する（これも `.proto` ファイルから生成される）。
- 設定値を構造化ログとして出力するための `LogFielder` インターフェースを実装する。

## 3. 構造

`baseconfig` パッケージは、関連する設定ごとに複数のファイルに分かれています。

- **`appcmd.config.gen.go`**: アプリケーション全体のトップレベル設定 (`AppCmdConfig`) を定義します。
- **`logconfig.config.gen.go`**: ロギングに関する設定 (`LogConfig`) を定義します。
- **`traceconfig.config.gen.go`**: 分散トレーシングに関する設定 (`TraceConfig`) を定義します。
- **`profileconfig.config.gen.go`**: プロファイリングに関する設定 (`ProfileConfig`) を定義します。
- **`featureflagconfig.config.gen.go`**: フィーチャーフラグに関する設定 (`FeatureFlagConfig`) を定義します。
- **`postgresconfig.config.gen.go`**: PostgreSQL接続に関する設定 (`PostgresConfig`) を定義します。
- etc...

各 `*.config.gen.go` ファイルには、対応する `*.validation.gen.go`（バリデーションロジック）と `*.log.gen.go`（ロギングロジック）ファイルが付随します。

## 4. 使い方

このパッケージの構造体は、通常 `configloader` パッケージと組み合わせて使用されます。
アプリケーションの起動時に、環境変数やYAMLファイルから設定値を読み込み、`AppCmdConfig` 構造体にマッピングします。

```go
import (
    "github.com/kajirita2002/sns/go/pkg/configloader"
    "github.com/kajirita2002/sns/protogo/baseconfig"
)

func main() {
    ctx := context.Background()

    // AppCmdConfigのインスタンスを作成
    cfg := baseconfig.NewAppCmdConfig()

    // 環境変数とYAMLファイルから設定をロード
    err := configloader.Load(ctx, cfg,
        configloader.WithFile("config/local.yaml"), // config/local.yaml から読み込み
        configloader.WithEnv("ABM_"),             // "ABM_" プレフィックスを持つ環境変数を読み込み
    )
    if err != nil {
        panic(err)
    }

    // ロードされた設定を使ってロガーやトレーサーなどを初期化
    logger := log.New(
        log.WithMinLevel(log.Level(cfg.Log.Level)),
        // ...
    )
    // ...
}
```

`*.config.gen.go` ファイルのヘッダーコメントには、その設定構造体に対応する環境変数の一覧とYAMLの階層構造が記載されており、設定を行う際の参考になります。

## 5. 設定の追加・変更

1. `proto/baseconfig/` ディレクトリ内の適切な `.proto` ファイル（例: `logconfig.proto`）を探して修正するか、新しい `.proto` ファイルを作成します。
2. `Makefile` の `make codegen` のようなコマンドを実行して、Goのコードを再生成します。
3. 生成されたコードが `protogo/baseconfig` ディレクトリに反映されます。
