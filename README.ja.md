# errfmt

[English](README.md)

errfmt は、Go のエラー返却に関数名やメソッド名を付け、エラーメッセージの書式をそろえる CLI です。CI では `-check` で変更が必要な箇所を検出できます。

## インストール

整形したい Go モジュールのディレクトリで、errfmt をツール依存関係として追加します。

```sh
go get -tool github.com/UnagamiKanta/errfmt/cmd/errfmt@latest
```

ツールとそのバージョンは、プロジェクトの `go.mod` に記録されます。追加時に、プロジェクトの最低 Go バージョンが errfmt の [go.mod](go.mod) の指定まで引き上げられることがあります。

## 使い方

Go モジュールのディレクトリで実行します。

```sh
go tool errfmt -check ./...  # 変更候補を表示
go tool errfmt -w ./...      # ソースファイルに変更を適用
```

`-check` と `-w` はどちらか一方を指定します。引数には Go のパッケージパターンを渡します。省略時は `.` です。現在のビルド条件で選ばれるメインモジュールのソースとテストが対象です。生成ファイル、`vendor`、依存モジュールは対象外です。

| 終了コード | 意味 |
| --- | --- |
| `0` | `-check` で変更候補なし、または `-w` が成功 |
| `1` | `-check` で変更候補あり。ファイル、行番号、置換前後を標準出力に表示。書き込みなし |
| `2` | 引数、パッケージの読み込み、型検査、書き込みなどでエラー。詳細を標準エラー出力に表示 |

### 単体バイナリをインストールする

複数のプロジェクトで共通のバイナリを使う場合は、このリポジトリをクローンし、ルートで `go install ./cmd/errfmt` を実行します。インストール先は `GOBIN` です。未設定の場合は通常 `$(go env GOPATH)/bin` です。バイナリを `PATH` に追加すると、`errfmt -check ./...` や `errfmt -w ./...` を実行できます。

## 整形例

```go
func (r *Repository) FindUser(id string) (*User, error) {
    user, err := r.lookup(id)
    if err != nil {
        return nil, err
    }
    return user, nil
}
```

`-w` を実行すると、エラー分岐が次のように変わります。必要に応じて標準ライブラリの `fmt` がインポートされます。

```go
if err != nil {
    return nil, fmt.Errorf("Repository.FindUser: %v", err)
}
```

接頭辞は、構造体のメソッドでは `型名.メソッド名`、それ以外では関数名またはメソッド名です。値レシーバーとポインターレシーバーで表記は共通です。

### 整形対象とエラーの扱い

- 最後の戻り値が `error` の名前付き関数・メソッドで、`if err != nil` の本体が単一の `return` であり、最後の返却式が条件と同じエラー変数か、対応する `fmt.Errorf` 呼び出しの場合に整形します。
- 既存の `fmt.Errorf` は、書式文字列のリテラルに修飾なしの `%v` または `%w` が一つあり、そのエラー変数だけを書式引数に取る場合が対象です。元の文言は接頭辞に置き換わり、動詞は維持されます。たとえば `fmt.Errorf("lookup failed: %w", err)` は `fmt.Errorf("Repository.FindUser: %w", err)` になります。
- エラーの直接返却は `%v` を使って新しいエラーを作るため、元のエラーとの直接比較や型アサーションの結果が変わり得ます。`errors.Is` や `errors.As` で原因をたどる必要がある箇所では、整形前に `fmt.Errorf("%w", err)` を使ってください。

## 開発

リポジトリのルートからテストを実行できます。

```sh
go test ./...
```

## ライセンス

[MIT License](LICENSE) で公開しています。
