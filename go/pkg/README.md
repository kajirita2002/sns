# 共通パッケージ (`pkg`) ガイドライン

## 1. はじめに

`go/pkg` ディレクトリは、本プロジェクトのマイクロサービス間で共通して利用される、**横断的関心事 (Cross-Cutting Concerns)** を解決するためのライブラリ群を格納します。

これらの共通パッケージを利用することで、各サービスの実装者はインフラストラクチャレベルの関心事から解放され、ドメイン固有のビジネスロジックの実装に集中することができます。また、プロジェクト全体で一貫した方法でロギング、エラーハンドリング、認証などを行うことを保証します。

## 2. パッケージ概要

主要なパッケージは、その責務に応じて以下のカテゴリに分類されます。

| カテゴリ | パッケージ | 概要 |
| :--- | :--- | :--- |
| **起動と設定** | `config`, `configloader`, `baseconfig`, `buildstamp`, `env` | アプリケーションの設定を環境変数やファイルから読み込み、管理します。 |
| **観測可能性** | `log`, `trace`, `profile`, `errorreport` | 構造化ログ、分散トレーシング、プロファイリング、エラーレポートを提供します。 |
| **通信** | `grpc`, `pubsub`, `middleware` | gRPCクライアント、Pub/Sub、HTTPミドルウェアなど、サービス内外の通信をサポートします。 |
| **データと永続化** | `dbtx`, `uow` | データベース操作のトランザクション管理（Unit of Work）を抽象化します。 |
| **認証と認可** | `jwt`, `middleware/authorization` | JWTを用いた認証と、HTTPリクエストの認可機能を提供します。 |
| **ユーティリティ** | `errcode`, `recoverable`, `uid`, `validator`, `pointer`, `base58` | エラーコード、panicリカバリ、ID生成、バリデーションなどの汎用的な機能を提供します。 |

## 3. 基本的な使い方

多くのパッケージは、各サービスの起動時 (`cmd/server/server.go`) に初期化され、ミドルウェアやDIを通じて暗黙的に利用されます。開発者が日常的に直接利用する可能性が高いパッケージの例を以下に示します。

### 構造化ログの出力 (`log`)

コンテキストを渡すことで、リクエストIDやトレースIDが自動的にログに付与されます。

```go
import "github.com/kajirita2002/sns/go/pkg/log"

func (u *UserUsecaseImpl) CreateUser(ctx context.Context, req *dto.CreateUserRequest) (*dto.CreateUserResponse, error) {
    // ...
    u.logger.Info(ctx, "user creation process started", log.String("username", req.Username))
    // ...
}
```

### エラーハンドリング (`errcode`)

`errcode.New()` でエラーをラップすることで、スタックトレースを付与し、エラーの種類に応じたgRPCステータスコードを自動的に割り当てることができます。

```go
import "github.com/kajirita2002/sns/go/pkg/errcode"

func Get(ctx context.Context, id model.UserID) (*model.User, error) {
    userDTO, err := u.base.get(ctx, id.String())
    if err != nil {
        // pgx.ErrNoRows などのDBエラーをラップする
        return nil, errcode.New(err)
    }
    if userDTO == nil {
        // 明示的にNotFoundエラーを生成する
        return nil, errcode.NewNotFound("user with id %s not found", id.String())
    }
    return mapper.ToUserDomainModel(userDTO), nil
}
```

### 分散トレーシング (`trace`)

手動でSpanを作成し、特定の処理のパフォーマンスを計測したり、属性を追加したりできます。

```go
import "github.com/kajirita2002/sns/go/pkg/trace"

func (s *myService) someComplexOperation(ctx context.Context, data string) (err error) {
    // 新しいSpanを開始
    ctx, span := trace.StartSpan(ctx, "someComplexOperation")
    defer span.End(trace.WithError(err)) // エラーがあれば記録してSpanを終了

    // Spanに属性を追加
    span.SetAttributes(trace.AttrString("my.data.key", data))

    // ... 時間のかかる処理 ...

    return nil
}
```

## 4. パッケージ一覧

| パッケージ | ステータス | 概要 |
| :--- | :--- | :--- |
| [`base58`](./base58/README.md) | STABLE | Base58エンコーディング・デコーディング機能を提供します。 |
| `baseconfig` | STABLE | Protobufから自動生成された、アプリケーションの基本設定構造体を定義します。 |
| [`buildstamp`](./buildstamp/README.md) | STABLE | ビルド時のバージョンやコミットハッシュをアプリケーションに埋め込みます。 |
| `config` | STABLE | 環境定義（local, dev, prdなど）を提供します。 |
| [`configloader`](./configloader/README.md) | BETA | 環境変数やYAMLファイルから設定を読み込むローダーを提供します。 |
| `dbtx` | INCUBATION | データベーストランザクションの抽象インターフェースを定義します。 |
| `env` | STABLE | 環境名とその短縮形を扱うヘルパー機能を提供します。 |
| `errcode` | STABLE | アプリケーション共通のエラーコードと、エラーラッピング機能を提供します。 |
| [`errorreport`](./errorreport/README.md) | BETA | BugSnagなどの外部サービスへのエラーレポート機能を提供します。 |
| [`featureflag`](./featureflag/README.md) | STABLE | Bucketeerなどを用いたフィーチャーフラグ機能を提供します。 |
| `grpc` | STABLE | gRPCクライアントの設定やヘルスチェック機能を提供します。 |
| `jwt` | STABLE | JWTの生成とパースを行う機能を提供します。 |
| [`log`](./log/README.md) | STABLE | `zap`をベースとした構造化ロギング機能を提供します。 |
| `middleware` | STABLE | HTTPサーバーで利用する各種ミドルウェア（認証、CORS、リカバリ等）を提供します。 |
| [`pointer`](./pointer/README.md) | STABLE | 任意の値へのポインタを生成するヘルパー関数を提供します。 |
| [`profile`](./profile/README.md) | STABLE | Datadog, GCP, Pyroscopeなどと連携したプロファイリング機能を提供します。 |
| `pubsub` | STABLE | Google Cloud Pub/SubのPublisher/Subscriberをラップした機能を提供します。 |
| `recoverable` | STABLE | panicをキャッチして安全に処理するgoroutineラッパーを提供します。 |
| [`requestid`](./requestid/README.md) | BETA | リクエストIDの生成とコンテキスト経由での伝播をサポートします。 |
| [`trace`](./trace/README.md) | STABLE | OpenTelemetryをベースとした分散トレーシング機能を提供します。 |
| [`uid`](./uid/README.md) | STABLE | UUIDやShort-UUIDなどの一意なIDを生成する機能を提供します。 |
| `uow` | INCUBATION | Unit of Workパターンを実装し、トランザクション管理を容易にします。 |
| [`validator`](./validator/README.md) | INCUBATION | 値のバリデーションを行うためのヘルパー機能を提供します。 |

## 5. パッケージの安定性

各パッケージの `README.md` には、そのパッケージの安定性を示す**ステータス**が記載されています。新しいパッケージを導入・利用する際は、このステータスを参考にしてください。

- **STABLE**: 安定版。APIの破壊的変更は原則として行われません。本番環境での利用が推奨されます。
- **BETA**: ベータ版。APIは比較的安定していますが、マイナーな変更が入る可能性があります。
- **INCUBATION**: 開発初期段階。APIが大きく変更される可能性があります。利用には注意が必要です。
