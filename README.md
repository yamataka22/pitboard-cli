# pitboard-cli

pitboard をターミナルと AI エージェント（Claude Code, Codex 等）から操作するための CLI です。

## インストール

### macOS / Linux

環境に合うものをターミナルで実行すると `/usr/local/bin` に入ります。

macOS（Apple Silicon）

```sh
curl -fsSL https://github.com/yamataka22/pitboard-cli/releases/download/v0.2.0/pitboard_0.2.0_darwin_arm64.tar.gz | tar xz pitboard && sudo mkdir -p /usr/local/bin && sudo mv pitboard /usr/local/bin/
```

Intel Mac の場合は、URL の `darwin_arm64` を `darwin_amd64` に置き換えてください。

Linux（x86_64）

```sh
curl -fsSL https://github.com/yamataka22/pitboard-cli/releases/download/v0.2.0/pitboard_0.2.0_linux_amd64.tar.gz | tar xz pitboard && sudo mkdir -p /usr/local/bin && sudo mv pitboard /usr/local/bin/
```

Linux（arm64）

```sh
curl -fsSL https://github.com/yamataka22/pitboard-cli/releases/download/v0.2.0/pitboard_0.2.0_linux_arm64.tar.gz | tar xz pitboard && sudo mkdir -p /usr/local/bin && sudo mv pitboard /usr/local/bin/
```

### Windows（WSL）

WSL で Claude Code を使っている場合、WSL の中は Linux なので、WSL のターミナルで次を実行します。

```sh
curl -fsSL https://github.com/yamataka22/pitboard-cli/releases/download/v0.2.0/pitboard_0.2.0_linux_amd64.tar.gz | tar xz pitboard && sudo mkdir -p /usr/local/bin && sudo mv pitboard /usr/local/bin/
```

### go install

Go が入っていれば、Releases を使わずにこれで入ります。

```sh
go install github.com/yamataka22/pitboard-cli/cmd/pitboard@latest
```

## インストールの確認

```sh
pitboard version
# pitboard-cli 0.2.0 などのバージョンが表示されたら正常にインストールされています

pitboard doctor
# 設定・トークン・API 接続・既定スペース・スキルをまとめて診断します
```

`doctor` はこの時点では `token` と `skill` が NG になります（まだログインもスキルの登録もしていないため）。次の手順を終えてからもう一度実行すると、すべて OK になります。あとで「動かない」ときも、まずこれを実行すると原因が分かります。

## 更新

インストールと同じコマンドを、もう一度実行します。そのあと `pitboard skill install` も実行してください（スキルの書き方が変わっていることがあるため）。

```sh
pitboard skill install
pitboard doctor   # すべて OK なら完了
```

pitboard の決まりや言葉の説明（スキルの中身の一部）は、CLI を更新しなくても pitboard から最新のものが届きます。CLI の更新が要るのは、新しいコマンドを使いたいときと、`doctor` が「too old」と出したときです。

## セットアップ

