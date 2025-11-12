# ポインター (`pointer`) パッケージガイドライン

## 1. 概要

`pointer` パッケージは、任意の値からその値へのポインタを簡単に生成するための、非常にシンプルなジェネリックヘルパー関数を提供します。

## 2. 責務

- Goの基本型や構造体リテラルなど、アドレス指定が直接できない値へのポインタを作成する手間を省く。

## 3. 基本的な使い方

構造体のフィールドに、オプショナルな値としてポインタ型が要求される場合などに便利です。

```go
import "github.com/kajirita2002/sns/go/pkg/pointer"

type UpdateUserRequest struct {
    Name  *string // 名前が変更されない場合はnil
    Email *string // メールが変更されない場合はnil
    Age   *int    // 年齢が変更されない場合はnil
}

func main() {
    // ユーザーの名前だけを更新するリクエストを作成したい
    req := UpdateUserRequest{
        // "new name" という文字列リテラルから直接ポインタを生成
        Name: pointer.From("new name"),
        // EmailとAgeは更新しないのでnilのまま
    }

    // 通常、以下のように一時的な変数を経由する必要があるが、
    // pointer.From を使うとその手間が省ける
    // newName := "new name"
    // req.Name = &newName
}
```

## 4. 主要な機能

- **`From[T any](t T) *T`**: ジェネリクスを利用して、渡された任意の値 `t` へのポインタ `*T` を返します。