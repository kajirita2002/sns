# JWT (`jwt`) パッケージガイドライン

## 1. 概要

`jwt` パッケージは、JSON Web Token (JWT) の生成と検証を行うための統一されたインターフェースを提供します。
HS256とES256の2つの署名アルゴリズムをサポートしており、`MultiParser` を用いることで、複数のアルゴリズムで署名されたトークンを透過的に検証できます。

## 2. 責務

- `Generator` インターフェースを通じて、新しいJWTを生成する。
- `Parser` インターフェースを通じて、JWTを検証し、ペイロード（`Claims`）を抽出する。
- 複数の署名アルゴリズム（HS256, ES256）に対応した `Parser` を提供する。
- `MultiParser` を用いて、複数の `Parser` を束ね、いずれかの検証に成功すればOKとするフォールバック機構を提供する。
- `Claims`（UserID, DeviceID）を `context.Context` に格納・抽出するユーティリティを提供。

## 3. 基本的な使い方

### トークンの検証 (Parse)

`authorization` ミドルウェアなどで、HTTPリクエストの `Authorization` ヘッダーから受け取ったトークンを検証する際に使用します。

`es256` と `hs256` の両方のトークンを扱えるように、`MultiParser` をセットアップするのが一般的です。

```go
import (
    "github.com/kajirita2002/sns/go/pkg/jwt"
    "github.com/kajirita2002/sns/go/pkg/jwt/es256"
    "github.com/kajirita2002/sns/go/pkg/jwt/hs256"
)

// main.go やDIコンテナで初期化
func setupTokenParser() jwt.Parser {
    // ES256のパーサーを初期化
    es256KeySource, _, _ := es256.NewHTTPKeySource(...)
    es256Parser, _ := es256.NewParser(es256KeySource, "auth.sns/", featureFlagger)

    // HS256のパーサーを初期化
    hs256Parser := hs256.NewParser("your-secret-key", "dev.abema.io/v1")

    // 両方のパーサーを束ねる
    multiParser := jwt.NewMultiParser(es256Parser, hs256Parser)
    return multiParser
}

// ミドルウェアでの利用
func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        tokenStr := extractTokenFromHeader(r)

        claims, err := m.tokenParser.Parse(r.Context(), tokenStr)
        if err != nil {
            // 検証失敗
            next.ServeHTTP(w, r)
            return
        }

        // 検証成功。Claimsをコンテキストに保存
        ctx := jwt.WithUser(r.Context(), claims)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

### コンテキストからのClaimsの取得

認証ミドルウェアを通過した後のハンドラやユースケースでは、`jwt.FromContext` を使ってユーザー情報を取得できます。

```go
func myHandler(w http.ResponseWriter, r *http.Request) {
    claims := jwt.FromContext(r.Context())
    if !claims.Authenticated() {
        // 未認証ユーザー向けの処理
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // 認証済みユーザー向けの処理
    fmt.Fprintf(w, "Hello, user %s on device %s", claims.UserID, claims.DeviceID)
}
```

## 4. 主要なコンポーネント

- **`Claims`**: JWTから抽出されるペイロード。`UserID` と `DeviceID` を含みます。
- **`Parser`**: トークンを検証するインターフェース。
- **`Generator`**: トークンを生成するインターフェース。
- **`MultiParser`**: 複数の `Parser` を保持し、順番に検証を試みます。
- **`es256` パッケージ**: ES256アルゴリズム用の `Generator` と `Parser` を提供します。
- **`hs256` パッケージ**: HS256アルゴリズム用の `Generator` と `Parser` を提供します。
- **`WithUser(ctx, claims)`**: `Claims` をコンテキストに保存します。
- **`FromContext(ctx)`**: コンテキストから `Claims` を取得します。