1. pitboard の Web で **プロフィール > アクセストークン** を開き、トークンを発行する（`pb_` で始まる。一度だけ表示）。[トークンについて](docs/configuration.md#トークンについて)
2. ログインする。所属スペースが1つならそれが既定になります。

   ```sh
   pitboard auth login
   # プロンプトでトークンを貼り付ける

   pitboard space list

   # スペースが複数ある場合、利用するスペースを指定する
   pitboard space use <ID>
   ```

## AI（Claude Code）から使う

AI に pitboard-cli の利用スキルを登録することで、以下のような自然言語での利用ができます。

```
自分が担当のタスクのうち、8/31〜9/4 にリリース完了になったものの番号とタイトルを教えて

進行中で1週間以上動いていないタスクは？

マイTODOのうち明日までに期限が来るものと、自分宛ての未読コメントを教えて
```

### スキルのインストール

```sh
pitboard skill install       # Claude Code（~/.claude/skills/pitboard/SKILL.md）
```

`pitboard skill install` は `~/.claude/skills/pitboard/SKILL.md` を書きます。ユーザー全体の設定なので、Claude Code をどのディレクトリで起動しても使えます。中身は「`pitboard skill show` を実行して従う」という入口だけで、AI は `skill show` で、pitboard から届く最新の決まりと語彙、この CLI のコマンドの使い方を読みます。Codex は `pitboard skill install --target codex` が表示する1行を `AGENTS.md` に足します。

### 使い方

任意のディレクトリで `claude` を起動し、あとは自然言語で依頼します。AI が pitboard を使わないときは「pitboard で」と添えるか、`/pitboard` とスキル名を明示します。

```
pitboard で自分が担当のタスクのうち、8/31〜9/4 にリリース完了になったものの番号とタイトルを教えて

/pitboard 担当が決まっていないタスクを一覧して
```

タスクの作成や進捗の変更、TODO の依頼・完了、コメントの投稿も頼めます。

```
pitboard #42 を鈴木さんの担当にして、リリース待ちに動かして

pitboard #42 に「画面を確認する」という TODO を作って、期限を金曜の16時にして鈴木さんと田中さんに依頼して
```

定型の依頼を[個人コマンドにする方法](docs/ai.md#個人コマンドとして保存する)と、[cron から定期実行する方法](docs/ai.md#定期的に動かす)は別にまとめています。

## コマンドを直接使う

### 自分の仕事を確認する

```sh
pitboard space show                                  # 進捗カラム・メンバーなどの名前と ID
pitboard task list --kind task --mine --state in_progress
pitboard task list --reported-by me --sort position   # マイ起票（自分の担当は除く）
pitboard todo list --mine                             # 自分の未完了分
pitboard todo list --requested-by me --status all     # 自分からほかの人への依頼
pitboard comment list --filter mentions --unread      # 自分宛ての未読があるスレッド
pitboard task show 42 --json --fields todos,comments
```

一覧を最後まで取得するには `--all` を付けます。コメントや TODO を表示しても、Web の未読や確認待ちはそのままです。

### タスクと TODO を作る

```sh
pitboard task create --name "新しい画面を公開する" --assignee me --progress 作業中 --yes
# 作成したタスクの番号が 42 の場合
pitboard todo create 42 --name "画面を確認する" --assignee 鈴木 --assignee 田中 \
  --due-date 2027-01-15 --due-time 16:00 --comment "スマホでの確認をお願いします" --yes
```

TODO の番号はタスクごとに付きます。上の例で作った TODO が #1 なら、依頼を受けた鈴木さんは次のように自分の分を完了できます。

```sh
pitboard todo show 42 1
pitboard comment add 42 --todo 1 --body "スマホで確認中です" --yes
pitboard todo done 42 1 --comment "問題ありませんでした" --yes
```

`todo done` と `todo reopen` は既定で自分の担当分に適用されます。全員の担当分が済むと TODO 全体が完了します。全体を直接変更する場合だけ `--whole` を指定してください。

全コマンドとオプションは[コマンドリファレンス](docs/commands/README.md)に、`state` や `progress_changed_at` の意味は [pitboard の語彙](docs/concepts.md)にあります。

## ドキュメント

- [コマンドリファレンス](docs/commands/README.md): 全コマンドとオプション（`--help` と同じ内容）
- [pitboard の語彙](docs/concepts.md): ボードと検索条件、TODO の完了、コメントの未読
- [AI エージェントと使う](docs/ai.md): 頼み方、個人コマンド、cron からの定期実行、書き込みの安全装置
- [設定](docs/configuration.md): 設定ファイル、環境変数、トークン、macOS の Gatekeeper、開発環境への向け方、API を直接使うことについて
- [開発](docs/development.md): ビルド、テスト、リリース

## 設計の要点

- タスクの担当者は1人までです。タスク内の TODO には複数の担当者と期限を設定できます
- **書き込みには読み書きトークンと `--yes` が必要**です
- **日付は AI（またはあなた）が計算して ISO 形式で渡します。** 「今週」「7日前」のような相対指定は CLI にはありません
- pitboard が公式に対応するのはこの CLI だけです。HTTP API を直接使うのは自己責任です（[API を直接使うことについて](docs/configuration.md#api-を直接使うことについて)）
