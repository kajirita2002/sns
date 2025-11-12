# gRPCハンドラ実装ガイドライン

## 1. 概要

`interface/handler/grpc` パッケージは、gRPCリクエストのエントリポイントとしての役割を担います。リクエストを受け取り、Usecaseを呼び出し、結果をクライアントに返却する責務を持ちます。

## 2. 基本原則

- **薄い層であること (Thin Layer)**: ハンドラはビジネスロジックを含みません。責務は以下の3つに限定されます。
    1.  gRPCリクエストの受信とバリデーション。
    2.  適切なUsecaseメソッドの呼び出し。
    3.  Usecaseから返されたDTO（Data Transfer Object）をProtobufメッセージに変換して返却。
- **Usecaseへの依存**: ハンドラは `usecase` パッケージで定義されたインターフェースに依存します。
- **エラーハンドリング**: Usecaseから返されたエラーは、`pkg/errcode` を用いて適切なgRPCステータスコードに変換してクライアントに返します。

## 3. 実装ガイドライン

- **構造体**: `Service` という名前の構造体を定義し、`Unimplemented...Server` を埋め込み、依存するUsecaseをフィールドとして持ちます。
- **コンストラクタ**: `NewService` という命名規則でコンストラクタを実装し、依存するUsecaseを引数で受け取ります。
- **リクエストバリデーション**: リクエストオブジェクトが `nil` であるかなどの基本的なチェックを行います。より複雑なバリデーションはUsecase層やドメイン層に委ねます。
- **マッピング**: DTOとProtobufメッセージ間の変換を行う `to...` というプレフィックスを持つ非公開関数を実装します。

## 4. 実装例: `user/interface/handler/grpc/user.go`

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
