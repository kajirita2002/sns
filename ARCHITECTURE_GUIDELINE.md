# SNSプロジェクト アーキテクチャガイドライン

## 1. 概要

本ガイドラインは、Go言語によるSNSプロジェクトのアーキテクチャ指針を定めたものです。
Domain-Driven Design（DDD）とClean Architectureの原則に基づき、保守性と拡張性を重視した設計を行います。

本プロジェクトは、**マイクロサービスアーキテクチャ**を採用しています。主要なコンポーネントは以下の通りです。

-   **BFF (Backend for Frontend) サービス**:
    -   クライアント（フロントエンド）からの唯一のエントリポイント。
    -   GraphQL APIを提供し、クライアントの要求に応じて各ドメインサービスから情報を集約・整形します。
    -   ビジネスロジックは持たず、プロトコル変換とデータのアグリゲーションに責務を特化します。
-   **ドメインサービス**:
    -   `user`, `post`, `socialgraph` など、特定のビジネスドメインに責務を持つサービス群。
    -   gRPC APIを内部向けに提供します。
    -   各サービスは独立したデータベースを所有します。

## 2. アーキテクチャ原則

### 2.1 基本原則

#### 必須原則
- **ドメインファースト**: ビジネスロジックをドメイン層に集中
- **依存性逆転**: 外側から内側への依存のみ許可
- **クリーンアーキテクチャ**: 依存関係の方向を一定に保ち、ビジネスロジックをフレームワークやインフラストラクチャから分離します。
- **ドメイン駆動設計 (DDD)**: 各ドメインサービスは、ドメインモデルを中心に設計されます。
- **スキーマファースト開発**: APIの仕様（GraphQLスキーマ、Protobuf定義）を最初に設計し、それに基づいてコードを自動生成・実装します。
- **境界づけられたコンテキスト**: サービス間の明確な境界設定
- **ユビキタス言語**: 型システムを活用したドメイン知識の表現x
- **横断的関心事の共通化**: ロギング、トレーシング、設定管理などの共通機能は `go/pkg` パッケージに集約し、全サービスで再利用します。

#### 禁止事項
- ❌ ドメイン層が他層に依存すること
- ❌ 循環依存の発生
- ❌ ビジネスロジックのインフラ層への漏れ
- ❌ 異なるコンテキスト間の直接参照

## 3. プロジェクト構造

### 3.1 ルートディレクトリ構造

```
go/
├── cmd/           # アプリケーションエントリポイント
├── config/        # グローバル設定
├── pkg/           # 共有ユーティリティ
├── services/      # マイクロサービス
└── docs/          # アーキテクチャドキュメント
```

### 3.2 サービス内部構造

```
services/<service-name>/
├── cmd/           # サービスエントリポイント
│   └── server/    # サーバー起動設定
├── config/        # サービス固有設定
├── domain/        # ドメイン層（ビジネスロジック）
├── usecase/       # ユースケース層（アプリケーションロジック）
├── interface/     # インターフェース層（外部接続）
└── infrastructure/# インフラストラクチャ層（技術実装）
```

## 4. レイヤードアーキテクチャ

各サービスは、クリーンアーキテクチャに基づいた以下の4層構造を基本とします。

### 4.1 Domain Layer（ドメイン層）

#### 責務
-   ビジネスの核となるルールとエンティティを定義します。
-   他のレイヤーに依存しません。
-   ビジネスルールとドメイン知識の表現
-   エンティティとValue Objectの定義
-   ドメインサービスの実装
-   リポジトリインターフェースの定義

#### ディレクトリ構造
```
domain/
├── model/
│   ├── <entity>.go           # エンティティ定義
│   ├── <entity>_id.go        # ID Value Object
│   └── <value_object>.go     # その他Value Object
├── repository/
│   ├── <entity>_repository.go # リポジトリインターフェース
│   └── <entity>_params.go    # 検索パラメータ
├── service/
│   └── <entity>_service.go   # ドメインサービス
└── event/
    └── <entity>_events.go    # ドメインイベント
```

#### 命名規則

##### エンティティ
- **推奨**: 単数形のビジネス名称（`post.go`, `user.go`）
- **非推奨**: 複数形（`posts.go`）、技術用語（`record.go`）

