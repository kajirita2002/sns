## 🎨 スキーマ設計 & 型設計

APIの使いやすさと堅牢性は、すべてここから始まります。

---

### 1. スキーマファーストを徹底する

* 詳細:
  まず \*.graphqls というファイルにGraphQL SDL (Schema Definition Language) でAPIの仕様を記述します。その後、コマンドを実行してGoのコードを生成します。
* 理由・効果:
  APIの仕様が「唯一の正典」となり、実装が仕様から乖離することを防ぎます。チーム内での認識合わせもスムーズになります。
* **具体例**:
  **GraphQL**

  ```
  # graph/schema/user.graphqls
  type User {
    id: ID!
    name: String!
  }

  type Query {
    user(id: ID!): User
  }
  ```

### 2. 型安全性を最大限活用する

* 詳細:
  map[string]interface{} のような、何でも入る曖昧な型（いわば「魔法の箱」）に頼らず、スキーマで定義した型とGoの構造体を厳密に対応させます。
* 理由・効果:
  APIの仕様変更（フィールドの追加・削除など）があった場合、コード生成時にコンパイルエラーが発生します。これにより、実行時ではなく開発時にミスに気づくことができ、非常に安全です。
* **具体例**:
  **Go**

  ```
  // graph/model/user.go (自動生成 or 手動で定義)
  type User struct {
    ID   string `json:"id"`
    Name string `json:"name"`
  }
  // NG例: type User map[string]interface{}
  ```

### 3. Intは32bit相当であると心得る

* 詳細:
  GraphQLの仕様上、Int 型は符号付き32bit整数（約-21億〜+21億）です。データベースのIDなど、これを超える可能性がある数値には、Int64 のようなカスタムスカラーを使いましょう。
* 理由・効果:
  知らないうちに数値がオーバーフローしてバグになる事故を防ぎます。
* **具体例**:
  **YAML**

  ```
  # gqlgen.yml
  models:
    Int:
      model:
        - github.com/99designs/gqlgen/graphql.Int64
  ```

### 4. 便利な組み込みスカラーを使いこなす

* 詳細:
  gqlgen は Time, UUID などを「スカラー」として用意しています。これらをスキーマで使うと、Goの time.Time などに自動でマッピングされます。
* 理由・効果:
  日付やUUIDの面倒な変換処理を自分で書く必要がなくなり、コードが簡潔になります。
* **具体例**:
  **GraphQL**

  ```
  # graph/schema/schema.graphqls
  scalar Time

  type Todo {
    id: ID!
    text: String!
    createdAt: Time!
  }
  ```

  上記を定義すると、Goのモデルでは `CreatedAt time.Time` として扱えます。

### 5. 入力型（`input`）を「作成用」と「更新用」で分ける

* 詳細:
  データを登録するミューテーションでは CreateUserInput、更新するミューテーションでは UpdateUserInput のように、用途別に入力専用の型を定義します。
* 理由・効果:
  作成時は全フィールド必須、更新時は任意、といった制約を明確にでき、意図しない null 更新などのバグを防ぎます。
* **具体例**:
  **GraphQL**

  ```
  input CreateUserInput {
    name: String!      # 作成時は名前が必須
    email: String!     # メールアドレスも必須
  }

  input UpdateUserInput {
    name: String       # 更新時は名前は任意
    email: String      # メールアドレスも任意
  }
  ```

### 6. Nullability (`!`) を厳密に設計する

* 詳細:
  スキーマで ! を付けると「必須」、付けないと「任意」を意味します。これはGoのコード生成にも影響し、! がないとポインタ型 (\*string)、あると値型 (string) になるのが基本です。
* 理由・効果:
  「このデータは絶対に存在するはず」という業務ルールをスキーマに落とし込めます。無駄な null チェックを減らせます。
* **具体例**:
  **GraphQL**

  ```
  # スキーマ
  type User {
    name: String!      # 必須
    nickname: String   # 任意
  }
  ```

  **Go**

  ```
  // 対応するGoのモデル
  type User struct {
    Name     string  `json:"name"`
    Nickname *string `json:"nickname"` // ポインタ型になる
  }
  ```

