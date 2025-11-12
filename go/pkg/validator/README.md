# バリデーター (`validator`) パッケージガイドライン

## 1. 概要

`validator` パッケージは、アプリケーション全体で一貫したデータバリデーション機能を提供します。
主に、`proto` ファイルに定義されたメッセージのバリデーションルールから自動生成されたコードによって利用されることを想定しています。

また、`go-playground/validator` を利用して、タグベースの構造体バリデーションもサポートします。

## 2. 責務

- 文字列、数値、スライス、期間など、様々なデータ型に対するバリデーションヘルパー（`StringValidator`, `NumberValidator` など）を提供する。
- `codegen/validation` モジュールが、`.proto` ファイルのオプションからバリデーションコードを生成する際の基礎となる機能を提供する。
- バリデーションエラーを表現するための統一されたエラー型 (`validator.Error`) を提供する。
- タグが付与されたGoの構造体を検証する機能を提供する。

## 3. 基本的な使い方

### 自動生成されたバリデーションの利用

`.proto` ファイルで `(validate.rules)` オプションを指定すると、`protogo` ディレクトリに `*.validation.gen.go` というファイルが生成されます。
このファイルには `Validate() error` メソッドが実装されており、`configloader` などで自動的に呼び出されます。

**例: `proto/baseconfig/logconfig.proto`**
```protobuf
message LogConfig {
  // ...
  string level = 2 [(validate.rules).string = {in: ["debug", "info", "warn", "error", "fatal"]}];
  string encoder = 3 [(validate.rules).string = {in: ["console", "json", "gcp"]}];
}
```

**生成されたコード: `protogo/baseconfig/logconfig.validation.gen.go`**
```go
func (m *LogConfig) validateFieldRules() error {
	// Validate level field.
	{
		// Validate by validator functions.
		val := validator.NewStringValidator(m.Level)
		if err := val.In("debug", "info", "warn", "error", "fatal"); err != nil {
			return validator.NewError("level", err)
		}
	}
    // ...
}
```

開発者がこの `Validate` メソッドを直接呼び出すことは稀です。

### 手動での構造体バリデーション

`go-playground/validator` のタグが付いた構造体を直接バリデーションすることも可能です。

```go
import "github.com/kajirita2002/sns/go/pkg/validator"

type User struct {
	FirstName string `validate:"required"`
	Age       uint8  `validate:"gte=0,lte=130"`
	Email     string `validate:"required,email"`
}

func processUser(user User) error {
    if err := validator.ValidateTaggedStruct(user); err != nil {
        // バリデーションエラー処理
        return err
    }
    // ...
    return nil
}
```

## 4. 主要なコンポーネント

- **`StringValidator`**: 文字列長の範囲、特定の値との一致、URL形式、IPアドレス形式などを検証します。
- **`NumberValidator[T]`**: 数値の範囲（より大きい、より小さいなど）を検証します。
- **`SliceValidator[T]`**: スライスの要素数、ユニーク制約、特定の値を含むかなどを検証します。
- **`DurationValidator`**: `time.Duration` の範囲を検証します。
- **`Error`**: バリデーションエラーの詳細（対象フィールド、理由など）を保持する構造体です。
- **`ValidateTaggedStruct(v interface{})`**: タグ付き構造体を検証します。