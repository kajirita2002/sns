ち# Go言語によるマイクロサービスアーキテクチャガイドライン

## 1. 概要

このドキュメントは、本プロジェクトにおけるGo言語を用いたマイクロサービスアーキテクチャの設計原則と実装ガイドラインを定めるものです。
一貫性、保守性、拡張性の高い開発を目指します。

## 2. 全体アーキテクチャ

本プロジェクトは、**マイクロサービスアーキテクチャ**を採用しています。主要なコンポーネントは以下の通りです。

-   **BFF (Backend for Frontend) サービス**:
    -   クライアント（フロントエンド）からの唯一のエントリポイント。
    -   GraphQL APIを提供し、クライアントの要求に応じて各ドメインサービスから情報を集約・整形します。
    -   ビジネスロジックは持たず、プロトコル変換とデータのアグリゲーションに責務を特化します。
-   **ドメインサービス**:
    -   `user`, `post`, `socialgraph` など、特定のビジネスドメインに責務を持つサービス群。
    -   gRPC APIを内部向けに提供します。
    -   各サービスは独立したデータベースを所有します。

## 3. 基本設計原則

-   **クリーンアーキテクチャ**: 依存関係の方向を一定に保ち、ビジネスロジックをフレームワークやインフラストラクチャから分離します。
-   **ドメイン駆動設計 (DDD)**: 各ドメインサービスは、ドメインモデルを中心に設計されます。
-   **スキーマファースト開発**: APIの仕様（GraphQLスキーマ、Protobuf定義）を最初に設計し、それに基づいてコードを自動生成・実装します。
-   **横断的関心事の共通化**: ロギング、トレーシング、設定管理などの共通機能は `go/pkg` パッケージに集約し、全サービスで再利用します。

## 4. ディレクトリ構造

各サービスは、標準化されたディレクトリ構造に従います。

```
go/services/{service_name}/
├── cmd/server/          # サーバー起動のエントリポイント
├── domain/                # ドメイン層
│   ├── model/             # ドメインモデル (Entity, Value Object)
│   ├── repository/        # リポジトリのインターフェース
│   └── service/           # ドメインサービス
├── usecase/               # ユースケース層 (アプリケーション固有のビジネスロジック)
│   ├── command/           # (CQRS) コマンド (状態変更)
│   └── query/             # (CQRS) クエリ (状態取得)
├── interface/             # インターフェース層 (アダプター)
│   ├── handler/           # gRPC/GraphQLハンドラ
│   └── dataloader/        # (BFF) DataLoader
└── infrastructure/        # インフラストラクチャ層
    ├── postgres/          # PostgreSQLリポジトリ実装
    └── grpc/              # (BFF) gRPCクライアント
```

## 5. レイヤードアーキテクチャ

各サービスは、クリーンアーキテクチャに基づいた以下の4層構造を基本とします。

1.  **Domain Layer**:
    -   ビジネスの核となるルールとエンティティを定義します。
    -   他のレイヤーに依存しません。
    -   `domain/model`, `domain/repository`, `domain/service` に配置されます。

2.  **Usecase Layer** (Application Business Rules):
    -   アプリケーション固有のビジネスロジックを実装します。
    -   Domain Layerのエンティティやリポジトリインターフェースを利用して、ユースケースを実現します。
    -   `socialgraph` サービスでは、CQRSパターンを適用し、`usecase/command` と `usecase/query` に責務を分割しています。

3.  **Interface Adapter Layer**:
    -   Usecaseと外部の世界（UI, Web, DB）との間のデータ変換を行います。
    -   gRPCハンドラ、GraphQLリゾルバ、リポジトリの実装などが含まれます。
    -   `interface/handler`, `infrastructure/postgres` などに配置されます。

4.  **Frameworks & Drivers Layer**:
    -   フレームワーク、データベース、Webサーバーなどの具体的なツール群。
    -   `cmd/server` でのサーバー起動処理や、`go/pkg` のライブラリ群がこれに相当します。

依存関係は常に外側から内側（`Frameworks` -> `Interface` -> `Usecase` -> `Domain`）に向かいます。

## 6. API設計

### 6.1 BFF (GraphQL)

-   クライアント向けのAPIは `gqlgen` を用いたGraphQLとします。
-   スキーマファースト開発を徹底し、`graphql/schema` にスキーマを定義します。
-   N+1問題は `interface/dataloader` に実装されたDataLoaderパターンで解決します。

### 6.2 ドメインサービス (gRPC)

-   サービス間通信はgRPCを使用します。
-   API定義は `proto/` ディレクトリにProtobufファイルとして管理します。
-   `buf` を用いて、コード生成とLint、破壊的変更の検知を行います。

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

## 8. 横断的関心事 (Cross-Cutting Concerns)

プロジェクト全体で利用する共通機能は `go/pkg/` に集約されています。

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

## 9. まとめ

本プロジェクトは、クリーンアーキテクチャとドメイン駆動設計の原則に基づき、Go言語の特性を活かした堅牢でスケーラブルなマイクロサービスシステムを目指します。
各サービスは明確に責務が分離され、`go/pkg` に集約された共通基盤によって、一貫性と開発効率が担保されています。
開発者はこのガイドラインを遵守し、設計思想を理解した上で実装を行うことが求められます。