### 7. 状態や種別は `enum` で表現する

* 詳細:
  ユーザーのステータスなど、取りうる値が限定的な文字列は enum 型として定義します。
* 理由・効果:
  不正な文字列が送られてきた場合に自動でエラーにしてくれます。タイポによるバグも防げます。
* **具体例**:
  **GraphQL**

  ```
  enum UserStatus {
    ACTIVE
    INACTIVE
    PENDING_APPROVAL
  }
  ```

### 8. IDの表現を `ID` または `UUID` に統一する

* 詳細:
  オブジェクトの一意な識別子には、ID 型か UUID スカラーを使い、プロジェクト内で方針を統一します。
* 理由・効果:
  API全体でIDのフォーマットが統一され、クライアント側のキャッシュ機構が効率的に動作します。
* **具体例**:
  **YAML**

  ```
  # gqlgen.yml でIDをGoのstringとして扱うように設定
  models:
    ID:
      model:
        - github.com/99designs/gqlgen/graphql.String
  ```

### 9. フィールドの粒度は細かく保つ

* 詳細:
  「フルネーム」(fullName) のような結合済みのフィールドより、「姓」(lastName) と「名」(firstName) のように分割したフィールドを用意します。
* 理由・効果:
  クライアントは本当に必要なデータだけを選択して取得でき、サーバー側の無駄な処理やデータ転送量を削減できます。
* **具体例**:
  **GraphQL**

  ```
  # Good
  type User {
    firstName: String!
    lastName: String!
  }

  # Bad
  type User {
    fullName: String! # クライアントが姓だけ欲しくても、常にフルネームを送る必要がある
  }
  ```

### 10. ページネーションの仕様を統一する

* 詳細:
  リストデータを返す際は、Relayの仕様に準拠した edges, node, pageInfo のような構造に統一するのが一般的です。
* 理由・効果:
  クライアント側でページネーションの実装が再利用しやすくなり、効率的なデータ取得が可能になります。
* **具体例**:
  **GraphQL**

  ```
  type UserConnection {
    edges: [UserEdge!]!
    pageInfo: PageInfo!
  }

  type UserEdge {
    cursor: String!
    node: User!
  }

  type PageInfo {
    hasNextPage: Boolean!
    endCursor: String
  }
  ```

---

## ⚙️ コード生成 & 設定 (`gqlgen.yml`)

`gqlgen.yml` は、コード生成のルールを定義する羅針盤です。

---

### 11. `gqlgen.yml` はリポジトリ直下に置く

* 詳細:
  gqlgen generate コマンドはカレントディレクトリから親を遡って gqlgen.yml を探します。プロジェクトのルートに配置しましょう。
* 理由・効果:
  誰がどこでコマンドを実行しても設定ファイルを見つけやすくなります。
* **具体例**:
  ```
  my-project/
  ├── gqlgen.yml       # ✅ ここに置く
  ├── go.mod
  ├── server.go
  └── graph/
      └── schema.graphqls
  ```

### 12. `follow-schema` レイアウトでリゾルバを分割する

* 詳細:
  gqlgen.yml で resolver: layout: follow-schema と設定します。
* 理由・効果:
  スキーマファイル単位でリゾルバが分割生成され（user.graphqls → user.resolvers.go）、見通しが良くなります。
* **具体例**:
  **YAML**

  ```
  # gqlgen.yml
  resolver:
    layout: follow-schema
    dir: graph/resolver
    filename_template: "{name}.resolvers.go"
  ```

### 13. （大規模開発なら）`worker_limit` で並列実行数を制御する

* 詳細:
  exec: worker\_limit: 20 のように、同時に実行されるGoroutine数に上限を設定します。
* 理由・効果:
  大量の並列処理によるデータベース等のリソース枯渇を防ぎ、サーバーを過負荷から守ります。
* **具体例**:
  **YAML**

  ```
  # gqlgen.yml
  exec:
    layout: "packed"
    dir: "graph/generated"
    package: "generated"
    worker_limit: 20 # 同時実行数を20に制限
  ```

