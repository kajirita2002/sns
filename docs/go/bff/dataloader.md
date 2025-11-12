# BFF DataLoader実装ガイドライン

## 1. 概要

`interface/dataloader` パッケージは、GraphQLで頻発する **N+1問題** を解決するためのDataLoaderパターンを実装します。

GraphQLでは、ネストしたフィールドを解決するために、個別のリゾルバが次々と呼び出されます。例えば、投稿リストの各投稿に紐づくユーザー情報を取得しようとすると、投稿の数だけユーザー取得のgRPCコールが発生してしまいます。DataLoaderは、これらの呼び出しを短期間（例: 10ミリ秒）だけ収集・バッチ化し、単一のgRPCコール（例: `BatchGetUsers`）にまとめてから実行することで、パフォーマンスを大幅に改善します。

## 2. 基本原則

- **N+1問題の解決**: DataLoaderの唯一の目的は、データ取得のN+1問題を解決することです。
- **リクエストスコープ**: DataLoaderのインスタンスと内部キャッシュは、単一のGraphQLリクエストのライフサイクル内でのみ有効です。リクエストごとに新しいインスタンスを生成する必要があります。
- **バッチ処理**: DataLoaderの核となるのは、複数のキー（例: ユーザーIDのリスト）を一度に受け取り、まとめて処理するバッチ関数です。

## 3. 実装ガイドライン

- **`LoaderFactory`**: gRPCクライアントなどの依存関係を保持し、リクエストごとに新しい `Loaders` を生成するためのファクトリを実装します。
- **`Loaders` 構造体**: アプリケーションで利用するすべてのDataLoaderインスタンスを保持する構造体を定義します。
- **バッチ関数**: `batchGetUsers` のように、キーのスライスを受け取り、対応する結果のスライスを返すバッチ関数を実装します。**キーと結果の順序は必ず一致させる必要があります。**
- **ミドルウェア**: HTTPリクエストを受け取る際に、`LoaderFactory` を使って `Loaders` を生成し、それをコンテキストに格納するミドルウェアを実装します。これにより、リゾルバはコンテキストからDataLoaderを安全に取得できます。

## 4. 実装例: `bff/interface/dataloader/loader.go`

```go
package dataloader

import (
	"context"
	"fmt"
	"time"

	"github.com/graph-gophers/dataloader/v7"
	userpb "github.com/kajirita2002/sns/protogo/user/v1"
)

// LoaderFactory は依存性を保持します。
type LoaderFactory struct {
	userClient userpb.UserServiceClient
}

// Loaders はリクエストスコープのローダーを保持します。
type Loaders struct {
	UserByID *dataloader.Loader[string, *model.User]
}

// NewLoaders はリクエストごとに新しいローダーを生成します。
func (f *LoaderFactory) NewLoaders() *Loaders {
	return &Loaders{
		UserByID: dataloader.NewBatchedLoader(
			f.batchGetUsers, // バッチ関数
			dataloader.WithBatchCapacity[string, *model.User](100),
			dataloader.WithWait[string, *model.User](10*time.Millisecond),
		),
	}
}

// batchGetUsers は複数のユーザーIDを受け取り、まとめてユーザー情報を取得します。
func (f *LoaderFactory) batchGetUsers(ctx context.Context, ids []string) []*dataloader.Result[*model.User] {
	results := make([]*dataloader.Result[*model.User], len(ids))

	// gRPCのBatchGetUsersを呼び出す
	resp, err := f.userClient.BatchGetUsers(ctx, &userpb.BatchGetUsersRequest{Ids: ids})
	if err != nil {
		for i := range results {
			results[i] = &dataloader.Result[*model.User]{Error: err}
		}
		return results
	}

	// 結果をIDをキーにしたマップに変換
	userMap := make(map[string]*model.User)
	for _, pbUser := range resp.Users {
		userMap[pbUser.Id] = pbUserToModel(pbUser) // マッパー関数
	}

	// 元のIDの順序に合わせて結果を格納する
	for i, id := range ids {
		if user, ok := userMap[id]; ok {
			results[i] = &dataloader.Result[*model.User]{Data: user}
		} else {
			results[i] = &dataloader.Result[*model.User]{Error: fmt.Errorf("user not found: %s", id)}
		}
	}

	return results
}

// ... コンテキスト経由でローダーを渡すためのヘルパー関数 ...
```