##### Value Object
- **推奨**: 具体的な値の名称（`email.go`, `title.go`）
- **非推奨**: 汎用的な名前（`string_vo.go`, `value.go`）

##### リポジトリインターフェース
- **推奨**: `<Entity>Repository`（`PostRepository`）
- **非推奨**: `<Entity>Repo`, `<Entity>DAO`

#### 実装ルール

##### DO（推奨）
✅ Value Objectにはバリデーションロジックを含める
✅ エンティティは必ずIDを持つ
✅ ビジネスメソッドをエンティティに実装
✅ リポジトリはインターフェースとして定義
✅ ドメインイベントで状態変更を通知

##### DON'T（非推奨）
❌ ドメイン層でフレームワーク依存のコードを書く
❌ ドメインモデルに永続化ロジックを含める
❌ 技術的な詳細（SQL、JSON タグ等）を含める
❌ 外部サービスへの直接依存

#### Value Object実装例: `username.go`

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

#### Entity実装例: `user.go`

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

#### ドメインサービス実装例: `follow.go`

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

#### 注意点: ドメインサービス vs アプリケーションサービス（Usecase）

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

### 4.2 Usecase Layer（ユースケース層）

#### 責務
-   アプリケーション固有のビジネスロジックを実装します。
-   Domain Layerのエンティティやリポジトリインターフェースを利用して、ユースケースを実現します。
-   ドメインオブジェクトの調整
-   トランザクション管理
-   外部サービスとの連携調整

#### ディレクトリ構造
```
usecase/
├── <entity>_usecase.go      # ユースケース実装
├── usecase.go               # インターフェース定義
├── dto/
│   └── <entity>_dto.go      # データ転送オブジェクト
├── mapper/
│   └── <entity>_mapper.go   # DTO-ドメイン変換
└── mock/
    └── usecase.go           # モック（自動生成）
```

#### CQRS (コマンド・クエリ責務分離)

本プロジェクトでは、状態を変更する**コマンド (Command)**と、状態を取得する**クエリ (Query)**でUsecaseを明確に分離するCQRSパターンを推奨します。

-   **`usecase/command`**: 状態を変更する操作（Create, Update, Delete）を実装します。
-   **`usecase/query`**: 状態を取得する操作（Get, List）を実装します。クエリはRead Model（読み取り専用の最適化されたデータ構造）を返すことがあります。

#### 命名規則

##### ユースケース
- **推奨**: `<Entity>Usecase` インターフェース
- **推奨**: `<Entity>UsecaseImpl` 実装
- **非推奨**: `<Entity>Service`, `<Entity>Handler`

##### DTO
- **推奨**: `<Action><Entity>Request/Response`
- **例**: `CreatePostRequest`, `GetUserResponse`
- **非推奨**: 省略形（`CreatePostReq`）

#### 実装ルール

##### DO（推奨）
✅ 1ユースケース = 1ユーザーストーリー
✅ リクエスト/レスポンスにDTOを使用
✅ エラーハンドリングの統一
✅ ドメインサービスの呼び出し調整
✅ 複数リポジトリの協調

##### DON'T（非推奨）
❌ ビジネスロジックの実装
❌ 直接的なSQL操作
❌ ドメインモデルを外部に露出
❌ 複雑な条件分岐（ドメインに移動）

#### 実装例: `user/usecase/command/user.go`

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

### 4.3 Interface Adapter Layer（インターフェース層）

#### 責務
-   Usecaseと外部の世界（UI, Web, DB）との間のデータ変換を行います。
-   外部との通信インターフェース
-   プロトコル変換
-   入力検証
-   エラーレスポンス変換

#### ディレクトリ構造
```
interface/
├── handler/
│   ├── grpc/
│   │   ├── grpc.go              # gRPCサーバー実装
│   │   └── <entity>_handler.go  # エンティティ別ハンドラ
│   └── http/
│       ├── router.go            # ルーティング設定
│       └── <entity>_handler.go  # RESTハンドラ
├── client/
│   └── <service>_client.go      # 外部サービスクライアント
└── middleware/
    └── <name>_middleware.go     # ミドルウェア
```

#### 命名規則

##### ハンドラ
- **推奨**: `<Entity>Handler` 構造体
- **推奨**: メソッドは動詞から開始（`CreatePost`, `GetUser`）
- **非推奨**: 冗長な名前（`PostHandlerService`）

