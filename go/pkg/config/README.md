# 設定 (`config`) パッケージガイドライン

**[DEPRECATED] このパッケージは非推奨です。代わりに `go/pkg/env` パッケージを使用してください。**

---

## 1. 概要

`config` パッケージは、アプリケーションが実行されている環境（`local`, `development`, `production`など）を表現するための `Environment` 型を定義します。

## 2. 責務

- `Environment` 型と、それに対応する定数を提供する。

## 3. 非推奨の理由

このパッケージの機能は、より多機能で表現力豊かな `go/pkg/env` パッケージに完全に包含されています。
`env` パッケージは、短縮名への変換や環境を判定するためのヘルパーメソッドなど、より多くのユーティリティを提供します。

新規コードでは `go/pkg/env` を使用し、既存のコードも可能な限り `env` パッケージへ移行することが推奨されます。

### 移行例

**変更前:**
```go
import "github.com/kajirita2002/sns/go/pkg/config"

var env config.Environment = config.Development
```

**変更後:**
```go
import "github.com/kajirita2002/sns/go/pkg/env"

var env env.Environment = env.EnvironmentDev
```
