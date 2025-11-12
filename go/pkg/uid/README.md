# UID (`uid`) パッケージガイドライン

## 1. 概要

`uid` パッケージは、アプリケーション全体で一意なIDを生成するためのユーティリティを提供します。
標準的なUUID（v4, v5, v7）と、より短い形式のID（Short-UUID, Base58-ShortID）の生成をサポートしています。

## 2. 責務

- 衝突の可能性が極めて低い、一意なIDを生成する。
- 異なるバージョンのUUIDを生成する機能を提供。
- URLセーフで短いIDを生成する機能を提供。
- 生成されたIDのパースとバリデーションを行う。

## 3. 基本的な使い方

### `Generator` の利用

新しいIDを生成する際は、`uid.Generator` を利用するのが推奨される方法です。これにより、将来的にID生成戦略が変更された場合でも、コードの修正を最小限に抑えることができます。

```go
import "github.com/kajirita2002/sns/go/pkg/uid"

// 通常はDIコンテナからジェネレータを取得します
var idGenerator = uid.NewGenerator()

func createNewUser() {
    // UUID v7 (時系列ソート可能) を生成
    userID, err := idGenerator.UUIDV7()
    if err != nil {
        // handle error
    }
    fmt.Printf("New User ID: %s\n", userID.String())

    // Short-UUID (Base57エンコード) を生成
    shortID := idGenerator.ShortUUID()
    fmt.Printf("Short ID for URL: %s\n", shortID)
}
```

### パッケージレベル関数

後方互換性のために、パッケージレベルのヘルパー関数も提供されていますが、新規コードでの使用は非推奨です。

```go
// 非推奨
id := uid.MustGenUUIDV4()
shortID := uid.ShortUUID()
```

## 4. 主要な機能とIDの種類

### `UUID`

標準的な128ビットのUUIDです。

- **`UUIDV4()`**: ランダムなUUIDを生成します。推測不可能性が求められる場合に適しています。
- **`UUIDV7()`**: タイムスタンプベースのUUIDを生成します。時系列でソート可能であり、データベースの主キーなどに適しています。
- **`UUIDV5(namespace, data)`**: 名前空間とデータから決定論的なUUIDを生成します。同じ入力に対して常に同じUUIDが生成されます。
- **`Parse(string)`**: 文字列から `uid.UUID` 型にパースします。
- **`Validate(string)`**: 文字列が有効なUUID形式か検証します。

### `ShortUUID`

UUID v4をBase57でエンコードした、より短くURLセーフなIDです。

- **`ShortUUID()`**: 新しいShort-UUIDを生成します。

### `Base58ShortID` (Sonyflakeベース)

Sonyflakeアルゴリズムをベースにした、時系列でソート可能な短いIDです。

- **`MustGenBase58ShortID()`**: 新しいIDを生成します。内部でpanicする可能性があるため、利用には注意が必要です。
- **`DecodeBase58ShortID(string)`**: IDを構成要素（タイムスタンプ、シーケンス番号、マシンID）に分解します。

## 5. どのIDを使うべきか？

- **データベースの主キー**: `UUIDV7` を推奨します。時系列でソート可能なため、インデックスのパフォーマンス上有利です。
- **外部に公開するリソースID**: `UUIDV4` または `ShortUUID` を推奨します。推測が困難なためセキュリティ上有利です。
- **冪等性キー**: `UUIDV5` を使用して、リクエスト内容から決定論的なIDを生成できます。
- **ログや内部的な追跡ID**: `Base58ShortID` が短い形式で便利ですが、マシンIDに依存する点に注意が必要です。