#### 実装ルール

##### DO（推奨）
✅ プロトコル固有のエラー変換
✅ 基本的な入力検証
✅ ロギング・メトリクスの計測
✅ 認証・認可のチェック
✅ リクエスト/レスポンスの変換

##### DON'T（非推奨）
❌ ビジネスロジックの実装
❌ 直接的なドメインモデル操作
❌ トランザクション管理
❌ 複雑なバリデーション（ドメインで実施）

#### gRPCハンドラ実装例: `user/interface/handler/grpc/user.go`

```go
package grpc

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/usecase/dto"
	"github.com/kajirita2002/sns/protogo/user/usergrpc"
)

// ... Service構造体とNewServiceコンストラクタ ...

func (s *Service) CreateUser(ctx context.Context, req *usergrpc.CreateUserRequest) (*usergrpc.CreateUserResponse, error) {
	// 1. リクエストのバリデーション
	if req == nil {
		return nil, errcode.NewInvalidArgument("request is required")
	}

	// 2. Usecaseの呼び出し (入力はDTO)
	resp, err := s.userCommand.CreateUser(ctx, &dto.CreateUserRequest{
		Username: req.Username,
		Email:    req.Email,
		Bio:      req.Bio,
	})
	if err != nil {
		return nil, errcode.New(err) // エラーはそのまま返す
	}

	// 3. 結果をProtobufメッセージに変換して返す
	return &usergrpc.CreateUserResponse{
		User: toUser(resp.User),
	}, nil
}

// toUser はDTOをProtobufメッセージに変換する
func toUser(user *dto.User) *usergrpc.User {
	if user == nil {
		return nil
	}
	return &usergrpc.User{
		Id:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Bio:      user.Bio,
	}
}
```

### 4.4 Frameworks & Drivers Layer（インフラストラクチャ層）

#### 責務
-   フレームワーク、データベース、Webサーバーなどの具体的なツール群。
-   技術的な実装詳細
-   外部システムとの接続
-   永続化の実装
-   外部APIクライアント

#### ディレクトリ構造
```
infrastructure/
├── postgres/
│   ├── <entity>_repository.go   # リポジトリ実装
│   ├── base.go                  # 共通処理
│   ├── dto/
│   │   └── <entity>.go          # DBモデル
│   └── mapper/
│       └── <entity>_mapper.go   # DB-ドメイン変換
├── redis/
│   └── cache.go                 # キャッシュ実装
└── external/
    └── <service>_client.go      # 外部API実装
```

#### 命名規則

##### リポジトリ実装
- **推奨**: `<Entity>Repository` 構造体
- **推奨**: 技術名を含むパッケージ名（`postgres`, `redis`）
- **非推奨**: 汎用的な名前（`db`, `storage`）

##### DBモデル
- **推奨**: `<Entity>DTO` 構造体
- **推奨**: テーブル名と一致させる
- **非推奨**: ドメインモデルと同じ名前

#### 実装ルール

##### DO（推奨）
✅ リポジトリインターフェースの実装
✅ トランザクション処理
✅ コネクションプーリング
✅ エラーの適切な変換
✅ SQLインジェクション対策

##### DON'T（非推奨）
❌ ビジネスロジックの混入
❌ ドメインモデルへの技術依存の追加
❌ 他のインフラストラクチャへの直接依存
❌ グローバル変数でのDB接続管理

#### PostgreSQL実装例: `user/infrastructure/postgres/user_repository.go`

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

依存関係は常に外側から内側（`Frameworks` -> `Interface` -> `Usecase` -> `Domain`）に向かいます。

## 5. BFF (Backend for Frontend) アーキテクチャ

BFFサービスは、フロントエンド専用のバックエンドAPIとして、GraphQLを通じて複数のドメインサービスを集約します。

### 5.1 BFF Domain Model

#### 責務
BFFのモデルは、ドメインサービスのモデルとは役割が異なります。

- **ドメインサービスのモデル**: ビジネスルールや不変条件をカプセル化し、振る舞いを持つリッチなオブジェクトです。
- **BFFのモデル**: 主に**データ転送オブジェクト（DTO）**としての役割を持ちます。バリデーションやビジネスロジックは含みません。下流のgRPCサービスからのレスポンスをマッピングしたり、GraphQLリゾルバがクライアントに返すデータの形状を定義したりするために使用されます。

