# フィーチャーフラグ (`featureflag`) パッケージガイドライン

## 1. 概要

`featureflag` パッケージは、アプリケーションの機能を動的に有効化・無効化したり、挙動を制御したりするためのフィーチャーフラグ機能を提供します。
複数のバックエンド（Bucketeer, 環境変数）をサポートし、統一されたインターフェースで利用できます。

## 2. 責務

- 機能のON/OFFや設定値を、コードのデプロイなしで変更する仕組みを提供する。
- `Evaluator` インターフェースを通じて、特定のユーザーや属性に基づいてフラグの状態を評価する。
- Bucketeerや環境変数など、複数の評価バックエンドをサポートする。
- `Snapshot` 機能により、リクエストの開始時点で全フラグの状態を一度に評価し、コンテキスト経由で効率的に利用できるようにする。

## 3. 基本的な使い方

### ステップ1: フラグの定義

まず、プロジェクト内の専用パッケージ（例: `featureflagid`）で、利用するフィーチャーフラグを定義します。

```go
// go/pkg/jwt/featureflagid/flag.go の例
package featureflagid

import "github.com/kajirita2002/sns/go/pkg/featureflag"

var (
    // JWTの有効期限を無視するかどうかを制御するフラグ (bool型)
    EnableNoExpiryMode = featureflag.Feature[bool]{
        ID:           "backend-jwt-enable-no-expiry-mode",
        DefaultValue: true, // デフォルト値は true
    }

    // 文字列を返すフラグの例
    ExperimentVariant = featureflag.Feature[string]{
        ID:           "experiment-A-variant",
        DefaultValue: "control", // デフォルト値は "control"
    }
)
```

### ステップ2: フラグの評価

`Evaluator` インスタンス（通常はDI経由で取得）と、評価の対象となる `Actor`（ユーザーなど）を使ってフラグの状態を取得します。

```go
import (
    "github.com/kajirita2002/sns/go/pkg/featureflag"
    "path/to/your/project/featureflagid"
)

func (s *MyService) SomeFunction(ctx context.Context, userID string) {
    // 評価の対象となるActorを作成
    actor := featureflag.NewActor(userID)

    // EnableNoExpiryModeフラグを評価
    isEnabled := s.featureFlagger.Bool(ctx, actor, featureflagid.EnableNoExpiryMode)

    if isEnabled {
        // 機能が有効な場合の処理
    } else {
        // 機能が無効な場合の処理
    }

    // 文字列フラグを評価
    variant := s.featureFlagger.String(ctx, actor, featureflagid.ExperimentVariant)
    switch variant {
    case "treatment-A":
        // ...
    default:
        // ...
    }
}
```

### ステップ3 (推奨): `Snapshot` の利用

リクエスト処理の開始点（ミドルウェアなど）で `Snapshot` を作成し、コンテキストに保存することで、処理の途中で何度も評価APIを呼び出すコストを削減できます。

```go
// ミドルウェアでのSnapshot作成
func (m *FFMiddleware) Handler(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        claims := jwt.FromContext(r.Context())
        actor := featureflag.NewActor(claims.UserID)

        // 全フラグを一度に評価してSnapshotを作成
        snapshot := m.featureFlagger.Snapshot(r.Context(), actor, featureflagid.AllFeatures)

        // Snapshotをコンテキストに保存
        ctx := featureflag.ContextWithSnapshot(r.Context(), snapshot)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// UsecaseなどでのSnapshot利用
func (u *MyUsecase) SomeFunction(ctx context.Context) {
    // コンテキストからSnapshotを取得
    ss := featureflag.SnapshotFromContext(ctx)

    // Snapshotからフラグの値を取得（評価API呼び出しは発生しない）
    if ss.Bool(featureflagid.EnableNoExpiryMode) {
        // ...
    }
}
```

## 4. 主要なコンポーネント

- **`Feature[T]`**: 単一のフィーチャーフラグを定義する構造体。IDとデフォルト値を持ちます。
- **`Actor`**: 評価の対象。通常はユーザーIDなどを指定します。
- **`Evaluator`**: フラグを評価するインターフェース。
- **`Snapshot`**: 特定のActorに対する全フラグの評価結果を保持するオブジェクト。
- **`ContextWithSnapshot` / `SnapshotFromContext`**: `Snapshot` をコンテキストに保存・取得するためのヘルパー。

## 5. 設定

挙動は主に環境変数によって制御されます。

- `ABM_FEATURE_FLAG_ENABLED`: `true` に設定すると有効になります。
- `ABM_FEATURE_FLAG_BACKEND_TYPES`: 使用するバックエンドを指定します（例: `bucketeer`, `envvar`）。カンマ区切りで複数指定可能。
- `ABM_FEATURE_FLAG_BUCKETEER_*`: Bucketeerバックエンドに関する設定（APIキーなど）。