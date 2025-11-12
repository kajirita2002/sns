# インフラ層 (PostgreSQL) 実装ガイドライン

## 1. 概要

`infrastructure/postgres` パッケージは、`domain/repository` や `usecase/query` で定義されたインターフェース（ポート）を実装する、データ永続化層の具体的な実装です。PostgreSQLとのすべてのやり取りをこの層にカプセル化します。

## 2. 基本原則

- **永続化ロジックの分離**: ビジネスロジック（ドメイン層）やアプリケーションロジック（ユースケース層）から、データアクセスに関する技術的な詳細を完全に分離します。
- **インターフェースへの依存**: このパッケージ内の型（例: `UserRepository`）は、ドメイン層やユースケース層で定義されたインターフェースを実装します。
- **DTOとマッパー**: データベースのテーブルスキーマとドメインモデルは直接対応させません。中間的なデータ構造であるDTO (Data Transfer Object) を介してやり取りを行い、その変換は `mapper` が担当します。

## 3. 主要コンポーネントと責務

### 3.1. Repository / Reader
- **Repository (`user_repository.go`)**: 主に書き込み系（Create, Update, Delete）の操作を担当します。`domain/repository` のインターフェースを実装します。
- **Reader (`user_reader.go`, `user_profile_reader.go`)**: CQRSにおける参照系の操作を担当します。`usecase/query` のインターフェースを実装し、多くの場合Read-ReplicaのDBコネクションを使用します。複雑なJOINを含む読み取り専用のクエリを構築することもあります。

### 3.2. DTO (`dto/`)
- `dto/user.go` のように、データベースのテーブルスキーマと1対1で対応する構造体を定義します。
- この構造体は、`base.go` の汎用ロジックで利用される `Entity` インターフェースを実装し、フィールド名や値を取得するメソッドを提供します。

### 3.3. Mapper (`mapper/`)
- ドメインモデル（またはリードモデル）とDTOの間の相互変換ロジックを実装します。
- `ToUserDTO` (Model -> DTO) や `ToUserDomainModel` (DTO -> Model) のような命名規則で関数を定義します。

### 3.4. Base Repository (`base.go`)
- ジェネリクスを利用して、多くのリポジトリで共通する基本的なCRUD処理（`create`, `get`, `update`, `delete`, `list`など）を汎用的に実装します。
- 各リポジトリは、この `base` 構造体を埋め込むことで、コードの重複を避け、実装を簡潔に保ちます。
- `uow` パッケージと連携し、コンテキストにトランザクションが存在すればそれを利用し、なければコネクションプールから接続を取得します。

### 3.5. Row Scanner (`postgres.go`)
- `pgx` の `Scan` 機能を拡張し、リフレクションを用いてDBのカラム名と構造体のフィールド名を自動でマッピングします。これにより、`Scan` 時にフィールドの順序を気にする必要がなくなります。

## 4. 実装フローとガイドライン

1.  **DTOの定義**: `dto/` に、対応するDBテーブルの構造を持つGoの構造体を定義します。
2.  **Mapperの作成**: `mapper/` に、ドメインモデルとDTOを相互に変換する関数を作成します。
3.  **Repository/Readerの実装**: `infrastructure/postgres` 直下に、インターフェースを実装する構造体を作成します。
    -   単純なCRUD操作であれば、`base` のメソッドを呼び出し、必要に応じてマッパーで型変換を行います。
    -   複雑なクエリが必要な場合は、`squirrel` を用いてSQLを構築し、`base` が持つ `readQuery` や `writeQuery` などの低レベルなメソッドを直接呼び出します。

## 5. 実装例: `user_repository.go`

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

// UserRepositoryがrepository.UserRepositoryインターフェースを実装することを保証
var _ repository.UserRepository = (*UserRepository)(nil)

// UserRepositoryは汎用的なbaseリポジトリを埋め込む
type UserRepository struct {
	*base[dto.User, *dto.User, dto.Users]
	now func() time.Time
}

// NewUserRepositoryは依存性を注入してUserRepositoryを生成する
func NewUserRepository(read, write *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		base: newBase[dto.User, *dto.User, dto.Users](read, write, "Users", true),
		now:  time.Now,
	}
}

// CreateはドメインモデルをDTOに変換し、baseの汎用メソッドを呼び出す
func (u *UserRepository) Create(ctx context.Context, user *model.User) (*model.User, error) {
	userDTO := mapper.ToUserDTO(user)
	createdUser, err := u.base.create(ctx, userDTO)
	if err != nil {
		return nil, err
	}
	// 結果をドメインモデルに変換して返す
	return mapper.ToUserDomainModel(createdUser), nil
}

// ... 他のメソッド実装 ...
```