#### 実装ガイドライン

- **単純な構造体**: モデルは、JSONタグを持つ単純なGoの構造体として定義します。
- **ロジックの排除**: バリデーションロジックやビジネスメソッド（`New...` や `Update...` など）は実装しません。これらの責務は下流のドメインサービスが担います。
- **GraphQLスキーマとの対応**: 多くの場合、`domain/model` の構造体は `graphql/schema` で定義されたGraphQLの型と対応関係にあります。ただし、リゾルバ層で最終的にマッピングされるため、完全に一致する必要はありません。
- **ページネーション**: `PageInfo`, `...Connection`, `...Edge` のようなGraphQLのRelayスタイルのページネーションに対応する共通モデルを定義します。

#### 実装例: `bff/domain/model/post.go`

```go
package model

// Postはバリデーションやビジネスロジックを持たない単純なデータ構造です。
type Post struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	UserID    string `json:"userId"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`

	// DataLoaderによって解決される関連フィールド
	User *User `json:"user,omitempty"`
}

type Posts []*Post

// PostConnectionはGraphQLのページネーションのための構造です。
type PostConnection struct {
	Edges      []*PostEdge `json:"edges"`
	PageInfo   *PageInfo   `json:"pageInfo"`
	TotalCount int         `json:"totalCount"`
}

type PostEdge struct {
	Node   *Post  `json:"node"`
	Cursor string `json:"cursor"`
}
```

### 5.2 BFF Repository

BFF における `domain/repository` パッケージは、下流のドメインサービスへのデータアクセスを抽象化する**ゲートウェイ**としての役割を担います。

#### 実装ガイドライン

- **ポートとしてのインターフェース**: このパッケージではインターフェースのみを定義します。これにより、Usecase層は具体的な通信技術（gRPC）から隔離され、テスト容易性が向上します。
- **ドメインサービス単位**: 通常、通信先となるドメインサービスごとにリポジトリインターフェースを定義します（例: `UserRepository`, `PostRepository`）。
- **データ形式**: メソッドのシグネチャは、BFFの内部モデル（`bff/domain/model`）を使用して定義します。Protobufのような具体的な通信プロトコルの型は公開しません。

#### 実装例: `bff/domain/repository/user.go`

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

### 5.3 BFF gRPCクライアント

`interface/client/grpc` パッケージは、`domain/repository` で定義されたインターフェース（ポート）を実装する**アダプター**としての責務を負います。

#### 実装ガイドライン

- **インターフェースの実装**: `domain/repository` のインターフェースを実装します。
- **通信の詳細のカプセル化**: gRPCの呼び出し、エラーハンドリング、コンテキストへのメタデータ付与など、通信に関する具体的な処理をこの層にカプセル化します。
- **データマッピング**: `mapper` サブパッケージを作成し、BFFの内部モデルとProtobufメッセージの変換ロジックを分離します。

#### 実装例: `bff/interface/client/grpc/post.go`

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

### 5.4 BFF Usecase

BFF における `usecase` パッケージは、GraphQLリゾルバからの要求を受け、データ取得や更新処理のフローを調整（オーケストレーション）する責務を負います。

#### 実装ガイドライン

- **オーケストレーションに徹する**: ビジネスルールや複雑な計算は行わず、下流のドメインサービスに処理を委譲します。Usecaseの役割は、どのリポジトリをどの順番で呼び出すかを定義することです。
- **リポジトリインターフェースへの依存**: Usecaseは、`domain/repository` で定義されたインターフェースにのみ依存します。具体的な通信手段（gRPCなど）を意識しません。
- **DTOによる入出力**: リゾルバとのデータのやり取りには、`domain/model` で定義されたDTO（データ転送オブジェクト）を使用します。

#### 実装例: `bff/usecase/post.go`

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

### 5.5 BFF DataLoader

`interface/dataloader` パッケージは、GraphQLで頻発する **N+1問題** を解決するためのDataLoaderパターンを実装します。

#### 基本原則

