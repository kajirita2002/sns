# BFF Usecase 実装ガイドライン

## 1. 概要

BFF (Backend for Frontend) における `usecase` パッケージは、GraphQLリゾルバからの要求を受け、データ取得や更新処理のフローを調整（オーケストレーション）する責務を負います。

ドメインサービスのUsecaseがドメインロジックを実行するのに対し、BFFのUsecaseは**ビジネスロジックを持たず**、複数のリポジトリ（下流サービスへのゲートウェイ）を呼び出してデータを組み合わせることに特化します。

## 2. 基本原則

- **オーケストレーションに徹する**: ビジネスルールや複雑な計算は行わず、下流のドメインサービスに処理を委譲します。Usecaseの役割は、どのリポジトリをどの順番で呼び出すかを定義することです。
- **リポジトリインターフェースへの依存**: Usecaseは、`domain/repository` で定義されたインターフェースにのみ依存します。具体的な通信手段（gRPCなど）を意識しません。
- **DTOによる入出力**: リゾルバとのデータのやり取りには、`domain/model` で定義されたDTO（データ転送オブジェクト）を使用します。

## 3. 実装ガイドライン

- **インターフェースと実装**: `usecase` 直下に `PostUsecase` のようなインターフェースを定義し、その実装を `postUsecaseImpl` のように同ファイル内に配置します。
- **コンストラクタ**: `New...Usecase` という命名規則でコンストラクタを実装し、依存するリポジトリインターフェースを引数で受け取ります。
- **メソッド**: GraphQLのクエリやミューテーションと1対1に近い粒度でメソッドを定義します。

## 4. 実装例: `bff/usecase/post.go`

```go
package usecase

import (
	"context"
	"github.com/kajirita2002/sns/go/services/bff/domain/model"
	"github.com/kajirita2002/sns/go/services/bff/domain/repository"
)

// PostUsecase は投稿に関連するユースケースを定義します。
type PostUsecase interface {
	GetPost(ctx context.Context, id string) (*model.Post, error)
	// ... 他のメソッド
}

type postUsecaseImpl struct {
	postRepo repository.PostRepository
}

// NewPostUsecase は新しいPostUsecaseを生成します。
func NewPostUsecase(postRepo repository.PostRepository) PostUsecase {
	return &postUsecaseImpl{
		postRepo: postRepo,
	}
}

// GetPost は指定されたIDの投稿を取得します。
// ビジネスロジックは含まず、リポジトリの呼び出しに徹します。
func (u *postUsecaseImpl) GetPost(ctx context.Context, id string) (*model.Post, error) {
	// リポジトリ（実体はgRPCクライアント）を呼び出す
	return u.postRepo.Get(ctx, id)
}
```
