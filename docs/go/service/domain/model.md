# ドメインモデル実装ガイドライン

## 1. 概要

`domain/model` パッケージは、ドメイン駆動設計（DDD）におけるドメインモデルを実装する責務を負います。
ドメインモデルは、ビジネスのルール、状態、振る舞いを表現するソフトウェアの核心部分です。
このパッケージは、**エンティティ（Entity）**と**値オブジェクト（Value Object）**という2つの主要なビルディングブロックで構成されます。

## 2. 基本原則

- **関心の分離**: ドメインロジックは `domain/model` にカプセル化し、アプリケーションロジック（Usecase）やインフラストラクチャ（DBアクセスなど）から分離します。
- **不変条件の維持**: モデルは常に一貫性のある（正当な）状態を保つ必要があります。不正な状態を持つオブジェクトの生成は許可されません。
- **表現力**: 型やメソッド名は、ビジネスのユビキタス言語を反映し、コードがドキュメントとして機能するように努めます。

## 3. 値オブジェクト (Value Object)

### 3.1 責務

- ドメインの「概念」を表現します（例: ユーザー名、メールアドレス、金額）。
- 自身の値が正当であることを保証する**自己検証**の責務を持ちます。
- 一度生成されたら状態が変わらない**不変（Immutable）**なオブジェクトです。

### 3.2 実装ガイドライン

- プリミティブ型（`string`, `int`など）のエイリアスとして型を定義します。
  ```go
  type Username string
  ```
- `New...` という命名規則のコンストラクタ関数をエクスポートします。
- コンストラクタ関数内でバリデーションロジックを実装し、不正な値の場合は `pkg/errcode` を用いてエラーを返します。
- 値オブジェクトは不変であるため、値を変更するセッターメソッドは公開しません。

### 3.3 実装例: `username.go`

```go
package model

import (
	"regexp"
	"strings"
	"github.com/kajirita2002/sns/go/pkg/errcode"
)

type Username string

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)

func NewUsername(value string) (Username, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return "", errcode.NewInvalidArgument("username is required")
	}

	if !usernameRegex.MatchString(value) {
		return "", errcode.NewInvalidArgument("username can only contain alphanumeric characters and underscores, and be 3-30 characters long")
	}

	return Username(value), nil
}

func (u Username) String() string {
	return string(u)
}
```

## 4. エンティティ (Entity)

### 4.1 責務

- ライフサイクルを通じて一意に識別されるドメインオブジェクトです（例: User, Post）。
- 自身の状態を変更するメソッドを持ち、その操作を通じて**ドメインの不変条件**を維持します。
- 複数の値オブジェクトや他のエンティティへの参照を組み合わせて構成されます。

### 4.2 実装ガイドライン

- 一意な識別子（ID）を持ちます。ID自体も値オブジェクトとして定義します（例: `UserID`）。
- `New...` という命名規則のファクトリ関数をエクスポートし、エンティティの初期状態が正当であることを保証します。
- 状態を変更するメソッド（例: `Update`, `Publish`）を定義し、その内部でビジネスルールを適用します。
- 外部から直接フィールドを変更できないように、フィールドは非公開とし、必要に応じてゲッターメソッドを提供します。

### 4.3 実装例: `user.go`

```go
package model

import "github.com/kajirita2002/sns/go/pkg/errcode"

type User struct {
	ID        UserID
	Username  Username
	Email     Email
	Bio       Bio
	CreatedAt int64
	UpdatedAt int64
}

// NewUser は新しいUserエンティティを生成します。
func NewUser(username, email, bio string) (*User, error) {
	usernameValue, err := NewUsername(username)
	if err != nil {
		return nil, errcode.New(err)
	}

	emailValue, err := NewEmail(email)
	if err != nil {
		return nil, errcode.New(err)
	}

	bioValue, err := NewBio(bio)
	if err != nil {
		return nil, errcode.New(err)
	}

	return &User{
		Username: usernameValue,
		Email:    emailValue,
		Bio:      bioValue,
	}, nil
}

// Update はUserエンティティの状態を変更します。
func (u *User) Update(username, email, bio string) (*User, error) {
	// バリデーションは値オブジェクトのコンストラクタに委譲
	usernameValue, err := NewUsername(username)
	if err != nil {
		return nil, errcode.New(err)
	}
    // ... email, bioも同様

	u.Username = usernameValue
	u.Email = emailValue
	u.Bio = bioValue
	return u, nil
}

// GetID はIDを返します。
func (u *User) GetID() string {
	if u.ID.IsEmpty() {
		return ""
	}
	return u.ID.String()
}
// ... 他のゲッター
```
