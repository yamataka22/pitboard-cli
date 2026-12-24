# AI エージェントと使う

CLI はフィルタとフィールドを提供し、それをどう組み合わせるかは AI（とユーザー）が決めます。

## 仕組み

1. `pitboard skill install` が `~/.claude/skills/pitboard/SKILL.md` を書きます。ユーザー全体の設定なので、Claude Code をどのディレクトリで起動しても使えます。中身は「`pitboard skill show` を実行して従う」という入口だけです
2. ユーザーが自然言語で頼むと、Claude Code は SKILL.md に従って `pitboard skill show` を実行し、pitboard の決まりと語彙（pitboard から取る。ログインしていない・つながらないときは CLI に同梱の控え）と、コマンドの使い方（CLI に同梱）を読みます。そのうえで、`pitboard` コマンドを組み立てて実行し、JSON を読んで答えます
3. 全コマンドは `--json`（パイプ時は自動）で同じ形の JSON を返します。`summary` を読んでから必要なら `data` を見る、エラー時は `message` と `hint` を確認する、という約束です

Claude Code は依頼文からスキルの要否を判断します。「タスク」や「pitboard」が含まれていれば拾いますが、拾わない場合は「pitboard で」と一言添えるか、`/pitboard` とスキル名を明示してください。

Codex は `pitboard skill install --target codex` が表示する1行を `AGENTS.md` に足します。

## 頼み方の例

```
自分が担当のタスクのうち、8/31〜9/4 にリリース完了になったものの番号とタイトルを教えて
```

AI は `space show` でカラム名を確認してからこう組み立てます。

```sh
pitboard task list --kind task --mine --progress リリース完了 \
  --progress-changed-since 2026-08-31 --progress-changed-until 2026-09-04 \
  --all --json --fields number,name
```

「完了になったもの」とだけ言われた場合、done 扱いのカラムが複数あるスペースでは AI がどのカラムか確認するか、`--kind task --state done` でまとめて取ります。

次のような依頼もできます。

- 「進行中で1週間以上動いていないタスクは？」→ `--kind task --state in_progress` で取り、`progress_changed_at` が古いものを挙げる
- 「担当が決まっていないタスクを一覧して」→ `--kind task --assignee none`
- 「マイ起票をボードの順で見せて」→ `task list --reported-by me --sort position`
- 「自分宛ての未読を要約して」→ `comment list --filter mentions --unread --all` でスレッドを取得し、各発言の `mentioned` と `unread` を確認する
- 「#42 の内容を要約して」→ `task show 42`
- 「『週報を書く』を自分の担当で着手中に作って」→ `space show` で着手中カラムの名前を確認し、`task create --name "週報を書く" --assignee me --progress 着手中 --yes`（ID でもよい）
- 「#42 に『レビューお願いします』と鈴木さん宛にコメントして」→ `comment add 42 --body "レビューお願いします" --mention 鈴木 --yes`（同名が複数いれば `space show` で ID を確認して指定）

### 複数人への依頼を追う

「自分が依頼した TODO で、鈴木さんの担当分が残っているものは？」と頼むと、AI は次のように検索します。

```sh
pitboard todo list --requested-by me --assignee 鈴木 --status open --all \
  --json --fields task,number,name,due_date,due_time,assignees
```

「タスク #42 の TODO #3 を自分の分だけ完了して、起票者に報告して」と頼まれたら、`pitboard todo show 42 3` で担当と起票者を確認します。自分が依頼を受けた担当者なら、次のコマンドで自分の分を完了し、起票者に報告できます。

```sh
pitboard todo done 42 3 --comment "確認しました" --yes
```

`--whole` は TODO 全体に適用されます。ほかの担当者のマイTODO にも影響するので、全体を変更する依頼にだけ使います。

## 書き込みの安全装置

- タスク、TODO、コメントの書き込みには `--yes` が必要です
- `skill show` が出す説明は AI に「書く前にユーザーの意図を確認する」「二重作成を避けるため既存を確認する」と指示しています
- 読み取り専用トークンを AI に渡しておけば、書き込みは API 側で拒否されます

## 個人コマンドとして保存する

同じ依頼を繰り返すなら、AI に頼んで Claude Code の個人コマンドにしておけます。AI に「今のやり取りを `/weekly-done` にして」と頼めば作ってくれます。

```markdown
<!-- ~/.claude/commands/weekly-done.md -->
今日の日付から今週の月曜日を求め、
`pitboard task list --kind task --progress リリース完了 --progress-changed-since <月曜日> --all --json` を実行して、
担当者ごとにまとめて報告して。
```

`~/.claude/skills/pitboard/` はスキルを読み込む入口、`~/.claude/commands/` はユーザー自身の頼み方の定型文、という2層です。前者は `skill install` で上書きされるので編集しないでください。

## 定期的に動かす

内容が決まっているタスクなら AI を挟まず、cron や launchd から CLI を直接呼ぶのが確実です。

```sh
# 毎週木曜 9:00 に「週報を書く」を自分の担当・着手中で作る（カラム名を変えたら壊れるので、固定したいなら space show の id を使う）
0 9 * * 4 pitboard task create --name "週報を書く" --point h4 --assignee me --progress 着手中 --yes
```

二重作成を避けるなら、先に `pitboard task list -q "週報を書く" --progress-changed-since <今週の月曜>` で確認します。

判断が要る場合（先週の完了を見て今週のレビュータスクを作る等）は、非対話で Claude Code を呼びます。

```sh
claude -p "/weekly-review" --allowedTools "Bash(pitboard:*)"
```

- 書き込みには読み書きトークンが必要です。cron 用に別のトークンを発行するのが安全です
- macOS の cron はスリープ中の実行を飛ばします。launchd の `StartCalendarInterval` なら起動後に実行されます。二重実行に備えて、上の重複確認を入れておいてください
