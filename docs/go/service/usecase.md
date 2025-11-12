# Usecase実装ガイドライン

## 1. 概要

`usecase` パッケージは、アプリケーション固有のビジネスルールを実装する責務を負います。ドメイン層のオブジェクト（エンティティ、値オブジェクト）やドメインサービスを利用して、特定のユースケースを実現します。

## 2. 基本原則

- **関心の分離**: Usecaseは、ドメインロジック（どう振る舞うか）と永続化（どう保存するか）を調整する役割を担います。Usecase自体は、具体的な永続化の方法（SQLなど）を知りません。
- **DTOによる入出力**: Usecaseのインターフェースは、プリミティブ型またはDTO（Data Transfer Object）を介してデータを受け渡しします。ドメインモデルを直接公開しません。
- **トランザクション管理**: データベースのトランザクション境界はUsecase層で決定します。`go/pkg/uow` (Unit of Work) パッケージを利用して、複数のリポジトリ操作を単一のトランザクションとしてまとめます。

## 3. CQRS (コマンド・クエリ責務分離)

本プロジェクトでは、状態を変更する**コマンド (Command)**と、状態を取得する**クエリ (Query)**でUsecaseを明確に分離するCQRSパターンを推奨します。

-   **`usecase/command`**: 状態を変更する操作（Create, Update, Delete）を実装します。
-   **`usecase/query`**: 状態を取得する操作（Get, List）を実装します。クエリはRead Model（読み取り専用の最適化されたデータ構造）を返すことがあります。

## 4. 実装ガイドライン

- **インターフェースへの依存**: Usecaseは、`domain/repository` で定義されたリポジトリの**インターフェース**に依存します。具体的な実装には依存しません。
- **コンストラクタ**: `New...Usecase` という命名規則でコンストラクタを実装し、依存するリポジトリを引数で受け取ります。
- **入力の検証**: Usecaseは、受け取ったDTOをドメインモデル（エンティティや値オブジェクト）に変換します。この変換プロセスを通じて、ビジネスルールに基づいた入力値の検証が行われます。

## 5. 実装例: `user/usecase/command/user.go`

```go
package command

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/domain/model"
	"github.com/kajirita2002/sns/go/services/user/domain/repository"
	"github.com/kajirita2002/sns/go/services/user/usecase/dto"
	"github.com/kajirita2002/sns/go/services/user/usecase/mapper"
)

var _ UserCommandUsecase = (*UserUsecaseImpl)(nil)

type UserUsecaseImpl struct {
	userRepository repository.UserRepository
}

func NewUserUsecase(userRepository repository.UserRepository) UserCommandUsecase {
	return &UserUsecaseImpl{
		userRepository: userRepository,
	}
}

func (u *UserUsecaseImpl) CreateUser(ctx context.Context, req *dto.CreateUserRequest) (*dto.CreateUserResponse, error) {
	// 1. DTOをドメインモデルに変換（この過程でバリデーションが行われる）
	user, err := model.NewUser(req.Username, req.Email, req.Bio)
	if err != nil {
		return nil, errcode.New(err)
	}

	// 2. リポジトリを呼び出して永続化
	createdUser, err := u.userRepository.Create(ctx, user)
	if err != nil {
		return nil, errcode.New(err)
	}

	// 3. 結果をDTOに変換して返す
	return &dto.CreateUserResponse{
		User: mapper.ToUserDTOFromDomain(createdUser),
	}, nil
}
```