### 14. `struct_tag: json` で既存モデルを再利用

* 詳細:
  gqlgen.yml で struct\_tag: json を設定します。
* 理由・効果:
  既に json:"id" タグが付いたGoの構造体を、GraphQLのために書き換える必要がなくなります。
* **具体例**:
  **YAML**

  ```
  # gqlgen.yml
  struct_tag: json
  ```

  **Go**

  ```
  // 既存のモデル
  type User struct {
      UserID string `json:"user_id"` // このタグがGraphQLの "user_id" フィールドと紐づく
  }
  ```

### 15. `autobind` で既存のGo構造体に自動接続

* 詳細:
  models セクションで autobind を使い、既存のモデルが置かれているGoパッケージを指定します。
* 理由・効果:
  gqlgen が生成するモデル用の構造体が乱立するのを防ぎ、既存のドメインモデルを直接APIで利用できます。
* **具体例**:
  **YAML**

  ```
  # gqlgen.yml
  models:
    User:
      model:
        - "github.com/my-org/my-project/internal/domain.User"
    # もしくはパッケージ全体をautobind
    autobind:
      - "github.com/my-org/my-project/internal/domain"
  ```

### 16. `models` 設定で型マッピングを明示的に定義する

* 詳細:
  autobind とは別に、特定のGraphQL型とGoの型を1対1で厳密にマッピングしたい場合に使います。
* 理由・効果:
  プロジェクト全体の型に関するルールを強制でき、一貫性を保てます。
* **具体例**:
  **YAML**

  ```
  # gqlgen.yml
  models:
    Timestamp: # スキーマで `scalar Timestamp` と定義したカスタムスカラー
      model:
        - github.com/99designs/gqlgen/graphql.Time
  ```

### 17. `@goModel` などのスキーマディレクティブを活用する

* 詳細:
  スキーマファイル内で @goModel ディレクティブを使い、Goの型を直接指定します。
* 理由・効果:
  設計意図をスキーマ自体に記述できるため、設計と実装の関連性がより明確になります。
* **具体例**:
  **GraphQL**

  ```
  # user.graphqls
  type User @goModel(model: "github.com/my-org/my-project/internal/domain.User") {
    id: ID!
    name: String!
  }
  ```

### 18. ポインタ生成のルールを `gqlgen.yml` で統一する

* 詳細:
  resolvers\_always\_return\_pointers などで、リゾルバの戻り値をポインタにするか値にするかを統一します。
* 理由・効果:
  Nullの扱い方やメモリ効率に関する方針を明確にし、実装者によるコードのブレをなくします。
* **具体例**:
  **YAML**

  ```
  # gqlgen.yml
  # すべてのリゾルバがポインタを返すように強制する
  resolvers_always_return_pointers: true
  ```

### 19. `preserve_resolver: true` で手書き実装を守る

* 詳細:
  resolver セクションで preserve\_resolver: true を設定します。
* 理由・効果:
  gqlgen generate を再実行した際に、既に実装済みのリゾルバ関数が上書きされるのを防ぎます。
* **具体例**:
  **YAML**

  ```
  # gqlgen.yml
  resolver:
    # ...
    preserve_resolver: true # デフォルトはfalse
  ```

### 20. `go generate` で生成手順を固定化する

* 詳細:
  Goのソースコードに //go:generate コメントを記述し、go generate ./... コマンドで実行します。
* 理由・効果:
  誰でも同じコマンドでコード生成を実行でき、「再現可能なビルド」を実現します。
* **具体例**:
  **Go**

  ```
  // graph/resolver/resolver.go
  package resolver

  //go:generate go run github.com/99designs/gqlgen generate

  // This file will not be regenerated automatically.
  // ...
  ```

---

## 🧠 リゾルバ実装 & コンテキスト

リゾルバは、スキーマで定義されたフィールドに命を吹き込む関数です。

---

### 21. まずは「モデル直バインド」を試みる

* 詳細:
  Go構造体のフィールド名がスキーマのフィールド名と一致する場合、リゾルバ関数を自分で書く必要はありません。
