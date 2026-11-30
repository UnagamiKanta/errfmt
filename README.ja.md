# errfmt

[English](README.md)

errfmt は、Go のエラー返却に関数名やメソッド名を付け、エラーメッセージの書式をそろえる CLI です。CI では `-check` で変更が必要な箇所を検出できます。

## インストール

`go install` で errfmt をインストールします。最低対応の Go バージョンは [go.mod](go.mod) に記載しています。

```sh
go install github.com/UnagamiKanta/errfmt@latest
```

インストール先を `PATH` に含めてください。インストール先は `GOBIN` で指定でき、未設定の場合は通常 `$(go env GOPATH)/bin` です。

## 使い方

整形する Go モジュールのディレクトリで実行します。

```sh
errfmt -check ./...  # 変更候補を表示
errfmt -w ./...      # ソースファイルに変更を適用
```

`-check` と `-w` はどちらか一方を指定します。引数には Go のパッケージパターンを渡します。省略時は `.` です。現在のビルド条件で選ばれるメインモジュールのソースとテストが対象です。生成ファイル、`vendor`、依存モジュールは対象外です。

| 終了コード | 意味 |
| --- | --- |
| `0` | `-check` で変更候補なし、または `-w` が成功 |
| `1` | `-check` で変更候補あり。ファイル、行番号、置換前後を標準出力に表示。書き込みなし |
| `2` | 引数、パッケージの読み込み、型検査、書き込みなどでエラー。詳細を標準エラー出力に表示 |

### プロジェクトでバージョンを固定する

ローカルと CI で同じバージョンを使うには、対象モジュールのディレクトリで errfmt をツール依存関係に追加します。

```sh
go get -tool github.com/UnagamiKanta/errfmt@latest
go tool errfmt -check ./...
go tool errfmt -w ./...
```

選ばれたバージョンはプロジェクトの `go.mod` に記録されます。追加時に、プロジェクトの最低 Go バージョンが引き上げられることがあります。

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

既定ではこの直接返却を維持します。`errfmt -w -wrap-direct` を実行すると、エラー分岐が次のように変わります。必要に応じて標準ライブラリの `fmt` がインポートされます。

```go
if err != nil {
    return nil, fmt.Errorf("Repository.FindUser: %w", err)
}
```

接頭辞は、構造体のメソッドでは `型名.メソッド名`、それ以外では関数名またはメソッド名です。値レシーバーとポインターレシーバーで表記は共通です。

### 整形対象とエラーの扱い

- 最後の戻り値が `error` の名前付き関数・メソッドで、`if err != nil` の本体が単一の `return` であり、最後の返却式が条件と同じエラー変数か、対応する `fmt.Errorf` 呼び出しの場合に整形します。
- 既存の `fmt.Errorf` は、書式文字列のリテラルに修飾なしの `%v` または `%w` が一つあり、そのエラー変数だけを書式引数に取る場合が対象です。元の文言は接頭辞に置き換わり、動詞はどちらも `%w` に統一されます。たとえば `fmt.Errorf("lookup failed: %v", err)` は `fmt.Errorf("Repository.FindUser: %w", err)` になります。
- 既存の `%v` を `%w` に変換すると、呼び出し元は `errors.Is` や `errors.As` で原因をたどれるようになります。
- `-check` または `-w` に `-wrap-direct` を付けると、直接返却も整形対象になります。`errors.Is` と `errors.As` で原因をたどれますが、返す値とその具象型が変わります。`io.Reader` の `io.EOF` のように特定の値をそのまま返す必要がある場合は、直接返却を維持してください。

## 開発

リポジトリのルートからテストを実行できます。

```sh
go test ./...
```

## ライセンス

[MIT License](LICENSE) で公開しています。
