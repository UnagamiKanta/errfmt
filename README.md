# errfmt

Go のエラー処理を、エラーを返す関数・メソッドの宣言名に合わせて一括整形する CLI の仕様案です。リポジトリ名とツール名は仮称です。現在は v0.1 の設計段階です。

たとえば次のコードを開発者が書きます。

```go
func (r repo) FindUser(ctx context.Context, id ID) (*User, error) {
    user, err := r.db.Lookup(ctx, id)
    if err != nil {
        return nil, err
    }
    return user, nil
}
```

予定している `go tool errfmt -w ./...` を実行すると、エラー分岐は次の形になります。

```go
return nil, fmt.Errorf("FindUser: %v", err)
```

直接返したエラーをこの形に変えると、エラー値の同一性と原因への経路が失われます。原因を保持したい箇所では `fmt.Errorf("%w", err)` と書くと、整形結果にも `%w` が残ります。

- [v0.1 仕様と受け入れ条件](docs/spec-v0.1.md)
- [解析・書き換え・検証の設計](docs/design-v0.1.md)
