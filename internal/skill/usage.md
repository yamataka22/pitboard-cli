## 使い方

- まず `pitboard space show` で進捗カラム、メンバー、プロジェクト、ラベルを確認する。既定以外のスペースは `pitboard space show ID` で確認し、task、todo、comment の各コマンドに `--space ID` を付ける
- カラム、メンバー、プロジェクト、ラベルは ID か名前で指定する。数字だけなら ID。同名が複数あれば ID を使う。以下の MEMBER は ID、名前または自分を表す me
- TASK はタスク番号、TODO はそのタスク内の TODO 番号。どちらも JSON の number を使う。返信先は親コメントの id
- 一覧には `--page N`、`--per-page N`（最大 200）、`--all`（全ページ）が使える。全件の集計では `--all` を付ける
- 日付は今日を基準に計算して YYYY-MM-DD、期限時刻は日本時間の HH:MM で渡す

## 調べる

- `pitboard task list [--kind task|issue|all] [--mine|--assignee MEMBER|none] [--owner MEMBER] [--reported-by MEMBER] [--state S] [--progress ID|NAME] [--project ID|NAME|none] [--label ID|NAME] [--point P|none] [--archived none|only|all] [--progress-changed-since DATE] [--progress-changed-until DATE] [-q TEXT] [--sort code|updated|created|progress_changed|position] [--order asc|desc]`
- `pitboard task show TASK` で本文、TODO、コメント、関連タスクを確認する
- `pitboard todo list [--mine|--assignee MEMBER] [--owner MEMBER] [--requested-by MEMBER] [--status open|done|all]` は既定で未完了。担当者の指定があればその人の分、なければ全体で判定する。完了も含めるには `--status all`
- `pitboard todo show TASK TODO` で担当者別の完了、期限、説明を確認する
- `pitboard comment list [--filter all|mine|mentions] [--unread]` はスレッド単位。mine は自分が起票・担当・コメントしたタスク、mentions は自分宛ての発言があるスレッド
- `pitboard auth status` と `pitboard doctor` で認証と接続を確認する

## よく使う検索

- マイタスクの進行中は `pitboard task list --mine --kind task --state in_progress`。滞留を調べるときは progress_changed_at を見る
- マイ起票は `pitboard task list --reported-by me --sort position`。自己担当も含めるなら `--owner me` を使う
- 9月1日以降にリリース完了に入ったタスクは `pitboard task list --kind task --progress リリース完了 --progress-changed-since 2026-09-01 --all`。完了列すべてなら `--progress リリース完了` を `--state done` に替える。期間指定時はアーカイブ済みも含む
- 自分が依頼して相手の担当分が残っているものは `pitboard todo list --requested-by me --assignee 鈴木`
- 自分宛ての未読は `pitboard comment list --filter mentions --unread`。各発言の mentioned と unread が両方 true のものを確認する

## 書き込む

読み書きトークンと `--yes` が必要。ユーザーの意図と対象を確認し、重複作成を避けるため既存のタスクや TODO を先に調べる。FILE はファイルパス、TEXT は本文。どちらも `-` で標準入力を読める。1回の実行で標準入力を使えるのは1項目だけ。

- `pitboard task create --name NAME [--document FILE|-] [--kind task|issue] [--project ID|NAME] [--point P] [--label ID|NAME] [--assignee MEMBER] [--progress ID|NAME] --yes`
- `pitboard task assign TASK --to MEMBER|none --yes` で担当変更。none で解除
- `pitboard task move TASK --to ID|NAME|none --yes` で進捗変更。none で進捗なしに戻す。アーカイブは解除され、イシューはタスクになる
- `pitboard task point TASK --to h1|h4|d1..d5|none --yes` でサイズ変更
- `pitboard task archive TASK --yes` と `pitboard task unarchive TASK --yes` でアーカイブと解除
- `pitboard todo create TASK --name NAME [--document FILE|-] [--assignee MEMBER] [--due-date DATE] [--due-time TIME] [--comment TEXT|-] --yes`。複数人には `--assignee` を繰り返す。`--comment` は他の担当者への依頼文。時刻を指定する場合は期限日も必要
- `pitboard todo edit TASK TODO [--name NAME] [--document FILE|-] [--owner MEMBER] [--set-assignees MEMBER,...|--clear-assignees] [--due-date DATE] [--due-time TIME] [--clear-due|--clear-due-time] --yes`。`--set-assignees` は全員を置き換えるので、残す人も指定する（繰り返し・カンマ区切り可）。`--clear-assignees` は全員を外す。`--clear-due` は日時を、`--clear-due-time` は時刻だけを外す
- `pitboard todo done TASK TODO [--assignee MEMBER|--whole] [--comment TEXT|-] --yes` と `pitboard todo reopen TASK TODO [--assignee MEMBER|--whole] --yes` は既定で自分の担当分。全体を変更する意図が明確なときだけ `--whole` を使う。done の `--comment` は起票者への完了報告
- `pitboard comment add TASK --body TEXT|- [--todo TODO|--reply-to COMMENT_ID] [--mention ID|NAME] --yes`。TODO 宛ては `--todo`、既存の親への返信は `--reply-to`。`--mention` は繰り返し可。本文中の @名前 だけではメンションにならない

## 出力

- `--json` で ok / data / summary / context を返す。パイプ時は自動。例は `pitboard task show 42 --json --fields todos,comments`。`--fields` は data 直下または配列の各要素のキーを選ぶ
- エラー時は message と hint を確認する。終了コードは 1 引数、2 対象なし、3 認証、4 権限、5 CLI 更新が必要、6 ネットワーク、7 サーバー