- **N+1問題の解決**: DataLoaderの唯一の目的は、データ取得のN+1問題を解決することです。
- **リクエストスコープ**: DataLoaderのインスタンスと内部キャッシュは、単一のGraphQLリクエストのライフサイクル内でのみ有効です。リクエストごとに新しいインスタンスを生成する必要があります。
- **バッチ処理**: DataLoaderの核となるのは、複数のキー（例: ユーザーIDのリスト）を一度に受け取り、まとめて処理するバッチ関数です。

#### 実装ガイドライン

- **`LoaderFactory`**: gRPCクライアントなどの依存関係を保持し、リクエストごとに新しい `Loaders` を生成するためのファクトリを実装します。
- **`Loaders` 構造体**: アプリケーションで利用するすべてのDataLoaderインスタンスを保持する構造体を定義します。
- **バッチ関数**: `batchGetUsers` のように、キーのスライスを受け取り、対応する結果のスライスを返すバッチ関数を実装します。**キーと結果の順序は必ず一致させる必要があります。**
- **ミドルウェア**: HTTPリクエストを受け取る際に、`LoaderFactory` を使って `Loaders` を生成し、それをコンテキストに格納するミドルウェアを実装します。これにより、リゾルバはコンテキストからDataLoaderを安全に取得できます。

### 5.6 BFF GraphQLリゾルバ

`interface/resolver` パッケージは、GraphQLリクエストの各フィールドに対応するリゾルバ関数を実装する責務を負います。

#### 実装ガイドライン

- **薄い層であること (Thin Layer)**: リゾルバはビジネスロジックを一切含みません。その責務は、リクエストに応じて適切なUsecaseやDataLoaderを呼び出し、その結果を返すことに限定されます。
- **Usecaseの利用**: トップレベルのクエリやミューテーション（例: `Query.user`, `Mutation.createPost`）は、対応するUsecaseのメソッドを呼び出します。
- **DataLoaderの利用**: エンティティ間のリレーションを解決するフィールド（例: `Post.author`）では、N+1問題を避けるために必ずDataLoaderを使用します。
- **エラーハンドリング**: UsecaseやDataLoaderから返されたエラーは、何も加工せずにそのまま返却します。エラーの整形やロギングは、`gqlgen` の `ErrorPresenter` ミドルウェアが一元的に行います。

## 6. アプリケーション起動とDI

### 6.1 cmd/ ディレクトリ

#### 責務
- アプリケーションのエントリポイント
- 依存関係の組み立て（DI）
- サーバー起動設定

#### ファイル構成
```
cmd/
├── main/
│   └── main.go        # メインエントリポイント
└── server/
    ├── server.go      # サーバー設定
    ├── grpc.go        # gRPCサーバー設定
    └── http.go        # HTTPサーバー設定
```

#### 命名規則
- **推奨**: 役割を表す具体的な名前（`server.go`, `grpc.go`）
- **非推奨**: 汎用的な名前（`app.go`, `setup.go`）

#### 実装ガイドライン

- **`App` 構造体**: `server.go` に `App` 構造体を定義し、アプリケーション全体で必要となる設定やコンポーネント（ロガー、DBコネクションプールなど）をフィールドとして保持します。
- **`NewApp`**: アプリケーションの初期化を行います。主に設定ファイルの読み込みを担当します。
- **`NewService` / `Run`**: DIコンテナとしての役割を果たします。`NewService` のようなメソッド内で、依存関係の注入を行い、最終的にgRPCサービスなどの準備が整ったオブジェクトを返します。
- **リソースの解放**: `pgxpool` のコネクションプールなど、アプリケーションが使用するリソースは、`defer` や `execClose` のような仕組みを用いて、アプリケーション終了時に確実に解放します。
- **Graceful Shutdown**: `SIGTERM` や `SIGINT` などのシグナルを受け取った際に、実行中のリクエストが完了するのを待ってから安全にアプリケーションを終了させる仕組みを実装します。

#### 実装例: `user/cmd/server/server.go`

