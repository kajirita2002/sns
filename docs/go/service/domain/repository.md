# リポジトリ実装ガイドライン

## 1. 概要

リポジトリは、ドメインモデルの永続化を抽象化する責務を負います。`domain/repository` で定義されたインターフェースを実装し、具体的なデータストア（本プロジェクトではPostgreSQL）とのやり取りをカプセル化します。

## 2. 基本原則

- **インターフェースの実装**: `domain/repository` に定義されたインターフェースを忠実に実装します。
- **永続化への関心**: リポジトリの関心は、ドメインオブジェクトをどのように永続化し、どのように再構築するかです。ビジネスロジックは含みません。
- **DTOとマッパー**: データベースのテーブル構造に対応したDTO（Data Transfer Object）を `infrastructure/postgres/dto` に定義します。ドメインモデルとDTOの間の変換は `infrastructure/postgres/mapper` が担当します。

## 3. 実装ガイドライン

- **配置場所**: `infrastructure/postgres` パッケージに実装を配置します。
- **`base.go` の活用**: 多くのリポジトリで共通する基本的なCRUD処理は `infrastructure/postgres/base.go` に汎用的に実装されています。各リポジトリは、この `base` 構造体を埋め込むことで、コードの重複を避けます。
- **クエリビルダ**: SQLの組み立てには `squirrel` ライブラリを使用し、SQLインジェクションを防ぎ、可読性の高いコードを維持します。
- **DBコネクション**: Read（参照系）とWrite（更新系）で異なるコネクションプール (`pgxpool.Pool`) を使用し、負荷を分散します。
- **トランザクション**: リポジトリ自身はトランザクションを意識しません。Usecase層から `uow` パッケージ経由で渡されるトランザクションオブジェクト (`pgx.Tx`) を利用します。

## 4. 実装例: `user/infrastructure/postgres/user_repository.go`

```go
package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/domain/model"
	"github.com/kajirita2002/sns/go/services/user/domain/repository"
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres/dto"
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres/mapper"
)

var _ repository.UserRepository = (*UserRepository)(nil)

// UserRepository は base を埋め込む
type UserRepository struct {
	*base[dto.User, *dto.User, dto.Users]
	now func() time.Time
}

func NewUserRepository(read, write *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		base: newBase[dto.User, *dto.User, dto.Users](read, write, "Users", true),
		now:  time.Now,
	}
}

// Get は base の汎用 get メソッドを呼び出し、結果をドメインモデルにマッピングする
func (u *UserRepository) Get(ctx context.Context, id model.UserID) (*model.User, error) {
	userDTO, err := u.base.get(ctx, id.String())
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToUserDomainModel(userDTO), nil
}

// Create はドメインモデルをDTOに変換し、base の汎用 create メソッドを呼び出す
func (u *UserRepository) Create(ctx context.Context, user *model.User) (*model.User, error) {
	userDTO := mapper.ToUserDTO(user)
	createdUser, err := u.base.create(ctx, userDTO)
	if err != nil {
		return nil, err
	}
	return mapper.ToUserDomainModel(createdUser), nil
}

// ... 他のメソッドも同様 ...
```
