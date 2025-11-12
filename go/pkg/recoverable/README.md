# パニックリカバリ (`recoverable`) パッケージガイドライン

## 1. 概要

`recoverable` パッケージは、ゴルーチン内で発生した `panic` をキャッチし、アプリケーション全体のクラッシュを防ぐためのユーティリティを提供します。
`panic` が発生した場合、それを回復（recover）し、エラーとして処理することで、サーバーの堅牢性を高めます。

## 2. 責務

- `panic` をキャッチし、通常の `error` として扱う仕組みを提供する。
- `panic` が発生した際に、その情報をログに出力する。
- `errgroup.Group` をラップし、`panic` を起こしても安全なゴルーチンのグループ管理機能を提供する。

## 3. 基本的な使い方

### `Go(f func())`

エラーを返さない単純なゴルーチンを安全に実行したい場合に使用します。

```go
import "github.com/kajirita2002/sns/go/pkg/recoverable"

func main() {
    // このゴルーチン内でpanicが発生しても、アプリケーションは停止しない
    recoverable.Go(func() {
        // ... 何らかの処理
        mightPanic()
    })

    // ... 他の処理を続ける
}
```

### `Group`

`errgroup.Group` と同様に、複数のゴルーチンの完了を待ち合わせたり、エラーハンドリングを行ったりする場合に使用します。
`Go` メソッドで実行された関数内で `panic` が発生すると、`Wait()` は `recoverable.ErrPanic` をラップしたエラーを返します。

```go
import (
    "context"
    "fmt"
    "github.com/kajirita2002/sns/go/pkg/recoverable"
)

func main() {
    // WithContext を使って、キャンセル可能なグループを作成
    group, ctx := recoverable.NewGroupWithContext(context.Background())

    // 1つ目のゴルーチン
    group.Go(func() error {
        // ...
        return nil
    })

    // 2つ目のゴルーチン（panicを起こす可能性）
    group.Go(func() error {
        panic("something went wrong")
        return nil
    })

    // すべてのゴルーチンの完了を待つ
    if err := group.Wait(); err != nil {
        // 2つ目のゴルーチンで発生したpanicがエラーとして補足される
        fmt.Printf("An error occurred: %v\n", err)
        if errors.Is(err, recoverable.ErrPanic) {
            fmt.Println("This was a panic!")
        }
    }
}
```

## 4. 主要な機能

- **`Go(f func())`**: `panic` を回復する新しいゴルーチンを開始します。
- **`NewGroup() *Group`**: 新しい `recoverable.Group` を作成します。
- **`NewGroupWithContext(ctx)`**: コンテキストに関連付けられた新しい `Group` を作成します。
- **`group.Go(f func() error)`**: グループ内で `panic` を回復する新しいゴルーチンを開始します。
- **`group.Wait() error`**: グループ内のすべてのゴルーチンが完了するのを待ち、最初のエラー（`panic` から変換されたエラーを含む）を返します。
- **`ErrPanic`**: `panic` が回復された場合に返されるエラーのベースとなるセンチネルエラーです。

```