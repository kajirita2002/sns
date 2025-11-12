# BFF gRPCクライアント実装ガイドライン

## 1. 概要

`interface/client/grpc` パッケージは、`domain/repository` で定義されたインターフェース（ポート）を実装する**アダプター**としての責務を負います。

具体的には、gRPCクライアントを用いて下流のドメインサービスと通信し、送受信されるデータをBFFの内部モデル（`bff/domain/model`）とProtobufメッセージとの間で相互に変換（マッピング）します。

## 2. 基本原則

- **インターフェースの実装**: `domain/repository` のインターフェースを実装します。
- **通信の詳細のカプセル化**: gRPCの呼び出し、エラーハンドリング、コンテキストへのメタデータ付与など、通信に関する具体的な処理をこの層にカプセル化します。
- **データマッピング**: `mapper` サブパッケージを作成し、BFFの内部モデルとProtobufメッセージの変換ロジックを分離します。

## 3. 実装ガイドライン

- **構造体**: `PostService` のように、gRPCクライアントをフィールドに持つ構造体を定義します。
- **コンストラクタ**: `New...ServiceClient` という命名規則でコンストラクタを実装し、生成済みのgRPCクライアントを引数で受け取ります。
- **エラーハンドリング**: gRPCクライアントから返されたエラーは、`pkg/errcode` を用いてラップし、Usecase層に伝播させます。
- **マッパー**: `mapper` パッケージには、`ToPost` (Protobuf -> モデル) や `ToPostDTO` (モデル -> Protobuf) のような変換関数を実装します。

## 4. 実装例

### `bff/interface/client/grpc/post.go`

```go
package grpc

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/bff/domain/model"
	"github.com/kajirita2002/sns/go/services/bff/domain/repository"
	"github.com/kajirita2002/sns/go/services/bff/interface/client/grpc/mapper"
	"github.com/kajirita2002/sns/protogo/post/postgrpc"
)

var _ repository.PostRepository = (*PostService)(nil)

type PostService struct {
	client postgrpc.PostServiceClient
}

func NewPostServiceClient(client postgrpc.PostServiceClient) repository.PostRepository {
	return &PostService{
		client: client,
	}
}

func (p *PostService) Get(ctx context.Context, id string) (*model.Post, error) {
	// gRPCリクエストを作成して送信
	resp, err := p.client.GetPost(ctx, &postgrpc.GetPostRequest{Id: id})
	if err != nil {
		return nil, errcode.New(err)
	}
	// mapperを使ってレスポンスを内部モデルに変換
	return mapper.ToPost(resp.Post), nil
}
```

### `bff/interface/client/grpc/mapper/post.go`

```go
package mapper

import (
	"github.com/samber/lo"

	"github.com/kajirita2002/sns/go/services/bff/domain/model"
	"github.com/kajirita2002/sns/protogo/post/postgrpc"
)

// ToPost はProtobufメッセージをBFFの内部モデルに変換します。
func ToPost(post *postgrpc.Post) *model.Post {
	return &model.Post{
		ID: post.Id,
        // ... 他のフィールドのマッピング
	}
}
```
