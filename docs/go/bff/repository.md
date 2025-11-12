# BFF リポジトリ実装ガイドライン

## 1. 概要

BFF (Backend for Frontend) における `domain/repository` パッケージは、下流のドメインサービスへのデータアクセスを抽象化する**ゲートウェイ**としての役割を担います。

伝統的なリポジトリパターンがデータベースの永続化を抽象化するのに対し、BFFのリポジトリは**サービス間通信（gRPC）を抽象化**します。

## 2. 基本原則

- **ポートとしてのインターフェース**: このパッケージではインターフェースのみを定義します。これにより、Usecase層は具体的な通信技術（gRPC）から隔離され、テスト容易性が向上します。
- **ドメインサービス単位**: 通常、通信先となるドメインサービスごとにリポジトリインターフェースを定義します（例: `UserRepository`, `PostRepository`）。
- **データ形式**: メソッドのシグネチャは、BFFの内部モデル（`bff/domain/model`）を使用して定義します。Protobufのような具体的な通信プロトコルの型は公開しません。

## 3. 実装ガイドライン

- **配置場所**: `domain/repository` にインターフェースを定義します。
- **メソッド定義**: Usecaseが必要とするデータ操作をメソッドとして定義します。多くの場合、下流サービスのgRPCメソッドと対応しますが、必ずしも1対1である必要はありません。
- **具体的な実装**: このインターフェースの具体的な実装は、`interface/client/grpc` パッケージに配置します。

## 4. 実装例: `bff/domain/repository/user.go`

```go
package repository

import (
	"context"

	"github.com/kajirita2002/sns/go/services/bff/domain/model"
)

// UserRepository は user ドメインサービスへのゲートウェイインターフェースです。
type UserRepository interface {
	// Get は指定されたIDのユーザーを取得します。
	Get(ctx context.Context, id string) (*model.User, error)

	// BatchGet は複数のユーザーをまとめて取得します。
	BatchGet(ctx context.Context, ids []string) (model.Users, error)

	// Create は新しいユーザーを作成します。
	Create(ctx context.Context, user *model.User) (*model.User, error)

	// ... 他のメソッド
}
```
