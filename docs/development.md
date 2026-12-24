# 開発

- Go。cobra + 標準ライブラリの `net/http`。ビジネスロジックは持たない
- HTTP クライアントは `internal/client` に閉じ、コマンドはそれを呼んで `internal/output` に渡すだけ
- API の仕様は pitboard 本体側（非公開）。CLI はその薄い皮
- `--help` の文言とコマンドリファレンス（`docs/commands/`）は日本語。エラーメッセージは API 側と揃えて英語

```sh
make test        # gofmt / vet / test。API は httptest でスタブ。実サーバーは不要
make build       # ./pitboard を作る
make install     # go の bin に入れる（mise 管理の Go なら shim も作り直す）
make docs        # docs/commands/ を cobra の定義から生成し直す
```

## ローカルで `pitboard` コマンドとして使う

`make install` で `go install` されます。入る場所は `go env GOBIN`（未設定なら `~/go/bin`）です。mise で Go を入れている場合は mise の shim 経由で `pitboard` が使えます（`make install` が `mise reshim` まで行います）。コードを変えたら `make install` し直します。

ローカルの pitboard（`bin/dev` で起動した HTTPS）に向ける方法は [configuration.md](configuration.md) を参照してください。

## ドキュメント

- `README.md`: 入口。インストールと最低限の使い方はここで完結させる。コマンド1つずつの説明は `docs/commands/`
- `docs/commands/`: コマンドリファレンス。`make docs` で生成するので手で編集しない。説明を変えるときは Go 側の `Short` / `Long` / フラグの説明文を直す
- `docs/concepts.md`: pitboard の語彙
- `docs/ai.md`: AI エージェントとの使い方
- `docs/configuration.md`: 設定、トークン、開発環境への向け方
- `internal/skill/`: AI が実行時に読む短い指示。`go:embed` でバイナリに入る。docs へのリンクは置かない（AI はリンク先を持っていない）
  - `entry.md`: `skill install` が `~/.claude/skills/pitboard/SKILL.md` に書く入口。`pitboard skill show` を実行させるだけ。`description` は Claude Code がスキルを使う場面を判断する文なので、中身を保つ
  - `usage.md`: コマンドの使い方。コマンドやフラグを足したらここを直す
  - `rules.md`: pitboard の決まりと語彙の控え。正は pitboard 側の `config/api/skill.md`（`GET /api/v1/skill`）で、`skill show` はそちらを優先する。サーバーから取れないときだけ使う。リリースの前に `cp ../pitboard/config/api/skill.md internal/skill/rules.md` で写す
- 届け方の分け方: 仕組みや言葉の意味の変更は pitboard の `config/api/skill.md` を直すだけで、CLI を更新していない人にも届く。コマンドの追加は `usage.md` を直して CLI をリリースする（サーバーの本文に新しいコマンドを書くと、古い CLI の AI が実行して失敗する）

## リリース

新しい検索条件や操作に対応するサーバーを先に反映します。例えば `task list --reported-by me` を旧サーバーに送ると、起票者による絞り込みが無視されることがあります。リリース前に `make docs` でリファレンスを生成し、`internal/skill/rules.md` を上記の手順で同期します。

`v*` タグを push すると GitHub Actions の goreleaser が各 OS 向けのバイナリを GitHub Releases に出します。

```sh
goreleaser release --snapshot --clean  # 任意。dist/ に出るだけで push しない
make release VERSION=0.2.0
```

`make release` は test と `goreleaser check` を通したあと、README のインストール手順にあるファイル名の版を更新してコミットし、タグを打って push します。README は Releases の実際のファイル名（`pitboard_0.2.0_darwin_arm64.tar.gz` など）を書いているためで、版が合っていなければ release ワークフローの側でも止まります。

タグと Release の消し直しは事故りやすいので、失敗したらパッチバージョンを上げて出し直します。

配布は当面 Releases のアーカイブと `go install` だけです。Homebrew tap（`brew install --cask yamataka22/tap/pitboard`）は `.goreleaser.yaml` の `homebrew_casks` のコメントを外すと有効になりますが、その前に yamataka22/homebrew-tap を作り、そこへ commit するための PAT を Actions secrets（`HOMEBREW_TAP_TOKEN`）に登録して `release.yml` の env に渡す必要があります。goreleaser 2 系では `brews`（formula）は deprecated なので cask を使います。

## 構成

```
cmd/pitboard/main.go        エントリポイント（version は ldflags で埋める）
cmd/gendocs/main.go         docs/commands/ の生成
internal/cli/               cobra のコマンド。auth / space / task / todo / comment / skill / doctor / version
internal/config/            設定（環境変数 > 設定ファイル > 既定値）
internal/client/            HTTP クライアント。エンベロープとエラー（終了コード）の変換
internal/output/            JSON / テーブル出力、--fields
internal/skill/            AI 向けの説明（entry.md / usage.md / rules.md。go:embed）
.goreleaser.yaml            リリース設定
```

## 終了コード

```
0 成功 / 1 引数エラー・--yes 無し / 2 not found / 3 認証失敗 / 4 権限不足 / 5 CLI が古い（要更新） / 6 ネットワーク / 7 サーバーエラー・レート制限
```

## API とのバージョンずれ

- CLI は `User-Agent: pitboard-cli/x.y.z` を送る。API は受け付ける CLI の下限バージョンを持っていて、それより古い CLI には `426 cli_outdated` を返す（終了コード 5、`hint` に更新方法）
- API は全レスポンスに `X-Pitboard-Api-Version` と `X-Pitboard-Min-Cli-Version` を付ける。`pitboard doctor` の `version` 項目がこれを見て、古ければ NG にする
- 開発ビルド（`dev-...`）は判定の対象外
