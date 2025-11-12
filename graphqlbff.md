## 🧭 A. API設計（GraphQL⇔gRPCの責務分離）

### 1. GraphQLは「体験の整形」、gRPCは「ドメイン操作」

* **内容**: GraphQLはデータの集約・整形・結合といったクライアントの表示都合のための役割に特化させ、gRPCはビジネスロジックやドメイン操作を提供する役割を担います。GraphQLのクライアント都合の細かなデータ構造を、そのままgRPCのインターフェースに持ち込まないようにします。
* **理由・効果**: BFF（GraphQL）とバックエンドサービス（gRPC）の役割が明確になり、オーケストレーションが容易になります。また、各サービスの後方互換性や独立したデプロイのしやすさが向上します。
* **具体例**:
  * **GraphQL**: ページネーションを含む投稿リスト `User { posts(first: Int, after: String) }` のような、クライアントの体験に合わせたスキーマを提供します。
  * **gRPC**: `ListPosts(user_id, page_token, page_size)` のように、ドメイン操作に集中した、より粒度の粗いRPCを定義します。
* **参考**: [Google API AIP (API Improvement Proposals)](https://google.aip.dev/)

### 2. ページネーションは AIP-158 準拠（`page_size` / `page_token`）

* **内容**: gRPCでリスト形式のデータを返すRPCは、**`page_size`**（取得件数）と\*\*`page_token`\*\*（次のページの開始位置）を引数に取る方式を採用します。GraphQL側では、このgRPCのレスポンスをRelayスタイルの`Connection`モデルに変換します。
* **理由・効果**: この方式は冪等性（同じリクエストは何度実行しても同じ結果になること）があり、スケーラブルです。offset方式で起こりがちな、データの重複や欠落といった問題を回避できます。
* **具体例（proto⇔GraphQL）**:
  * **gRPC (.proto)**
    **Protocol Buffers**

    ```
    // posts/v1/service.proto
    message ListPostsRequest {
      string user_id = 1;
      int32  page_size = 2;
      string page_token = 3;
    }
    message ListPostsResponse {
      repeated Post posts = 1;
      string next_page_token = 2;
    }
    ```
  * **GraphQL (Schema)**
    **GraphQL**

    ```
    type PostConnection {
      edges: [PostEdge!]!
      pageInfo: PageInfo!
    }
    type PageInfo {
      endCursor: String
      hasNextPage: Boolean!
    }
    ```
* **参考**: [AIP-158: Pagination](https://google.aip.dev/158)

### 3. FieldMaskを選択セットにマッピング（部分応答/部分更新）

* **内容**: GraphQLクエリで要求されたフィールド（SelectionSet）の情報を、gRPCの\*\*`google.protobuf.FieldMask`\*\*に変換します。これにより、下流のgRPCサービスに対して、本当に必要なデータだけを取得・更新するようにリクエストできます。
* **理由・効果**: 不要なフィールドの計算やDBからの読み込み、ネットワーク転送を削減できます。BFFで複数のサービスからデータを集約する場合でも、各サービスへのリクエストを最小限に抑えることが可能です。
* **具体例（Go）**:
  **Go**

  ```
  // SelectionSetからFieldMask.pathsを生成する（簡略イメージ）
  import "google.golang.org/protobuf/types/known/fieldmaskpb"

  func buildFieldMaskFromGraphQL(ctx context.Context) (*fieldmaskpb.FieldMask, error) {
    // gqlgenの機能を使って、要求されたフィールドのパスを抽出
    // 例: "id", "name", "profile.avatarUrl"
    paths := collectSelectedFields(ctx) 
    return &fieldmaskpb.FieldMask{Paths: paths}, nil
  }
  ```
* **参考**: [FieldMaskの仕様](https://www.google.com/search?q=https://developers.google.com/protocol-buffers/docs/reference/google.protobuf%23fieldmask&authuser=3)

### 4. フィルタ/並び替えは AIP-160 流儀を採用

* **内容**: gRPCのリスト系RPCにおいて、フィルタリング（`filter`）と並び替え（`order_by`）のルールを標準化します。GraphQLの引数から、BFFでこの標準化された文字列表現のDSL（ドメイン固有言語）を組み立てます。
* **理由・効果**: 複数のマイクロサービス間で一貫したクエリ言語を利用でき、開発と運用の効率が向上します。
* **具体例**:
  * `filter`: `"status = 'ACTIVE' AND created_at >= '2025-01-01'"`
  * `order_by`: `"created_at desc"`
* **参考**: [AIP-160: Filtering](https://google.aip.dev/160)

### 5. gRPCエラー → GraphQLエラー拡張に正規化

* **内容**: gRPCから返されるエラー（`google.rpc.Status`）を、GraphQLのエラーレスポンスの`extensions`フィールドにマッピングします。これにより、クライアントはエラーの種類を機械的に判別できます。
* **理由・効果**: クライアント側でエラー内容に応じたハンドリング（例：再ログインを促す、フォームの入力エラーを表示する）が容易になります。
* **具体例（gqlgen ErrorPresenter）**:

  * `InvalidArgument` → `BAD_USER_INPUT`
  * `NotFound` → `NOT_FOUND`
  * `Unauthenticated` → `UNAUTHENTICATED`
  * `PermissionDenied` → `FORBIDDEN`
  * `ResourceExhausted` → `RATE_LIMITED`
  * `Unavailable` → `UNAVAILABLE`

  **Go**

  ```
  srv.SetErrorPresenter(func(ctx context.Context, err error) *gqlerror.Error {
    ge := graphql.DefaultErrorPresenter(ctx, err)
    st, ok := status.FromError(err)
    if ok {
      ge.Extensions = map[string]any{
          "code": mapGRPCCodeToGQLExt(st.Code()),
      }
    }
    return ge
  })
  ```
* **参考**: [gRPC Rich Error Model](https://grpc.io/docs/guides/error/), [Apollo Federation Specification: Error Codes](https://www.google.com/search?q=https://www.apollographql.com/docs/federation/federated-types/errors/%23error-codes&authuser=3)

---

## 🔌 B. gRPCクライアント（接続・リトライ・タイムアウト）

### 6. 「締め切り必須」: GraphQLリクエストごとにgRPC Deadlineを伝播

* **内容**: GraphQLリクエストを受け取ったら、その処理全体のタイムアウト上限を決め、gRPCを呼び出す際には`context.WithTimeout`を使って**Deadline**（締め切り時間）を設定します。
* **理由・効果**: システムの一部で処理がハングアップ（停止）することを防ぎ、システム全体への負荷の連鎖（背圧）を適切に制御します。gRPCは設定されたDeadlineを基に自動でタイムアウト処理を行います。
* **具体例（Go）**:
  **Go**

  ```
  // GraphQLリクエストの処理時間上限を800msに設定
  ctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
  defer cancel()

  // このctxを使ってgRPCクライアントを呼び出す
  resp, err := client.ListPosts(ctx, req)
  ```
* **参考**: [gRPC and Deadlines](https://grpc.io/blog/deadlines/)

### 7. gRPC Retryは「サービス設定」で制御

* **内容**: gRPCの**リトライ**（再試行）は、アプリケーションのコード内に記述するのではなく、接続時の\*\*サービス設定（Service Config）\*\*で行います。一時的なネットワークエラー（`UNAVAILABLE`など）のように、再試行しても安全なエラーコードのみを対象とします。
* **理由・効果**: リトライロジックを一元管理でき、重複実行などの危険なバグを回避できます。
* **具体例（Go: Dial時のServiceConfig埋め込み）**:
  **Go**

  ```
  sc := `{
    "methodConfig": [{
      "name": [{"service": "posts.v1.Posts"}],
      "retryPolicy": {
        "MaxAttempts": 4,
        "InitialBackoff": "0.1s",
        "MaxBackoff": "1s",
        "BackoffMultiplier": 2.0,
        "RetryableStatusCodes": ["UNAVAILABLE"]
      }
    }]
  }`
  conn, _ := grpc.Dial(addr, grpc.WithDefaultServiceConfig(sc))
  ```
* **参考**: [gRPC Retries](https://www.google.com/search?q=https://github.com/grpc/proposal/blob/master/A6-client-retries.md&authuser=3)

### 8. 認証・トレースはgRPC Metadataへ確実にブリッジ

* **内容**: GraphQLリクエストのHTTPヘッダに含まれる認証情報（`Authorization`）や分散トレーシング情報（Trace-Context）などを、gRPCの\*\*`metadata.MD`\*\*に詰め替えて伝播させます。
* **理由・効果**: ゼロトラストの考え方に基づいたサービス間認証や監査、そしてマイクロサービス全体を横断したリクエストの追跡を可能にします。
* **具体例（Go）**:
  **Go**

  ```
  md := metadata.Pairs(
    "authorization", "Bearer ...", 
    "x-trace-id", "...",
  )
  ctx = metadata.NewOutgoingContext(ctx, md)
  // このctxを使ってgRPCを呼び出す
  ```
* **参考**: [gRPC Metadata](https://grpc.io/docs/guides/metadata/)

### 9. TLS/mTLSを標準化（`insecure`禁止）

* **内容**: 本番環境では、`grpc.WithInsecure()`のような非暗号化通信は禁止します。**TLS**を用いてサーバの正当性を検証し、必要に応じて**mTLS**（相互TLS）でクライアントとサーバの相互認証を行います。
* **理由・効果**: ゼロトラストセキュリティの基本原則であり、サービス間の通信（東西トラフィック）を安全に保ちます。
* **具体例（Go）**:
  **Go**

  ```
  tlsCfg := &tls.Config{ /* RootCAs, ServerName, Certificates (for mTLS) */ }
  creds := credentials.NewTLS(tlsCfg)
  conn, _ := grpc.Dial(addr, grpc.WithTransportCredentials(creds))
  ```
* **参考**: [gRPC Authentication](https://grpc.io/docs/guides/auth/)

---

## 🧱 C. BFFリゾルバ設計（集約・N+1防止・バッチ）

### 10. gRPCバッチRPC＋DataLoaderでN+1撲滅

* **内容**: GraphQLで`Post`に紐づく`User`を取得するような多段参照がある場合、**N+1問題**を避けるために**DataLoader**パターンを利用します。DataLoaderはリクエスト内で必要になったIDを一時的に集約し、gRPCのバッチ取得用RPC（例: `BatchGetUsers(ids)`) を一度だけ呼び出します。
* **理由・効果**: gRPCの呼び出し回数を劇的に削減し、レスポンス遅延とバックエンドサービスの負荷を同時に低減します。
* **具体例（疑似コード）**:
  **Go**

  ```
  // GraphQLリゾルバ
  func (r *postResolver) User(ctx context.Context, obj *model.Post) (*model.User, error) {
    // DataLoaderが内部でUserIDを集約し、まとめてgRPCを呼び出す
    return loaders.For(ctx).UserByID.Load(obj.UserID)
  }
  ```

### 11. SelectionSet→FieldMaskでgRPCレスポンスを最小化

* **内容**: (A-3参照) GraphQLで要求されたフィールド情報（SelectionSet）を`FieldMask`に変換し、gRPCリクエストに含めます。これにより、gRPCサービス側も必要なデータだけを返すようになります。
* **理由・効果**: BFFでのデータ整形コストだけでなく、下流のgRPCサービスにおける計算量やDB負荷も削減できます。

### 12. GraphQLのConnection⇔Listレスポンス変換を統一

* **内容**: gRPCの`next_page_token`をGraphQLの`endCursor`に変換し、`next_page_token`が空文字列でないかどうかで`hasNextPage`を決定するロジックを、共通のヘルパー関数にまとめます。
* **理由・効果**: ページネーションに関する実装の重複やロジックのばらつきを防ぎ、API全体で一貫した挙動を担保します。
* **具体例（Go）**:
  **Go**

  ```
  func toPageInfo(nextToken string) PageInfo {
    cursor := nextToken
    return PageInfo{
      EndCursor:   &cursor,
      HasNextPage: nextToken != "",
    }
  }
  ```

---

## 🛡️ D. エラーハンドリング & セキュリティ

### 13. ErrorPresenterで「公開可能情報」のみ返す（マスク）

* **内容**: (A-5参照) BFF内部で発生したエラーの詳細メッセージ（スタックトレースなど）はログにのみ出力し、クライアントには公開しても安全な情報（エラーコードや短いメッセージ）だけを返すようにします。
* **理由・効果**: 内部実装の詳細などが外部に漏洩するリスクを回避しつつ、UI側でハンドリングしやすいエラー情報を提供できます。

### 14. GraphQLの認証はDirective or Middlewareで宣言的に

* **内容**: フィールドごとに認証・認可が必要な場合、`@auth`や`@hasRole`のようなカスタム**Directive**（ディレクティブ）をスキーマに定義します。これにより、どのフィールドにどんな権限が必要かがスキーマ上で一目瞭然になります。
* **理由・効果**: スキーマが「信頼できる唯一の情報源（Single Source of Truth）」となり、ビジネスロジックと認証ロジックが分離されるため、コードの保守性が向上します。
* **具体例**:
  **GraphQL**

  ```
  directive @auth on FIELD_DEFINITION

  type Query {
    me: User! @auth
  }
  ```
* **参考**: [gqlgen Directives](https://gqlgen.com/reference/directives/)

### 15. サブスクリプションの認証はWebSocket初期化で検証

* **内容**: GraphQL Subscriptionsで使われるWebSocket接続は、接続が確立される初期化のタイミング（`InitFunc`）で認証トークンを検証し、成功した場合のみコンテキストにユーザー情報を埋め込みます。
* **理由・効果**: 一度確立されると長時間維持されるWebSocket接続において、不正なアクセスを早期に遮断できます。

---

## 📈 E. 観測可能性 & 性能

### 16. gRPCをOpenTelemetryで計装（BFF⇔下流のTrace連結）

* **内容**: **OpenTelemetry**のgRPC用計装ライブラリ（`otelgrpc`）をgRPCクライアントに適用します。これにより、BFFで開始されたトレース（Span）と、それが呼び出した下流のgRPCサービスのトレースが自動的に連結されます。
* **理由・効果**: マイクロサービス全体でリクエストの流れを可視化でき、遅延やエラーの原因調査が格段に容易になります。
* **具体例（Go: Dial時）**:
  **Go**

  ```
  conn, _ := grpc.Dial(
    addr,
    grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
  )
  ```
* **参考**: [OpenTelemetry gRPC Instrumentation for Go](https://www.google.com/search?q=https://opentelemetry.io/docs/instrumentation/go/grpc/&authuser=3)

### 17. GraphQL側もメトリクス/トレースをフック

* **内容**: gqlgenが提供するフック（`AroundOperations`など）を利用して、GraphQLの操作名、処理時間、エラーレートなどのメトリクスを計測し、トレース情報に属性として付与します。
* **理由・効果**: BFF内部での処理も含めてパフォーマンスを可視化でき、ボトルネックの特定が容易になります。

### 18. クエリ複雑度の上限＋カスタム重み付け

* **内容**: クエリの\*\*複雑度（Complexity）\*\*に上限値を設定し、意図的に重いクエリが実行されるのを防ぎます。特にコストの高いフィールド（例：大量のデータを返すリスト）には、カスタムの計算関数でより高い重みを付けます。
* **理由・効果**: 過度に複雑なクエリによるDoS（サービス妨害）攻撃への耐性を強化し、システムを保護します。
* **具体例（Go）**:
  **Go**

  ```
  // 複雑度の上限を100に設定
  srv.Use(extension.FixedComplexityLimit(100))
  ```
* **参考**: [gqlgen Query Complexity](https://gqlgen.com/reference/complexity/)

### 19. APQ（自動永続化クエリ）＋CDNでネットワークを最適化

* **内容**: **APQ (Automatic Persisted Queries)** を有効にします。これにより、クライアントは最初にクエリ本文のハッシュ値を送信し、サーバがそのハッシュに対応するクエリを知らない場合のみ、クエリ全体を送信します。
* **理由・効果**: 毎回長いクエリ文字列を送信する必要がなくなり、ネットワーク転送量を削減します。CDNとの相性も良く、キャッシュ効率の向上とレイテンシの改善に繋がります。
* **参考**: [gqlgen Automatic Persisted Queries](https://gqlgen.com/reference/apq/)

---

## 🧰 F. 実装テク（BFFでの具体的な橋渡し）

### 20. GraphQL引数→gRPCリクエスト変換を小さなMapperに集約

* **内容**: GraphQLの引数（日付、ID形式、Enumなど）をgRPCリクエストの型に変換するロジックを、独立した小さな関数（Mapper）に集約します。
* **理由・効果**: 変換ロジックがリゾルバから分離されるため、単体テストが容易になり、変更時の影響範囲を最小限に抑えられます。

### 21. gRPC MetadataにCorrelation-ID/リクエストIDを必ず付与

* **内容**: BFFがリクエストを受け取った際にユニークなID（`x-request-id`など）を発行し、そのIDを下流のすべてのgRPC呼び出しのメタデータに含めて伝播させます。
* **理由・効果**: 複数のサービスにまたがるログやトレースを、このIDをキーにして簡単に突合・追跡できます。

### 22. サブスクリプションはgRPCストリーミングを橋渡し

* **内容**: 下流サービスのgRPCストリーミング（Server-Streamingなど）をBFFで受け、そのデータをGraphQL Subscriptions（通常はWebSocket）を介してクライアントにリアルタイムで流します。接続を維持するためのKeepAlive設定も重要です。
* **理由・効果**: gRPCの効率的なストリーミング機能を活用しつつ、クライアントにはGraphQLという標準的なインターフェースでリアルタイムデータを提供できます。

### 23. Largeレスポンス対策：FieldMask＋圧縮＋メッセージサイズ制御

* **内容**: まず`FieldMask`でデータ量を削減することを基本とし、それでもデータが大きい場合はgRPCのgzip圧縮を有効にしたり、クライアント・サーバ双方で送受信可能なメッセージサイズの上限（`MaxCallRecvMsgSize`など）を調整したりします。
* **理由・効果**: BFFのメモリ使用量の増大や、ネットワークの帯域圧迫を防ぎます。

### 24. HTTP→gRPCの認証ブリッジの標準化

* **内容**: BFFはクライアントからのHTTPリクエスト（JWTやOIDCトークンなど）を検証し、その結果を`authorization`メタデータとしてgRPCリクエストに含めます。サービス間の通信はmTLSやRBAC（ロールベースアクセス制御）で保護します。
* **理由・効果**: フロントエンドからバックエンドの最下流サービスまで、一貫したセキュリティポリシーと認証・認可の仕組みを適用できます。

---

## 🔄 G. 回復力（レジリエンス）

### 25. 回線劣化時は「早いタイムアウト＋リトライ」のハンドシェイク

* **内容**: gRPCの**Deadline**を比較的短めに設定し、指数バックオフ（Exponential Backoff）を用いたリトライポリシーを組み合わせます。
* **理由・効果**: 一時的なネットワークの不安定さに迅速に対応でき、ユーザー体験の劣化を最小限に抑えつつ、サービス復旧時に素早く追従できます。

### 26. `UNAVAILABLE`は再試行、`INVALID_ARGUMENT`等は即時失敗

* **内容**: gRPCのエラーコードに基づき、再試行すべきエラー（`UNAVAILABLE`: 一時的な障害）と、すべきでないエラー（`INVALID_ARGUMENT`: リクエスト自体が不正）を明確に区別します。BFF側での追加のリトライは、意図しない重複実行を避けるため、原則として行いません。
* **理由・効果**: 無駄なリトライによる負荷を避け、安全かつ効率的なエラーハンドリングを実現します。

### 27. サーキットブレーカー/バルクヘッド（任意）

* **内容**: 必要に応じて、`gobreaker`のようなライブラリを用いて**サーキットブレーカー**（障害が続くサービスへのリクエストを一時的に遮断する仕組み）や**バルクヘッド**（特定サービスへの同時呼び出し数を制限する仕組み）を導入します。
* **理由・効果**: 一つのサービスの障害がシステム全体に波及する「カスケード障害」を防ぎ、システムの堅牢性を高めます。

---

## 🧪 H. テスト & 開発体験

### 28. BFFのE2Eは「実gRPCモックサーバ」＋「GraphQL HTTP」

* **内容**: エンドツーエンド（E2E）テストでは、BFF（GraphQLサーバ）を`httptest.Server`で起動し、バックエンドのgRPCサービスは実際の挙動を模倣したモックサーバ（成功/失敗/遅延などをシミュレート）に置き換えます。
* **理由・効果**: BFFの責務である「データマッピング」「タイムアウト処理」「エラー整形」などが正しく機能するかを、ブラックボックステストで確実に検証できます。

### 29. APQの有効化をCIで検証

* **内容**: CI（継続的インテグレーション）のプロセスに、代表的なGraphQLクエリでAPQのハンドシェイク（ハッシュでのやり取り）が成功することを確認するテストを組み込みます。
* **理由・効果**: 本番環境で「ハッシュに対応するクエリが見つからない」といった初歩的なミスを防ぎます。

### 30. 運用保守に効く「統一ログ」

* **内容**: ログを出力する際に、1つのリクエストに関する情報を1行にまとめ、「GraphQLの操作名」「呼び出したgRPCメソッド」「リトライ回数」「Deadline」「リクエストID」といった重要なコンテキスト情報を含めます。
* **理由・効果**: 障害発生時の原因調査や、パフォーマンス問題の切り分けが劇的に速くなります。

---

## 🧩 代表コードスニペット（つなぎ込みの要点）

※ 抜粋のため、エラーハンドリングなどは簡略化されています。

### gRPCクライアントの初期化（TLS＋Retry＋OTel）

**Go**

```
// TLS設定
tlsCfg := &tls.Config{ /* RootCAs, ServerNameなど */ }
creds := credentials.NewTLS(tlsCfg)

// リトライポリシーを含むサービス設定
sc := `{
  "methodConfig": [{
    "name": [{"service": "posts.v1.Posts"}],
    "retryPolicy": {
      "MaxAttempts": 4,
      "InitialBackoff": "0.1s",
      "MaxBackoff": "1s",
      "BackoffMultiplier": 2.0,
      "RetryableStatusCodes": ["UNAVAILABLE"]
    }
  }]}`

// gRPC接続を確立
conn, err := grpc.Dial(
  "posts-service:443",
  grpc.WithTransportCredentials(creds),
  grpc.WithDefaultServiceConfig(sc),
  grpc.WithStatsHandler(otelgrpc.NewClientHandler()), // OpenTelemetry計装
)
// ...
client := posts.NewPostsClient(conn)
```

### GraphQLリゾルバ → gRPC呼び出し（Deadline＋Metadata＋FieldMask）

**Go**

```
func (r *queryResolver) Posts(ctx context.Context, userID string, first *int, after *string) (*model.PostConnection, error) {
  // 1) Deadlineを設定
  ctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
  defer cancel()

  // 2) Metadata（認証情報など）を伝播
  if authz := getAuthFromCtx(ctx); authz != "" {
    ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", authz))
  }

  // 3) FieldMaskを生成
  fm, _ := buildFieldMaskFromGraphQL(ctx)

  // 4) gRPCを呼び出し
  resp, err := r.postsClient.ListPosts(ctx, &posts.ListPostsRequest{
    UserId:     userID,
    PageSize:   deref(first, 20),
    PageToken:  deref(after, ""),
    ReadMask:   fm, // google.protobuf.FieldMask
  })
  if err != nil { 
    return nil, err // エラーは後段のPresenterで整形
  }

  // 5) gRPCレスポンスをGraphQLの型へ変換
  return toPostConnection(resp.Posts, resp.NextPageToken), nil
}
```

### ErrorPresenterでgRPC→GraphQLエラー拡張

**Go**

```
srv.SetErrorPresenter(func(ctx context.Context, err error) *gqlerror.Error {
  ge := graphql.DefaultErrorPresenter(ctx, err)
  
  // gRPCエラーか判定
  if st, ok := status.FromError(err); ok {
    // クライアントに公開しても安全なメッセージに差し替える
    ge.Message = toUserFacingMessage(st) 
  
    // 機械可読なエラーコードをextensionsに追加
    ge.Extensions = map[string]any{
        "code": mapGRPCCodeToGQLExtCode(st.Code()),
    }
  }
  // それ以外のエラーは詳細をマスク
  return ge
})
```

---

## ✅ 最後に（実務Tipsの要約）

* **設計**: **GraphQLは体験の整形**、**gRPCはドメイン操作**と役割を明確に分離し、AIP（`AIP-158`, `AIP-160`, `FieldMask`）に準拠してインターフェースを標準化する。
* **信頼性**: **Deadlineは必須**とし、リトライは**ServiceConfig**で制御する。再試行は`UNAVAILABLE`のような一時的なエラーに限定する。
* **効率**: **DataLoaderとBatch RPC**でN+1問題を解決し、**SelectionSetからFieldMaskへの変換**でデータ転送量を最小化する。
* **可観測性**: **OpenTelemetry**でBFFとgRPCサービスのトレースを連結し、ログには必ずリクエストIDを含める。
* **防御**: **Complexity Limit**で高負荷クエリを防ぎ、**APQ**でネットワーク負荷を軽減し、**エラーマスキング**で内部情報を漏洩させない。