```go
package server

import (
	"context"
	// ... 他のimport
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres"
	"github.com/kajirita2002/sns/go/services/user/interface/handler/grpc"
	"github.com/kajirita2002/sns/go/services/user/usecase/command"
	"github.com/kajirita2002/sns/go/services/user/usecase/query"
)

type App struct {
    // ... Appのフィールド
}

func NewApp(logger log.Logger) (*App, error) { /* ... */ }

// NewService は依存関係を解決し、gRPCサービスを構築します。
func (a *App) NewService(ctx context.Context, tracer trace.Tracer) (*grpc.Service, func(), error) {
	// 1. データベースコネクションプールを生成
	writeUserPool, err := a.newPostgresUserWritePool(ctx, tracer)
	if err != nil {
		return nil, a.execClose, errcode.New(err)
	}
	defer a.addClose(writeUserPool.Close)

	readUserPool, err := a.newPostgresUserReadPool(ctx, tracer)
	if err != nil {
		return nil, a.execClose, errcode.New(err)
	}
	defer a.addClose(readUserPool.Close)

	// 2. Repository層をインスタンス化
	userRepository := postgres.NewUserRepository(readUserPool, writeUserPool)
	userReader := postgres.NewUserReader(readUserPool)
	userProfileRepository := postgres.NewUserProfileRepository(readUserPool, writeUserPool, tokenSecret)

	// 3. Usecase層をインスタンス化 (Repositoryを注入)
	userUsecase := command.NewUserUsecase(userRepository)
	userQuery := query.NewUserQuery(userReader)
	userProfileQuery := query.NewUserProfileQuery(userProfileRepository)

	// 4. Handler/Service層をインスタンス化 (Usecaseを注入)
	service := grpc.NewService(userUsecase, userQuery, userProfileQuery)
	return service, a.execClose, nil
}

// ... close処理など ...
```

### 6.2 config/ ディレクトリ

#### 責務
アプリケーションの動作に必要な設定値を管理します。環境変数からの読み込みを基本とし、アプリケーションの柔軟性とポータビリティを確保します。

#### 実装ガイドライン

- **環境変数による設定**: 設定値は環境変数から読み込むことを基本とします。これにより、コンテナ環境などでのデプロイが容易になります。
- **プレフィックスによる分離**: サービスごとに一意なプレフィックス（例: `SNS_USER_`）を設けることで、環境変数の衝突を防ぎます。
- **ライブラリの活用**: `github.com/kelseyhightower/envconfig` ライブラリを利用して、構造体への環境変数のマッピングを自動化します。

#### 環境変数命名規則
- **形式**: `<PREFIX>_<CATEGORY>_<NAME>`
- **例**: `SNS_DB_HOST`, `SNS_API_TIMEOUT`

## 7. データベースと永続化

-   **データベース**: PostgreSQL
-   **ライブラリ**: `jackc/pgx`
-   **リポジトリパターン**: `infrastructure/postgres` に、`domain/repository` で定義されたインターフェースの実装を配置します。
-   **トランザクション管理**: `go/pkg/uow` (Unit of Work) パッケージを用いて、トランザクションの開始と終了（Commit/Rollback）をUsecase層で管理します。

```go
// usecase/command/follow.go の例
u.uow.DoInTx(ctx, func(txCtx context.Context) error {
    // このブロック内のリポジトリ操作はすべて同一トランザクションで実行される
    if _, err := u.followEdgeRepository.Create(txCtx, followEdge); err != nil {
        return err
    }
    // ...
    return nil
})
```

## 8. 横断的関心事 (pkg/)

### 8.1 責務
- プロジェクト全体で共有されるユーティリティ
- ドメインに依存しない汎用機能
- 技術的な横断的関心事

### 8.2 ディレクトリ構成
```
pkg/
├── errcode/         # エラーコード定義
├── log/            # ロギングユーティリティ
├── validator/      # 汎用バリデーション
├── middleware/     # 共通ミドルウェア
└── config/         # 設定ロード
```

### 8.3 命名規則
- **推奨**: 機能を表す具体的な名前
- **推奨**: 小文字のパッケージ名
- **非推奨**: 省略形（`util`, `common`）

### 8.4 実装ルール

#### DO（推奨）
✅ ドメインに依存しない実装
✅ 高い再利用性
✅ 単体でテスト可能
✅ 明確なインターフェース

#### DON'T（非推奨）
❌ ビジネスロジックの実装
❌ 特定サービスへの依存
❌ 巨大な神クラス
❌ グローバル状態の保持

### 8.5 主要コンポーネント

-   **設定管理 (`configloader`, `baseconfig`)**:
    -   `configloader` を用いて、YAMLファイルと環境変数の両方から設定を読み込みます。
    -   `baseconfig` と `codegen` を組み合わせ、`.proto` ファイルから設定用のGo構造体とバリデーションコードを自動生成します。

