# 環境 (`env`) パッケージガイドライン

## 1. 概要

`env` パッケージは、アプリケーションが実行されている環境（`local`, `development`, `production`など）を型安全に扱うための定数とユーティリティを提供します。

## 2. 責務

- `Environment` 型を定義し、環境名を定数として提供する。
- 環境名（`development`）とその短縮形（`dev`）の相互変換機能を提供する。
- 特定の環境であるかどうかを判定するためのヘルパーメソッド（`IsDev()`, `IsPrd()`など）を提供する。

## 3. 基本的な使い方

環境変数をパースした後、その環境に応じて処理を分岐させる場合などに使用します。

```go
import (
    "os"
    "github.com/kajirita2002/sns/go/pkg/env"
)

func main() {
    // 環境変数から環境名を取得
    envName := os.Getenv("ABM_ENV") // "development"

    // 文字列から Environment 型に変換
    currentEnv := env.FromName(envName)

    if currentEnv.IsPrd() {
        // 本番環境向けの処理
        fmt.Println("Running in Production mode.")
    } else if currentEnv.IsDev() {
        // 開発環境向けの処理
        fmt.Println("Running in Development mode.")
    } else {
        // ローカルやテスト環境向けの処理
        fmt.Println("Running in a temporary environment.")
    }

    // 短縮形を取得
    fmt.Printf("Short name: %s\n", currentEnv.ShortName()) // "dev"
}
```

## 4. 主要な型と関数

- **`Environment` 型**: 環境名を表す文字列型エイリアス。
- **定数**: `EnvironmentDev`, `EnvironmentPrd`, `EnvironmentLocal`, `EnvironmentLoad`, `EnvironmentTest`。
- **`FromName(s string) Environment`**: 文字列から `Environment` 型を生成します。
- **`FromShortName(s string) Environment`**: 短縮形（`dev`, `prd`など）から `Environment` 型を生成します。
- **`env.String() string`**: `Environment` 型を文字列に変換します。
- **`env.ShortName() string`**: `Environment` 型を短縮形文字列に変換します。
- **`env.IsDev()`, `env.IsPrd()`, `env.IsLocal()` ...**: 特定の環境かどうかを判定する真偽値メソッド。
- **`env.IsTemporary() bool`**: `dev`, `prd`, `load` 以外の環境（`local`, `test`など）であるかどうかを判定します。

```