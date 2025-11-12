# BFF GraphQLリゾルバ実装ガイドライン

## 1. 概要

`interface/resolver` パッケージは、GraphQLリクエストの各フィールドに対応するリゾルバ関数を実装する責務を負います。`gqlgen` によって生成された `generated.go` のインターフェースを満たす形で実装されます。

リゾルバは、GraphQLエンジンのエントリーポイントであり、リクエストの解決フローの起点となります。

## 2. 基本原則

- **薄い層であること (Thin Layer)**: リゾルバはビジネスロジックを一切含みません。その責務は、リクエストに応じて適切なUsecaseやDataLoaderを呼び出し、その結果を返すことに限定されます。
- **Usecaseの利用**: トップレベルのクエリやミューテーション（例: `Query.user`, `Mutation.createPost`）は、対応するUsecaseのメソッドを呼び出します。
- **DataLoaderの利用**: エンティティ間のリレーションを解決するフィールド（例: `Post.author`）では、N+1問題を避けるために必ずDataLoaderを使用します。
- **エラーハンドリング**: UsecaseやDataLoaderから返されたエラーは、何も加工せずにそのまま返却します。エラーの整形やロギングは、`gqlgen` の `ErrorPresenter` ミドルウェアが一元的に行います。

## 3. 実装ガイドライン

- **`resolver.go`**: DIコンテナとしての役割を持ちます。依存するUsecaseなどをフィールドとして保持し、`NewResolver` コンストラクタで注入します。
- **ファイル分割**: `query.go`, `mutation.go`, `user.types.go` のように、GraphQLの型ごと、あるいは操作の種類ごとにファイルを分割してリゾルバを実装します。
- **レシーバ**: 各リゾルバメソッドは、`*Resolver` を埋め込んだ `queryResolver` や `mutationResolver` などのレシーバに紐付けます。

## 4. 実装例

### `bff/interface/resolver/query.go` (Usecaseの利用)

```go
package resolver

import (
	"context"
	"github.com/kajirita2002/sns/go/services/bff/interface/resolver/dto"
)

type queryResolver struct{ *Resolver }

// Userリゾルバは、Usecaseを呼び出してユーザー情報を取得します。
func (r *queryResolver) User(ctx context.Context, id string) (*dto.User, error) {
	// Usecaseのメソッドを呼び出すだけ
	user, err := r.userUsecase.GetUser(ctx, id)
	if err != nil {
		return nil, err // エラーはそのまま返す
	}

	// DTOへの変換（必要であればUsecase層やマッパーで行う）
	return toUserDTO(user), nil
}
```

### `bff/interface/resolver/post.types.go` (DataLoaderの利用)

```go
package resolver

import (
	"context"
	"github.com/kajirita2002/sns/go/services/bff/interface/dataloader"
	"github.com/kajirita2002/sns/go/services/bff/interface/resolver/dto"
)

type postResolver struct{ *Resolver }

// Authorリゾルバは、Postに紐づくUserを取得します。
func (r *postResolver) Author(ctx context.Context, obj *dto.Post) (*dto.User, error) {
	// コンテキストからDataLoaderを取得
	loaders := dataloader.GetLoaders(ctx)
	if loaders == nil {
		return nil, fmt.Errorf("dataloader not found in context")
	}

	// DataLoaderを使ってユーザー情報を取得
	// これにより、複数の投稿の著者情報をまとめて取得できる
	return loaders.UserByID.Load(ctx, obj.AuthorID)
}
```