-   **ロギング (`log`)**:
    -   `zap` をラップした構造化ロガーを提供します。
    -   コンテキストからリクエストIDやトレースIDを自動的にログフィールドに追加します。

-   **エラーハンドリング (`errcode`)**:
    -   アプリケーション全体で一貫したエラーコードを定義します。
    -   `errcode.New()` でラップすることで、スタックトレースを付与し、gRPCステータスコードへの変換を容易にします。

-   **認証 (`jwt`)**:
    -   HS256およびES256アルゴリズムによるJWTの生成と検証をサポートします。
    -   HTTPミドルウェア (`middleware/authorization`) で認証を行い、ユーザー情報をコンテキストに格納します。

-   **観測可能性 (`trace`, `profile`, `errorreport`)**:
    -   **トレーシング**: OpenTelemetryをベースとしたトレーシングを実装。gRPC、HTTP、DBクエリを自動で計装します。
    -   **プロファイリング**: Datadog, GCP, Pyroscopeなど複数のバックエンドをサポート。
    -   **エラーレポート**: BugSnagと連携し、panicやサーバーエラーを自動で通知します。

-   **HTTPミドルウェア (`middleware`)**:
    -   `accesslog`, `authorization`, `cors`, `recovery` など、共通のHTTPミドルウェアを提供します。

## 9. API設計

### 9.1 BFF (GraphQL)

-   クライアント向けのAPIは `gqlgen` を用いたGraphQLとします。
-   スキーマファースト開発を徹底し、`graphql/schema` にスキーマを定義します。
-   N+1問題は `interface/dataloader` に実装されたDataLoaderパターンで解決します。

### 9.2 ドメインサービス (gRPC)

-   サービス間通信はgRPCを使用します。
-   API定義は `proto/` ディレクトリにProtobufファイルとして管理します。
-   `buf` を用いて、コード生成とLint、破壊的変更の検知を行います。

## 10. テスト構造

### 10.1 テストファイル配置

#### 単体テスト
- **配置**: 同一パッケージ内に配置
- **命名**: `<target>_test.go`
- **例**: `post_test.go`, `mapper_test.go`

#### 統合テスト
- **配置**: `test/` または `e2e/` ディレクトリ
- **命名**: `<feature>_integration_test.go`

### 10.2 テスト実装規則

#### DO（推奨）
✅ テーブル駆動テスト
✅ モックの活用
✅ 並列実行（`t.Parallel()`）
✅ 明確なテスト名

```go
// 推奨: テーブル駆動テスト
func TestCreatePost(t *testing.T) {
    tests := []struct {
        name    string
        input   CreatePostRequest
        want    *Post
        wantErr bool
    }{
        {
            name: "正常系_タイトルと本文あり",
            // ...
        },
    }
    // ...
}
```

#### DON'T（非推奨）
❌ 外部依存を持つ単体テスト
❌ 非決定的なテスト
❌ 巨大なテストケース
❌ テストの相互依存

## 11. ファイル命名規則

### 11.1 基本規則

#### Goファイル
- **形式**: `snake_case.go`
- **例**: `post_repository.go`, `user_service.go`
- **テストファイル**: `<name>_test.go`
- **モック**: `mock_<name>.go` または `mock/` ディレクトリ

#### 設定ファイル
- **形式**: `snake_case.yaml` または `.env`
- **例**: `config.yaml`, `database.yaml`

### 11.2 特殊ファイル

#### インターフェース定義
- **推奨**: `<entity>.go` または `interfaces.go`
- **例**: `repository.go`, `usecase.go`

#### ファクトリ・ビルダー
- **推奨**: `<entity>_factory.go`, `<entity>_builder.go`
- **例**: `post_factory.go`, `query_builder.go`

## 12. コード構成パターン

### 12.1 パッケージ設計

#### DO（推奨）
✅ 1パッケージ = 1責務
✅ インターフェースは利用側で定義
✅ 公開APIは最小限
✅ パッケージ循環依存の回避

#### DON'T（非推奨）
❌ 巨大パッケージ
❌ パッケージ間の密結合
❌ 不必要な公開メソッド
❌ init() の濫用