* 理由・効果:
  手書きのリゾルバを最小限に抑え、メンテナンスコストを下げます。
* **具体例**:
  **Go**

  ```
  // model
  type User struct {
      ID   string
      Name string
  }
  ```

  **GraphQL**

  ```
  # schema
  type User {
      id: ID!
      name: String! # Nameフィールドが自動でマッピングされる
  }
  ```

  この場合、`User.name` のためのリゾルバを手書きする必要はありません。

### 22. 認証情報は `context` を経由して渡す

* 詳細:
  ミドルウェアでユーザー情報を抽出し、リクエストの context に格納します。リゾルバはその context から情報を取り出します。
* 理由・効果:
  HTTP以外のプロトコルでも同じ認証ロジックを再利用でき、テストも容易になります。
* **具体例**:
  **Go**

  ```
  // ミドルウェア (http)
  func authMiddleware(next http.Handler) http.Handler {
      return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
          ctx := context.WithValue(r.Context(), "userID", "user-123")
          next.ServeHTTP(w, r.WithContext(ctx))
      })
  }
  // リゾルバ
  func (r *queryResolver) Me(ctx context.Context) (*model.User, error) {
      userID := ctx.Value("userID").(string)
      // userIDを使ってDBからユーザー情報を取得
      return r.UserService.FindByID(ctx, userID)
  }
  ```

### 23. DataLoaderでN+1問題を解決する

* 詳細:
  DataLoaderを使い、短時間に行われた同じ種類のデータ取得リクエストを1回のクエリにまとめます。
* 理由・効果:
  データベースへの問い合わせ回数が劇的に減り、パフォーマンスが大幅に向上します。
* **具体例**:
  **Go**

  ```
  // リゾルバ
  func (r *todoResolver) User(ctx context.Context, obj *model.Todo) (*model.User, error) {
      // 各Todoに対応するUserをDataLoader経由で取得
      return dataloader.For(ctx).UserLoader.Load(obj.UserID)
  }
  ```

### 24. Field Collectionで「要求されたフィールドだけ」を取得

* 詳細:
  graphql.CollectFieldsCtx を使い、クライアントが要求したフィールドのリストを取得し、DBクエリに反映させます。
* 理由・効果:
  不要なデータを取得する無駄（オーバーフェッチ）を防ぎ、DB負荷とレスポンスタイムを改善します。
* **具体例**:
  **Go**

  ```
  // リゾルバ (gormを使った例)
  func (r *queryResolver) User(ctx context.Context, id string) (*model.User, error) {
      fields := graphql.CollectAllFields(ctx) // ["id", "name", "email"] のようなリストを取得
      var user model.User
      if err := r.DB.Select(fields).First(&user, "id = ?", id).Error; err != nil {
          return nil, err
      }
      return &user, nil
  }
  ```

### 25. ディレクティブで横断的関心事を分離する

* 詳細:
  認証（@auth）や権限チェック（@hasRole）のような共通処理を「ディレクティブ」として定義します。
* 理由・効果:
  リゾルバ本体のビジネスロジックと共通処理を分離でき、スキーマの可読性が上がります。
* **具体例**:
  **GraphQL**

  ```
  # スキーマ
  directive @auth on FIELD_DEFINITION
  type Query {
    me: User! @auth # このフィールドには認証が必要
  }
  ```

  **Go**

  ```
  // ディレクティブの実装
  c.Directives.Auth = func(ctx context.Context, obj interface{}, next graphql.Resolver) (interface{}, error) {
      if ctx.Value("userID") == nil {
          return nil, fmt.Errorf("access denied")
      }
      return next(ctx)
  }
  ```

### 26. (必要なら)モデルメソッドにcontextを取り、並列実行を活かす

* 詳細:
  モデルのメソッドが context.Context を引数に取るように定義すると、gqlgen はそれらのメソッドを並列に実行しようとします。
* 理由・効果:
  I/Oバウンドな処理（例：関連データを別のAPIから取得する）をメソッド内に実装することで、GraphQLのクエリ解決時に自動的に並列化され、レスポンスタイムを短縮できます。
