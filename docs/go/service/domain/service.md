# ドメインサービス実装ガイドライン

## 1. 概要

`domain/service` パッケージは、特定のエンティティや値オブジェクトに自然に属さない、ドメイン横断的なロジックを配置するためのパッケージです。
ドメインサービスは、ドメイン層における重要な操作をカプセル化します。

## 2. ドメインサービスの役割

ドメインサービスは、以下のような場合に必要となります。

1.  **複数のドメインオブジェクトを伴う操作**:
    - ある操作が、複数のエンティティインスタンスを調整する必要がある場合。
    - 例: `socialgraph` サービスの `FollowService` は、`Follower` と `Followee` という2つの `User` エンティティの関係性を操作し、`FollowEdge` エンティティを生成します。

2.  **エンティティの責務ではないドメインロジック**:
    - 操作の責務をいずれか1つのエンティティに持たせると不自然になる場合。
    - 例: 銀行の送金処理。`Account` エンティティに `transfer` メソッドを持たせることも可能ですが、送金元と送金先の両方のアカウントを操作するため、`MoneyTransferService` のようなドメインサービスとして切り出す方が自然です。

3.  **外部リソースへの依存を伴うドメイン計算**:
    - ドメインロジックの計算に、リポジトリなど外部の状態を問い合わせる必要がある場合。
    - 例: ユーザーのスコアを計算する際に、そのユーザーの投稿数やフォロワー数をリポジトリから取得する必要がある場合。

## 3. 実装ガイドライン

-   **ステートレスであること**:
    - ドメインサービスは状態（フィールド）を持つべきではありません。必要な情報はすべてメソッドの引数として受け取ります。

-   **インターフェースとして定義する**:
    - `domain/service` にはまずインターフェースを定義します。これにより、依存関係逆転の原則（DIP）に従いやすくなります。
    - 実装も同パッケージ内に配置します。

-   **依存関係**:
    - ドメインサービスは、リポジトリや他のドメインサービスの**インターフェース**に依存します。具体的な実装には依存しません。

-   **命名**:
    - サービスが提供する「能力」がわかるような名前を付けます（例: `FollowService`, `UserActivationService`）。

## 4. 実装例

`user` サービスには現在ドメインサービスが存在しないため、`socialgraph` サービスの `FollowService` を例として示します。

`go/services/socialgraph/domain/service/follow.go`:
```go
package service

import (
	"context"
	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/socialgraph/domain/model"
	"github.com/kajirita2002/sns/go/services/socialgraph/domain/repository"
)

// FollowService はフォローに関するドメインロジックを提供します。
type FollowService interface {
	CanFollow(ctx context.Context, actorID, targetID model.UserID) (*model.FollowEdge, error)
	CanUnfollow(ctx context.Context, actorID, targetID model.UserID) (*model.FollowEdge, error)
}

type FollowServiceImpl struct {
	followEdgeRepository repository.FollowEdgeRepository
	userRepository       repository.UserRepository
}

func NewFollowService(followEdgeRepository repository.FollowEdgeRepository, userRepository repository.UserRepository) FollowService {
	return &FollowServiceImpl{followEdgeRepository: followEdgeRepository, userRepository: userRepository}
}

// CanFollow はユーザーが別のユーザーをフォローできるか検証します。
// このロジックは、Userエンティティ単体にも、FollowEdgeエンティティ単体にも属しません。
func (f *FollowServiceImpl) CanFollow(ctx context.Context, actorID, targetID model.UserID) (*model.FollowEdge, error) {
    // 1. 両ユーザーが存在するか確認 (userRepositoryを利用)
	if err := f.validateUsersExist(ctx, actorID, targetID); err != nil {
		return nil, errcode.New(err)
	}
    // 2. 既にフォロー済みでないか確認 (followEdgeRepositoryを利用)
	followEdges, err := f.followEdgeRepository.List(ctx, &repository.ListFollowEdgesParams{
		ActorID:  actorID,
		TargetID: targetID,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	if len(followEdges) > 0 {
		return nil, errcode.NewAlreadyExists("follow edge already exists")
	}
    // 3. 新しいFollowEdgeエンティティを生成
	followEdge, err := model.NewFollowEdge(actorID, targetID)
	if err != nil {
		return nil, errcode.New(err)
	}
	return followEdge, nil
}

// ... CanUnfollow と validateUsersExist の実装
```

## 5. 注意点: ドメインサービス vs アプリケーションサービス（Usecase）

-   **ドメインサービス**:
    - ドメイン層に属します。
    - 純粋なドメインロジックを表現し、ユビキタス言語の一部です。
    - トランザクション管理や、具体的な永続化の方法については関知しません。

-   **アプリケーションサービス（Usecase）**:
    - アプリケーション層に属します。
    - ドメインオブジェクトやドメインサービスを**利用して**、特定のユースケースを実現します。
    - トランザクションの境界を決定したり、リポジトリを介して永続化を調整したりする責務を持ちます。

**原則として、まずはエンティティや値オブジェクトにロジックを配置できないか検討してください。**
安易にドメインサービスを作成すると、エンティティが単なるデータ構造になってしまう「貧血ドメインモデル（Anemic Domain Model）」に陥る危険性があります。