### 12.2 エラーハンドリング

#### DO（推奨）
✅ エラーは即座に処理または返却
✅ カスタムエラー型の活用
✅ エラーメッセージに文脈を追加
✅ sentinel errorの定義

```go
// 推奨: エラーに文脈を追加
if err != nil {
    return fmt.Errorf("failed to create post: %w", err)
}
```

#### DON'T（非推奨）
❌ エラーの無視
❌ panicの濫用
❌ エラーメッセージでの機密情報露出
❌ エラーの握り潰し

```go
// 非推奨: エラーの無視
result, _ := someFunction()
```

### 12.3 依存性注入

#### DO（推奨）
✅ コンストラクタインジェクション
✅ インターフェースへの依存
✅ 明示的な依存関係
✅ テスト容易性の確保

```go
// 推奨: コンストラクタインジェクション
func NewPostUsecase(repo PostRepository) PostUsecase {
    return &postUsecaseImpl{
        repository: repo,
    }
}
```

#### DON'T（非推奨）
❌ グローバル変数での依存管理
❌ 具象型への直接依存
❌ 暗黙的な依存関係
❌ シングルトンパターンの濫用

## 13. セキュリティガイドライン

### 13.1 必須対策

#### DO（推奨）
✅ SQLインジェクション対策（プリペアドステートメント）
✅ 入力検証とサニタイゼーション
✅ 認証・認可の実装
✅ TLS/SSL通信
✅ セキュアなエラーメッセージ

#### DON'T（非推奨）
❌ 秘密情報のログ出力
❌ SQLの文字列連結
❌ 未検証の入力使用
❌ 平文でのパスワード保存
❌ CORS設定の無効化

## 14. パフォーマンスガイドライン

### 14.1 推奨事項

#### DO（推奨）
✅ コネクションプーリング
✅ 適切なインデックス設計
✅ N+1問題の回避
✅ キャッシュの活用
✅ 非同期処理の検討

#### DON'T（非推奨）
❌ 不要なデータ取得
❌ 同期的な重い処理
❌ メモリリーク
❌ 無制限のgoroutine生成
❌ グローバルロックの使用

## 15. チェックリスト

### 15.1 新規機能実装時

- [ ] ドメインモデルを最初に設計したか
- [ ] ユビキタス言語を使用しているか
- [ ] 各層の責務が明確か
- [ ] 依存関係の方向は正しいか
- [ ] テストは書かれているか
- [ ] エラーハンドリングは適切か
- [ ] ドキュメントは更新されているか

### 15.2 コードレビュー時

- [ ] DDDの原則に従っているか
- [ ] Clean Architectureの層構造が守られているか
- [ ] 命名規則に従っているか
- [ ] パフォーマンスへの影響を考慮したか
- [ ] セキュリティリスクはないか
- [ ] テストカバレッジは十分か
- [ ] 可読性と保守性は確保されているか

## 16. アンチパターン

### 16.1 避けるべき実装

#### ❌ 貧血ドメインモデル
- ドメインモデルがただのデータ構造
- ビジネスロジックがサービス層に散在

#### ❌ 神オブジェクト
- 巨大な構造体・インターフェース
- 責務が不明確

#### ❌ レイヤー違反
- ドメイン層でのインフラ依存
- プレゼンテーション層でのビジネスロジック

#### ❌ 過度な抽象化
- 不必要なインターフェース
- 深すぎる継承階層

#### ❌ 技術駆動設計
- フレームワーク中心の設計
- ビジネス要求の無視

## 17. 移行ガイド

### 17.1 既存コードの改善

#### 段階的アプローチ
1. 新機能はガイドラインに従って実装
2. 変更時に周辺コードをリファクタリング
3. 重要度の高い部分から段階的に改善
4. テストを追加してから改善

#### 優先順位
1. ビジネスクリティカルな機能
2. 変更頻度の高い部分
3. バグの多い箇所
4. パフォーマンスボトルネック

## 18. 参考資料

### 必読書籍
- Domain-Driven Design - Eric Evans
- Clean Architecture - Robert C. Martin
- Implementing Domain-Driven Design - Vaughn Vernon

### 参考リンク
- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md)

---

*Version: 2.0.0*
*Last Updated: 2025*
*Next Review: 2025 Q2*