* **具体例**:
  **Go**

  ```
  // モデル
  type User struct {
      ID string
  }

  // モデルのメソッド
  func (u *User) Posts(ctx context.Context) ([]*Post, error) {
      // このユーザーの投稿をDBや別APIから取得する (時間がかかる処理)
      return fetchPostsByUserID(ctx, u.ID)
  }
  ```

  **GraphQL**

  ```
  # スキーマ
  type User {
      id: ID!
      posts: [Post!]!
  }
  ```

  クライアントが `posts` フィールドを要求すると、`Posts` メソッドが自動的に呼び出されます。

### 27. ディレクティブで横断関心（認可・監査・フィルタ）を表現

* 詳細:
  例：@hasRoleや独自ディレクティブで事前/事後処理を共通化。
* 理由・効果:
  コード散在を防ぎ、スキーマに意図を可視化。
* **具体例**:
  **GraphQL**

  ```
  # スキーマ
  directive @hasRole(role: Role!) on FIELD_DEFINITION
  enum Role { ADMIN USER }

  type Query {
    adminDashboard: DashboardData! @hasRole(role: ADMIN)
  }
  ```

  **Go**

  ```
  // ディレクティブの実装
  c.Directives.HasRole = func(ctx context.Context, obj interface{}, next graphql.Resolver, role model.Role) (interface{}, error) {
      userRole := getUserRoleFromContext(ctx)
      if userRole != role {
          return nil, fmt.Errorf("access denied: insufficient permissions")
      }
      return next(ctx)
  }
  ```

### 28. Null/ポインタの方針をResolver/Model両面で揃える

* 詳細:
  返却値を値orポインタにするか、Configのresolvers\_always\_return\_pointers等で統一。
* 理由・効果:
  取り回しの揺れ・バグを削減。
* **具体例**:
  **YAML**

  ```
  # gqlgen.yml
  # trueにすると、リゾルバの戻り値が常にポインタ型になり、nilを返せるようになる
  # スキーマのNullability設定と挙動を合わせやすくなる
  resolvers_always_return_pointers: true
  ```

### 29. モデル拡張やタグ付けは`@goExtraField`/`@goTag`で

* 詳細:
  ORMタグなどをスキーマ側で宣言的に付与。
* 理由・効果:
  生成モデルのドメイン適合と可読性を両立。
* **具体例**:
  **GraphQL**

  ```
  # スキーマ
  type User @goModel(
      model: "example.com/project/graph/model.User"
      fields: [
          { fieldName: "PasswordHash", binder: "..." } # DBのみに存在するフィールド
      ]
  ) {
      id: ID!
      name: String! @goTag(key: "gorm", value: "size:255")
  }
  ```

---

## 🚀 パフォーマンス最適化

プロダクション環境では、速度と安定性が信頼に直結します。

---

### 30. Query Complexity制限を必ず入れる

* 詳細:
  extension.FixedComplexityLimit(...)等で全体の複雑度を制限。
* 理由・効果:
  悪意/無自覚な高負荷クエリから守る。
* **具体例**:
  **Go**

  ```
  // server.go
  import "github.com/99designs/gqlgen/graphql/handler/extension"
  // ...
  srv := handler.NewDefaultServer(generated.NewExecutableSchema(c))
  srv.Use(extension.FixedComplexityLimit(100)) // 複雑度の上限を100に設定
  ```

### 31. “重いフィールド”にカスタム複雑度を設定

* 詳細:
  配列件数など引数に応じてComplexity関数でコスト加算。
* 理由・効果:
  実コストに近い制限でDoS耐性を高める。
* **具体例**:
  **Go**

  ```
  // gqlgen.ymlでComplexityを有効化
  // models:
  //   Query:
  //     fields:
  //       todos:
  //         complexity: ...

  // generated.goで計算ロジックを実装
  c.Query().Todos = func(ctx context.Context, obj *model.Query, limit *int) (int, error) {
      // limit引数に基づいて複雑度を動的に計算
      // limitが100なら、コストを100とする
      if limit != nil {
          return *limit, nil
      }
      return 1, nil // デフォルトは1
  }
  ```

