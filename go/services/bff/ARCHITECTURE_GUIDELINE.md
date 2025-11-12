# BFFサービス アーキテクチャガイドライン

## 1. 概要

本ガイドラインは、SNSプロジェクトのBFF（Backend for Frontend）サービスのアーキテクチャ指針を定めたものです。
GraphQLとgRPCのベストプラクティスに基づき、高性能で保守性の高いAPIゲートウェイを実現します。

### 1.1 BFFの役割と責務

#### 必須責務
- **体験の整形**: クライアントの表示都合に合わせたデータ集約・整形・結合
- **プロトコル変換**: GraphQL ⇔ gRPC間のプロトコル変換とマッピング
- **認証・認可**: トークン検証と権限チェックの一元管理
- **エラー整形**: gRPCエラーをGraphQLエラーへの適切な変換

#### 禁止事項
- ❌ ビジネスロジックの実装（ドメインサービスに委譲）
- ❌ 直接的なデータベースアクセス
- ❌ 複雑な計算処理（バックエンドサービスで実行）
- ❌ 状態の永続化（ステートレスを維持）

## 2. ディレクトリ構造

### 2.1 標準構造

```
go/services/bff/
├── cmd/
│   └── server/
│       └── main.go              # エントリポイント
├── config/
│   └── config.go                # 設定管理
├── domain/
│   ├── model/                   # ドメインモデル
│   └── service/                 # ドメインサービス
├── graph/
│   ├── schema/                  # GraphQLスキーマファイル
│   ├── resolver/                # リゾルバ実装
│   ├── generated/               # gqlgen生成コード
│   └── model/                   # GraphQL専用モデル
├── infrastructure/
│   ├── grpc/                    # gRPCクライアント
│   └── middleware/              # ミドルウェア
├── interface/
│   ├── dataloader/              # DataLoader
│   └── handler/                 # HTTPハンドラ
└── usecase/                     # ユースケース層
```

### 2.2 ファイル責務

#### graph/schema/
- **責務**: GraphQLスキーマ定義（SDL）
- **命名規則**: `<domain>.graphqls`
- **原則**: スキーマファーストを徹底

#### graph/resolver/
- **責務**: GraphQLリゾルバの実装
- **命名規則**: `<domain>.resolvers.go`
- **原則**: ビジネスロジックは含めない

#### infrastructure/grpc/
- **責務**: gRPCクライアントの設定と管理
- **原則**: TLS必須、リトライポリシー設定

#### interface/dataloader/
- **責務**: N+1問題の解決
- **原則**: バッチ処理とキャッシング

## 3. GraphQL設計原則

### 3.1 スキーマ設計

#### DO（推奨）
✅ Nullability（`!`）を厳密に設計
✅ 入力型を用途別に分離（`CreateInput` vs `UpdateInput`）
✅ enumで状態や種別を表現
✅ Relay準拠のページネーション（`Connection`/`Edge`）
✅ カスタムスカラー（`Time`, `UUID`）の活用

#### DON'T（非推奨）
❌ `Int`型の濫用（32bit制限に注意）
❌ 汎用的すぎる入力型
❌ フィールドの過度な結合
❌ 独自のページネーション方式

### 3.2 リゾルバ実装

```go
// 推奨: コンテキストからDataLoaderを利用
func (r *postResolver) Author(ctx context.Context, obj *model.Post) (*model.User, error) {
    return dataloader.GetLoaders(ctx).UserByID.Load(obj.AuthorID)
}

// 非推奨: 直接的なRPC呼び出し（N+1問題）
func (r *postResolver) Author(ctx context.Context, obj *model.Post) (*model.User, error) {
    return r.userClient.GetUser(ctx, obj.AuthorID) // ❌ N+1
}
```

## 4. gRPC連携パターン

### 4.1 クライアント設定

```go
// 必須設定
type ClientConfig struct {
    TLS              *tls.Config    // 本番環境では必須
    Timeout          time.Duration  // デフォルト: 30秒
    KeepAliveTime    time.Duration  // デフォルト: 10秒
    MaxRecvMsgSize   int           // デフォルト: 10MB
    ServiceConfig    string         // リトライポリシー
}
```

### 4.2 コンテキスト伝播

#### 必須伝播情報
- `x-request-id`: リクエストID
- `x-correlation-id`: 相関ID
- `authorization`: 認証トークン
- `x-trace-id`: トレースID（OpenTelemetry）

