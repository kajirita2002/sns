# Base58エンコーディング (`base58`) パッケージガイドライン

## 1. 概要

`base58` パッケージは、バイトスライスとBase58エンコードされた文字列との間で相互変換を行うためのユーティリティを提供します。
この実装は、Bitcoinなどで使用されるBase58Checkエンコーディングとは異なり、チェックサムを含まない純粋なBase58エンコーディングです。可読性を高めるために、似通った文字（`0`, `O`, `I`, `l`）がアルファベットから除外されています。

## 2. 責務

- バイトスライスをBase58形式の文字列にエンコードする。
- Base58形式の文字列を元のバイトスライスにデコードする。

## 3. 主要な機能

- **`Encode(b []byte) string`**:
  バイトスライスのデータをBase58文字列にエンコードします。

- **`Decode(b string) []byte`**:
  Base58文字列をデコードして、元のバイトスライスを返します。入力文字列にBase58で使用されない文字が含まれている場合、空のスライスが返されます。

## 4. 基本的な使い方

### エンコード

```go
import (
    "fmt"
    "github.com/kajirita2002/sns/go/pkg/base58"
)

func main() {
    data := []byte("Hello, Base58!")
    encodedString := base58.Encode(data)
    fmt.Println(encodedString) // 例: "9Ajdvzr6w3F2"
}
```

### デコード

```go
import (
    "fmt"
    "github.com/kajirita2002/sns/go/pkg/base58"
)

func main() {
    encodedString := "9Ajdvzr6w3F2"
    decodedBytes := base58.Decode(encodedString)
    fmt.Println(string(decodedBytes)) // "Hello, Base58!"
}
```

### 不正な文字を含む場合のデコード

```go
import (
    "fmt"
    "github.com/kajirita2002/sns/go/pkg/base58"
)

func main() {
    // '0' はBase58のアルファベットに含まれない
    invalidString := "9Ajd0vzr6w3F2"
    decodedBytes := base58.Decode(invalidString)
    fmt.Println(len(decodedBytes)) // 0
}
```