### 32. GET/POST/OPTIONS/WSを正しく追加し、APQも有効化

* 詳細:
  AddTransport(transport.GET|POST|Options|Websocket)＋extension.AutomaticPersistedQuery。
* 理由・効果:
  CDNやブラウザキャッシュ/APQでネットワーク負荷を軽減。
* **具体例**:
  **Go**

  ```
  // server.go
  srv := handler.NewDefaultServer(generated.NewExecutableSchema(c))
  srv.AddTransport(transport.Options{})
  srv.AddTransport(transport.GET{})
  srv.AddTransport(transport.POST{})
  srv.AddTransport(transport.Websocket{ /* ... */ })

  // APQを有効化
  srv.Use(extension.AutomaticPersistedQuery{
      Cache: lru.New(100),
  })
  ```

### 33. クエリキャッシュ（LRU）を使う

* 詳細:
  SetQueryCache(lru.New(...))で解析済みクエリをキャッシュ。
* 理由・効果:
  繰り返しクエリのパース/検証コストを削減。
* **具体例**:
  **Go**

  ```
  // server.go
  srv.SetQueryCache(lru.New(1000))
  ```

### 34. WebSocketはKeepAliveを設定

* 詳細:
  KeepAlivePingIntervalでデッドな接続を検知。
* 理由・効果:
  ゴースト接続による資源浪費を防止。
* **具体例**:
  **Go**

  ```
  // server.go
  import "github.com/99designs/gqlgen/graphql/handler/transport"
  // ...
  srv.AddTransport(transport.Websocket{
      KeepAlivePingInterval: 10 * time.Second,
  })
  ```

### 35. SubscriptionsでSSEも選択肢に

* 詳細:
  HTTP/2+環境ではtransport.SSE{}も検討。
* 理由・効果:
  ネットワーク制約やインフラ事情に応じ最適な選択肢を持てる。
* **具体例**:
  **Go**

  ```
  // server.go
  // WebSocketと同様にSSEトランスポートを追加
  srv.AddTransport(transport.SSE{})
  ```

---

## 🩺 エラー処理 & 観測可能性

安定運用のためには、エラーを適切に処理し、何が起きているかを把握する仕組みが不可欠です。

---

### 36. Error Presenterで対外メッセージを一元管理

* 詳細:
  SetErrorPresenterでエラーのメッセージ/拡張を整形。
* 理由・効果:
  内部の詳細なエラー情報の漏洩を防ぎ、安全で統一されたエラーを返せます。
* **具体例**:
  **Go**

  ```
  // server.go
  srv.SetErrorPresenter(func(ctx context.Context, e error) *gqlerror.Error {
      err := graphql.DefaultErrorPresenter(ctx, e)
      // DBが見つからないエラーは "Not Found" として返す
      if errors.Is(e, gorm.ErrRecordNotFound) {
          err.Message = "The requested resource was not found."
      }
      return err
  })
  ```

### 37. Panic Recoverを設定し、障害時も安定応答

* 詳細:
  SetRecoverFuncでパニックを捕捉し、内部エラーに正規化。
* 理由・効果:
  panic が発生してもサーバープロセスが落ちるのを防ぎ、サービスを継続させることができます。
* **具体例**:
  **Go**

  ```
  // server.go
  srv.SetRecoverFunc(func(ctx context.Context, err interface{}) (userMessage error) {
      // スタックトレースなどをログに出力
      log.Printf("panic recovered: %v", err)
      return gqlerror.Errorf("Internal server error!")
  })
  ```

### 38. エラー複数件は`graphql.AddError*`で積み上げ

* 詳細:
  1リクエスト内の複数バリデーション失敗を順序付きで返す。
* 理由・効果:
  クライアント側のUX向上。
* **具体例**:
  **Go**

  ```
  // リゾルバ
  func (r *mutationResolver) CreateUser(ctx context.Context, input model.NewUser) (*model.User, error) {
      if len(input.Username) < 4 {
          // contextにエラーを追加
          graphql.AddErrorf(ctx, "Username must be at least 4 characters long")
      }
      if !isValidEmail(input.Email) {
          graphql.AddErrorf(ctx, "Email is not valid")
      }

      // contextにエラーが追加されているかチェック
      if len(graphql.GetErrors(ctx)) > 0 {
          // 複数のエラーがレスポンスに含まれる
          return nil, nil
      }
      // ...
  }
  ```

