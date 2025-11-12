# 設定ローダー (`configloader`) パッケージガイドライン

## 1. 概要

`configloader` パッケージは、アプリケーションの設定を様々なソース（環境変数、YAMLファイルなど）からGoの構造体に読み込むための、シンプルで柔軟な方法を提供します。

## 2. 責務

- 指定されたGoの構造体のフィールドに、環境変数やYAMLファイルから値をマッピングする。
- 複数の設定ソースを組み合わせて、優先順位に基づいて設定を上書きする。
- 構造体に定義された `Validate()` メソッドを自動的に呼び出し、設定値の妥当性を検証する。

## 3. 基本的な使い方

`configloader.Load` 関数を使用して設定を読み込みます。`configloader.WithFile` や `configloader.WithEnv` などのオプションを指定することで、読み込み元をカスタマイズできます。

```go
package main

import (
    "context"
    "fmt"

    "github.com/kajirita2002/sns/go/pkg/configloader"
    "github.com/kajirita2002/sns/protogo/baseconfig"
)

func main() {
    ctx := context.Background()

    // 設定を格納するための構造体のインスタンスを作成
    // 通常は protogo/baseconfig から自動生成されたものを使用する
    cfg := baseconfig.NewAppCmdConfig()

    // configloader.Load を使って設定を読み込む
    err := configloader.Load(ctx, cfg,
        // 1. config/local.yaml ファイルから設定を読み込む
        configloader.WithFile("config/local.yaml"),

        // 2. "ABM_" プレフィックスを持つ環境変数から設定を読み込む
        //    同じ設定項目がある場合、後から読み込んだもので上書きされる
        configloader.WithEnv("ABM_"),
    )

    if err != nil {
        panic(fmt.Sprintf("failed to load configuration: %v", err))
    }

    // 読み込まれた設定を利用
    fmt.Printf("Service Name: %s\n", cfg.Name)
    fmt.Printf("Log Level: %s\n", cfg.Log.Level)
}
```

## 4. 主要な機能

### `Load[C any](ctx, c *C, opts ...Option)`

設定を `c` で指定された構造体に読み込みます。`C` はジェネリクスで、任意の構造体のポインタ型を指定できます。

### オプション

- **`WithFile(filePath string)`**: 指定されたパスのYAMLファイルから設定を読み込みます。
- **`WithReader(reader io.Reader)`**: `io.Reader` からYAML形式の設定を読み込みます。テストなどで便利です。
- **`WithEnv(envPrefix string)`**: 指定されたプレフィックスを持つ環境変数から設定を読み込みます。構造体のフィールド名とネスト構造に基づいて、対応する環境変数名（例: `ABM_LOG_LEVEL`）が自動的に解決されます。
- **`WithoutValidation()`**: 読み込み後の自動バリデーションを無効にします。構造体が `Validate() error` メソッドを持つ場合、`Load` 関数はデフォルトでそのメソッドを呼び出します。

### 優先順位

`Load` 関数に渡されたオプションは、指定された順序で処理されます。後から処理されたソースに同じ設定項目が存在する場合、その値で上書きされます。
上記の例では、まず `config/local.yaml` が読み込まれ、その後に環境変数が読み込まれるため、環境変数で指定された値が優先されます。