```go
func PrepareGRPCContext(ctx context.Context) context.Context {
    md := metadata.New(map[string]string{
        "x-request-id":     GetRequestID(ctx),
        "x-correlation-id": GetCorrelationID(ctx),
        "authorization":    GetAuthToken(ctx),
    })
    return metadata.NewOutgoingContext(ctx, md)
}
```

### 4.3 Deadline設定

```go
// 必須: GraphQLリクエストごとにDeadline設定
ctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
defer cancel()

resp, err := client.ListPosts(ctx, req)
```

## 5. DataLoaderパターン

### 5.1 実装原則

```go
type LoaderFactory struct {
    userClient userpb.UserServiceClient
    postClient postpb.PostServiceClient
}

// リクエストごとに新規作成（キャッシュはリクエストスコープ）
func (f *LoaderFactory) NewLoaders() *Loaders {
    return &Loaders{
        UserByID: dataloader.NewBatchedLoader(
            f.batchGetUsers,
            dataloader.WithBatchCapacity[string, *model.User](100),
            dataloader.WithWait[string, *model.User](10*time.Millisecond),
        ),
    }
}
```

### 5.2 バッチ処理

```go
// バッチRPCでN+1を解決
func (f *LoaderFactory) batchGetUsers(ctx context.Context, ids []string) []*dataloader.Result[*model.User] {
    resp, err := f.userClient.BatchGetUsers(ctx, &userpb.BatchGetUsersRequest{
        Ids:      ids,
        ReadMask: fieldMask, // FieldMaskで必要フィールドのみ取得
    })
    // ...
}
```

## 6. エラーハンドリング

### 6.1 gRPC → GraphQLエラー変換

```go
// エラーコードマッピング
var errorCodeMap = map[codes.Code]string{
    codes.InvalidArgument:   "BAD_USER_INPUT",
    codes.NotFound:         "NOT_FOUND",
    codes.Unauthenticated:  "UNAUTHENTICATED",
    codes.PermissionDenied: "FORBIDDEN",
    codes.ResourceExhausted: "RATE_LIMITED",
    codes.Unavailable:      "SERVICE_UNAVAILABLE",
}
```

### 6.2 エラープレゼンター

```go
func ErrorPresenter(ctx context.Context, err error) *gqlerror.Error {
    ge := graphql.DefaultErrorPresenter(ctx, err)

    // gRPCエラーの変換
    if st, ok := status.FromError(err); ok {
        ge.Message = toUserFacingMessage(st)
        ge.Extensions = map[string]any{
            "code":      mapGRPCCodeToGraphQLCode(st.Code()),
            "requestId": GetRequestID(ctx),
        }
    }

    return ge
}
```

## 7. ミドルウェア構成

### 7.1 適用順序（重要）

```go
// 下から上の順序で実行される
handler = dataLoaderMiddleware(handler)      // 6. DataLoader
handler = authMiddleware(handler)            // 5. 認証
handler = correlationIDMiddleware(handler)   // 4. 相関ID
handler = requestIDMiddleware(handler)       // 3. リクエストID
handler = timeoutMiddleware(handler)         // 2. タイムアウト
handler = loggingMiddleware(handler)         // 1. ログ
```

### 7.2 ディレクティブ

```graphql
directive @auth on FIELD_DEFINITION
directive @hasRole(role: Role!) on FIELD_DEFINITION

type Query {
  me: User! @auth
  adminDashboard: DashboardData! @hasRole(role: ADMIN)
}
```

## 8. パフォーマンス最適化

### 8.1 必須設定

```go
// クエリ複雑度制限
srv.Use(extension.FixedComplexityLimit(100))

// APQ（Automatic Persisted Queries）
srv.Use(extension.AutomaticPersistedQuery{
    Cache: lru.New(100),
})

// クエリキャッシュ
srv.SetQueryCache(lru.New(1000))
```

### 8.2 FieldMask活用

```go
// SelectionSetからFieldMask生成
fieldMask := &fieldmaskpb.FieldMask{
    Paths: collectSelectedFields(ctx),
}

// 必要なフィールドのみ取得
resp, err := client.GetUser(ctx, &pb.GetUserRequest{
    Id:       userID,
    ReadMask: fieldMask,
})
```

### 8.3 複雑度計算

```go
// ページネーション対応の複雑度計算
"Query.posts": func(childComplexity int, args map[string]interface{}) int {
    first := args["first"].(int)
    if first <= 0 {
        first = 20 // デフォルト
    }
    return first * childComplexity
}
```

## 9. 観測可能性

### 9.1 トレーシング