### 39. （開発環境のみ）Introspectionを有効化

* 詳細:
  extension.Introspection{}を環境変数でガードし、本番は原則オフ。
* 理由・効果:
  攻撃者がAPIの全体像を簡単に把握できてしまうリスクを減らし、セキュリティを向上させます。
* **具体例**:
  **Go**

  ```
  // server.go
  if os.Getenv("APP_ENV") != "production" {
      srv.Use(extension.Introspection{})
  }
  ```

### 40. リクエスト前後をフックしてメトリクス/監査ログ

* 詳細:
  AroundOperations等のフックで、認証状況や処理時間を記録。
* 理由・効果:
  APIのパフォーマンス監視や監査ログの記録が可能になり、運用の「観測可能性」が向上します。
* **具体例**:
  **Go**

  ```
  // server.go
  srv.AroundOperations(func(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
      start := time.Now()
      oc := graphql.GetOperationContext(ctx)
      log.Printf("operation started: %s", oc.OperationName)

      res := next(ctx)

      log.Printf("operation finished: %s in %s", oc.OperationName, time.Since(start))
      return res
  })
  ```

---

## 🚇 トランスポート・アップロード・認証

リクエストとレスポンスの玄関口を安全に保ちます。

---

### 41. WebSocketのCheckOriginを実装してCSRFを防ぐ

* 詳細:
  Upgrader.CheckOriginで許可オリジンを明示。
* 理由・効果:
  異常なWS接続を遮断。
* **具体例**:
  **Go**

  ```
  // server.go
  upgrader := websocket.Upgrader{
      CheckOrigin: func(r *http.Request) bool {
          // ここでオリジンを検証する。例：許可リストと比較
          origin := r.Header.Get("Origin")
          return origin == "https://my-allowed-domain.com"
      },
  }
  srv.AddTransport(transport.Websocket{
      Upgrader: upgrader,
  })
  ```

### 42. WebSocket InitPayloadでトークンを受け取りContextへ

* 詳細:
  InitFuncでトークンを検証し、contextに格納。
* 理由・効果:
  サブスクリプションの長寿命接続でも再検証しやすい。
* **具体例**:
  **Go**

  ```
  // server.go
  srv.AddTransport(transport.Websocket{
      InitFunc: func(ctx context.Context, initPayload transport.InitPayload) (context.Context, error) {
          // initPayloadから認証トークンを取得
          token, ok := initPayload["authToken"].(string)
          if !ok {
              return nil, fmt.Errorf("authToken not found in payload")
          }
          // トークンを検証し、ユーザー情報をcontextに追加
          userID, err := validateToken(token)
          if err != nil {
              return nil, err
          }
          return context.WithValue(ctx, "userID", userID), nil
      },
  })
  ```

### 43. ファイルアップロードはUploadスカラー＋上限設定

* 詳細:
  uploadMaxSize/uploadMaxMemoryやtransport.MultipartFormで制限を明示。
* 理由・効果:
  メモリ食い尽くしや事故を予防。
* **具体例**:
  **GraphQL**

  ```
  # schema.graphqls
  scalar Upload

  type Mutation {
      uploadFile(file: Upload!): File!
  }
  ```

  **Go**

  ```
  // server.go
  srv.AddTransport(transport.POST{})
  // ファイルアップロードのサイズ制限を設定
  srv.AddTransport(transport.MultipartForm{
      MaxUploadSize: 10 * 1024 * 1024, // 10MB
      MaxMemory:     20 * 1024 * 1024, // 20MB
  })
  ```

### 44. GET/OPTIONS/POST/WSの順序とルーティングに注意

* 詳細:
  ルータ利用時は/queryへの全リクエストをハンドラへ。
* 理由・効果:
  Playground/Subscriptions/GETクエリが正常に機能。
