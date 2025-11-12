# BFF ドメインモデル実装ガイドライン

## 1. 概要

BFF (Backend for Frontend) における `domain/model` パッケージは、BFFサービス内部でデータをやり取りするための一貫したデータ構造を定義する責務を負います。

## 2. ドメインサービスのモデルとの違い

BFFのモデルは、ドメインサービス（例: `user` サービス）のドメインモデルとは役割が異なります。

- **ドメインサービスのモデル**: ビジネスルールや不変条件をカプセル化し、振る舞いを持つリッチなオブジェクトです。
- **BFFのモデル**: 主に**データ転送オブジェクト（DTO）**としての役割を持ちます。バリデーションやビジネスロジックは含みません。下流のgRPCサービスからのレスポンスをマッピングしたり、GraphQLリゾルバがクライアントに返すデータの形状を定義したりするために使用されます。

## 3. 実装ガイドライン

- **単純な構造体**: モデルは、JSONタグを持つ単純なGoの構造体として定義します。
- **ロジックの排除**: バリデーションロジックやビジネスメソッド（`New...` や `Update...` など）は実装しません。これらの責務は下流のドメインサービスが担います。
- **GraphQLスキーマとの対応**: 多くの場合、`domain/model` の構造体は `graphql/schema` で定義されたGraphQLの型と対応関係にあります。ただし、リゾルバ層で最終的にマッピングされるため、完全に一致する必要はありません。
- **ページネーション**: `PageInfo`, `...Connection`, `...Edge` のようなGraphQLのRelayスタイルのページネーションに対応する共通モデルを定義します。

## 4. 実装例: `bff/domain/model/post.go`

```go
package model

// Postはバリデーションやビジネスロジックを持たない単純なデータ構造です。
type Post struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	UserID    string `json:"userId"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`

	// DataLoaderによって解決される関連フィールド
	User *User `json:"user,omitempty"`
}

type Posts []*Post

// PostConnectionはGraphQLのページネーションのための構造です。
type PostConnection struct {
	Edges      []*PostEdge `json:"edges"`
	PageInfo   *PageInfo   `json:"pageInfo"`
	TotalCount int         `json:"totalCount"`
}

type PostEdge struct {
	Node   *Post  `json:"node"`
	Cursor string `json:"cursor"`
}
```