```go
// OpenTelemetry統合
conn, _ := grpc.Dial(
    addr,
    grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
)
```

### 9.2 メトリクス

#### 必須メトリクス
- `graphql.requests`: リクエスト数
- `graphql.request.duration`: リクエスト処理時間
- `graphql.errors`: エラー数
- `graphql.field.duration`: フィールド解決時間

### 9.3 ロギング

```go
// 構造化ログ
logger.InfoContext(ctx, "GraphQL operation completed",
    "operation", operationName,
    "requestId", requestID,
    "duration_ms", duration.Milliseconds(),
    "errors", len(errors),
)
```

## 10. セキュリティ

### 10.1 必須対策

#### DO（推奨）
✅ TLS/mTLSの強制
✅ 認証トークンの検証
✅ Query Complexity制限
✅ Rate Limiting
✅ CORS設定の適切な制限

#### DON'T（非推奨）
❌ Introspectionの本番有効化
❌ エラー詳細の露出
❌ `grpc.WithInsecure()`の使用
❌ 無制限のクエリ深度

### 10.2 WebSocket認証

```go
srv.AddTransport(transport.Websocket{
    InitFunc: func(ctx context.Context, payload transport.InitPayload) (context.Context, error) {
        token := payload["authToken"].(string)
        // トークン検証
        userID, err := validateToken(token)
        if err != nil {
            return nil, err
        }
        return WithUserID(ctx, userID), nil
    },
})
```

## 11. 開発・テストガイドライン

### 11.1 開発環境設定

```bash
# 環境変数例
export ENVIRONMENT=development
export USER_SERVICE_ADDR=localhost:50051
export POST_SERVICE_ADDR=localhost:50052
export MAX_QUERY_COMPLEXITY=200
```

### 11.2 コード生成

```go
//go:generate go run github.com/99designs/gqlgen generate
```

### 11.3 テスト戦略

#### 単体テスト
- リゾルバのロジックテスト
- DataLoaderのバッチ処理テスト
- エラー変換のテスト

#### 統合テスト
- GraphQL E2Eテスト（モックgRPCサーバ使用）
- ミドルウェアチェーンのテスト
- 認証・認可フローのテスト

## 12. 運用チェックリスト

### 12.1 デプロイ前確認

- [ ] TLS証明書の設定確認
- [ ] 環境変数の設定確認
- [ ] ヘルスチェックエンドポイントの動作確認
- [ ] ログ出力の確認
- [ ] メトリクス収集の確認
- [ ] Introspectionの無効化（本番環境）

### 12.2 監視項目

- [ ] レスポンスタイム（P50/P95/P99）
- [ ] エラーレート
- [ ] gRPCタイムアウト率
- [ ] DataLoaderのヒット率
- [ ] Query Complexity違反数

## 13. トラブルシューティング

### 13.1 よくある問題と対策

#### N+1問題
**症状**: リスト取得時のレスポンスが遅い
**対策**: DataLoaderの実装確認、バッチRPCの活用

#### コンテキストタイムアウト
**症状**: `context deadline exceeded`エラー
**対策**: Deadline設定の見直し、下流サービスの性能改善

#### メモリリーク
**症状**: メモリ使用量の継続的増加
**対策**: DataLoaderのキャッシュサイズ確認、goroutineリーク調査

### 13.2 デバッグツール

```bash
# GraphQL Playground（開発環境のみ）
http://localhost:8080/

# ヘルスチェック
curl http://localhost:8080/health

# メトリクス確認（Prometheus形式）
curl http://localhost:8080/metrics
```

## 14. ベストプラクティス集

### 14.1 コード規約

```go
// ✅ 良い例: エラーの適切な伝播
if err != nil {
    return nil, fmt.Errorf("failed to get user: %w", err)
}

// ❌ 悪い例: エラーの握りつぶし
if err != nil {
    return nil, nil // エラーを無視
}
```

### 14.2 命名規則

- **GraphQL型**: PascalCase（`UserConnection`）
- **フィールド**: camelCase（`firstName`）
- **Enum値**: SCREAMING_SNAKE_CASE（`USER_ACTIVE`）
- **ディレクティブ**: camelCase（`@hasRole`）

### 14.3 ドキュメント

```graphql
"""
User represents a registered user in the system.
"""
type User {
  """
  Unique identifier for the user.
  """
  id: ID!

  """
  User's display name.
  @deprecated Use firstName and lastName instead.
  """
  displayName: String
}
```

---

*Version: 1.0.0*
*Last Updated: 2024*
*Next Review: 2024 Q2*