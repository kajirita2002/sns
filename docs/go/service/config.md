# 設定 (`config`) 実装ガイドライン

## 1. 概要

`config` パッケージは、アプリケーションの動作に必要な設定値を管理する責務を負います。環境変数からの読み込みを基本とし、アプリケーションの柔軟性とポータビリティを確保します。

## 2. 基本原則

- **環境変数による設定**: 設定値は環境変数から読み込むことを基本とします。これにより、コンテナ環境などでのデプロイが容易になります。
- **プレフィックスによる分離**: サービスごとに一意なプレフィックス（例: `SNS_USER_`）を設けることで、環境変数の衝突を防ぎます。
- **ライブラリの活用**: `github.com/kelseyhightower/envconfig` ライブラリを利用して、構造体への環境変数のマッピングを自動化します。

## 3. 実装ガイドライン

- **`Load` 関数の提供**: `envconfig.Process` をラップした `Load` 関数を提供し、アプリケーション全体で一貫した方法で設定を読み込めるようにします。
- **`Usage` 関数の提供**: `envconfig.Usage` をラップし、利用可能な環境変数の一覧をドキュメントとして出力する機能を提供します。
- **バージョニング**: ビルド時にバージョン情報を埋め込むための `Version` 関数を提供します。

## 4. 実装例: `user/config/config.go`

```go
package config

import "github.com/kelseyhightower/envconfig"

// サービス固有のプレフィックスを定義
const prefix = "SNS_USER"

//nolint:gochecknoglobals
var buildVersion string

// Load は指定されたプレフィックスで環境変数を読み込み、specにマッピングします。
func Load(spec interface{}) error {
	return envconfig.Process(prefix, spec)
}

// Usage は利用可能な環境変数を出力します。
func Usage(spec interface{}) error {
	return envconfig.Usage(prefix, spec)
}

// Version はビルド時に埋め込まれたバージョン文字列を返します。
func Version() string {
	return buildVersion
}
```

### `cmd/server/server.go` での利用例

```go
package server

// ...
import "github.com/kajirita2002/sns/go/services/user/config"
// ...

type App struct {
    // ...
	PostgresUser *postgresUserConfig
}

type postgresUserConfig struct {
    // `envconfig`タグを使って環境変数名を指定
	ReadHost string `default:"localhost" split_words:"true"`
    // ...
}

func NewApp(logger log.Logger) (*App, error) {
	app := &App{
		logger:  logger,
		version: config.Version(),
	}
    // config.Load を呼び出して設定を構造体に読み込む
	if err := config.Load(app); err != nil {
		return nil, errcode.New(err)
	}
	return app, nil
}
```