* **具体例**:
  **Go**

  ```
  // Goの標準httpルータを使った例
  http.Handle("/", playground.Handler("GraphQL playground", "/query"))
  http.Handle("/query", srv) // srvは設定済みのGraphQLハンドラ

  log.Printf("connect to http://localhost:%s/ for GraphQL playground", port)
  log.Fatal(http.ListenAndServe(":"+port, nil))
  ```

---

## 🛠️ テスト & 運用

品質と継続性を保つための仕組み作りです。

---

### 45. E2Eに近いテストを用意する

* 詳細:
  実際にHTTPリクエストをサーバーに送信し、返ってきたJSONレスポンスを検証するテストを書きます。
* 理由・効果:
  ミドルウェア、context の受け渡しなど、システム全体が正しく動作することを保証できます。
* **具体例**:
  **Go**

  ```
  // main_test.go
  func TestGraphQLUserQuery(t *testing.T) {
      h := handler.NewDefaultServer(generated.NewExecutableSchema(newConfig()))
      srv := httptest.NewServer(h)
      defer srv.Close()

      query := `{"query":"query { user(id: \"1\") { name } }"}`
      resp, err := http.Post(srv.URL, "application/json", strings.NewReader(query))
      assert.NoError(t, err)
      assert.Equal(t, http.StatusOK, resp.StatusCode)

      // レスポンスボディのJSONを検証...
  }
  ```

### 46. ゴールデンテストでレスポンスを固定化

* 詳細:
  代表クエリの結果をファイルに保存し、将来の差分を検知。
* 理由・効果:
  仕様変更の可視化・合意形成が容易。
* 具体例:
  (テストフレームワークに依存しますが、基本的な考え方)
  **Go**

  ```
  // my_test.go
  import "github.com/sebdah/goldie/v2"

  func TestMyQueryGolden(t *testing.T) {
      // ... (テストサーバーセットアップ)

      // クエリを実行してレスポンスボディを取得
      responseBody := executeQuery(t, `query { ... }`)

      // "goldie"ライブラリを使った例
      g := goldie.New(t)
      g.Assert(t, "my_query_response", responseBody) // responseBodyをgoldenファイルと比較
  }
  ```

### 47. `tools.go` で開発ツールのバージョンを固定する

* 詳細:
  tools.go ファイルを作成し、gqlgen のようなコード生成ツールの依存関係を記述します。
* 理由・効果:
  チームメンバー全員が同じバージョンの開発ツールを使うことが保証されます。
* **具体例**:
  **Go**

  ```
  // tools.go
  //go:build tools
  // +build tools

  package tools

  import (
  	_ "github.com/99designs/gqlgen"
  )
  ```

### 48. プロジェクト規模に合わせてディレクトリをドメインごとに分割する

* 詳細:
  プロジェクトが大きくなってきたら、ビジネス上のドメインごとにスキーマやリゾルバのファイルをディレクトリで分けます。
* 理由・効果:
  コードの関心事が明確に分離され、複数のチームが並行して開発を進めやすくなります。
* **具体例**:
  ```
  graph/
  ├── domain/
  │   ├── product/
  │   │   ├── product.graphqls
  │   │   └── product.resolvers.go
  │   └── user/
  │       ├── user.graphqls
  │       └── user.resolvers.go
  ├── generated/
  └── model/
  ```

### 49. まずは公式チュートリアルの構成から始める

* 詳細:
  gqlgen init で生成される graph/ ディレクトリ構成は、多くのプロジェクトにとって良い出発点です。
* 理由・効果:
  gqlgen のお作法に早く慣れることができます。プロジェクトの成長に応じて構成を見直していくのが成功への近道です。
* **具体例**:
  ```
  # gqlgen init直後の基本的な構成
  .
  ├── gqlgen.yml
  ├── graph
  │   ├── generated
  │   │   └── generated.go
  │   ├── model
  │   │   └── models_gen.go
  │   ├── resolver.go
  │   ├── schema.graphqls
  │   └── schema.resolvers.go
  ├── go.mod
  ├── go.sum
  └── server.go
  ```
