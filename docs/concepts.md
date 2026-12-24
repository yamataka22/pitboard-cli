# pitboard の語彙

CLI が返す値の意味です。AI に読ませる短い版は `pitboard skill show` で表示されます。

## スペース

テナントの単位です。ユーザーは複数のスペースに所属できます。トークンはユーザー単位で、所属している全スペースにアクセスできます。
CLI は `pitboard space use ID` で保存した既定スペースを使います。決まり方は [configuration.md](configuration.md) を参照してください。

`pitboard space show` で、そのスペースの語彙（進捗カラム、プロジェクト、ラベル、メンバー）が分かります。AI はコマンドを組み立てる前にこれを見ます。

## 進捗カラムと state

進捗カラム（progress）はスペースごとにユーザーが定義します。名前はスペースによって違うので、`pitboard space show` で確認し、絞り込みは `--progress <カラム名または ID>` で行うのが基本です。

`state` は進捗カラムと担当者から pitboard が導出する4値で、カラム名を知らなくても使える大まかな区分です。

| state | 条件 |
|---|---|
| `backlog` | 進捗カラムに置かれておらず、担当者もいない。`--state backlog` は `--kind` を省略すると task だけを返す（下の kind を参照） |
| `inbox` | 進捗カラムに置かれておらず、担当者はいる |
| `in_progress` | done 扱いでない進捗カラムに置かれている。担当者の有無は問わない |
| `done` | done 扱いの進捗カラムに置かれている |

Web で見ている仕事を `pitboard task list` で探すには、次の条件を使います。

| Web の表示 | 検索条件 |
|---|---|
| アサインボードの「担当未定」（進捗ありも含む） | `--kind task --assignee none` |
| アサインボードの自分の「未着手」 | `--kind task --mine --state inbox` |
| 進捗ボードの「未着手」（担当未定も含む） | `--kind task --state backlog,inbox` |
| マイタスク | `--kind task --mine` |
| マイ起票（担当未定とイシューを含み、自分の担当を除く） | `--reported-by me --sort position` |
| 自分が起票したものすべて（自己担当を含む） | `--owner me --archived all` |

`--sort position` は進捗ボードの並び順です。`--reported-by` と併用するとマイ起票と同じく、イシューと担当未定が先に並びます。

完了扱いのカラムは複数あることがあります。「リリース待ち」と「リリース完了」の両方をまとめて探すなら `--kind task --state done`、後者だけなら `--kind task --progress リリース完了` を指定します。`space show` の `(done)` 印で完了扱いのカラムを確認できます。

## progress_changed_at

今の進捗カラム（または「なし」）に置かれた日時です。

- 別のカラムへ動かすと上書きされます。同じカラム内の並び替えでは変わりません
- 誤って done に置いて戻したタスクは、戻した時刻になり `state` も done ではなくなります
- done カラム間の移動（リリース待ち → リリース完了）でも上書きされます
- 履歴が無い古いタスクは `null` です

「今週リリース完了に入ったタスク」は `--kind task --progress リリース完了 --progress-changed-since <週の始まり>` で取ります。「詰まっているタスク」は `--kind task --state in_progress` で取って `progress_changed_at` が古いものを見ます。

`--progress-changed-since` / `--progress-changed-until` を付けると、アーカイブ済みも含まれます。終わったタスクはアーカイブされることが多いためです。除きたければ `--archived none` を付けます。

## アーカイブ

`archived` は `state` とは独立した真偽値です。アーカイブしても `state` と `progress_changed_at` は残ります。既定の一覧はアーカイブ済みを除外します。アーカイブ済みだけなら `--archived only`、両方なら `--archived all` です。

アーカイブ済みのタスクを `task move` で動かすと、アーカイブは解除されます（Web と同じ挙動）。

## ポイント

サイズの見積もりです。pitboard のタスクは5日以内に終わる粒度が前提で、期限日はありません。

| point | 目安 | point_days |
|---|---|---|
| `h1` | 1時間 | 0.125 |
| `h4` | 半日 | 0.5 |
| `d1` .. `d5` | 1〜5日 | 1 .. 5 |

## kind

`task` はタスク、`issue` はイシューです。`task list` は既定で両方を返します。ただし `--state backlog` の分は既定でタスクだけです。イシューも含めるには `--kind all`、イシューだけなら `--kind issue` を付けます。

`task create` の既定は `task` です。イシュー管理が有効なスペースでは `--kind issue` でイシューを作れます。作成時は担当者・進捗・ポイントを指定できません。

`task move` でイシューを動かすと、`--to none` の場合もタスクに確定します。Web でイシューに戻すと直前の進捗が残るため、完了タスクを数えるときは `--kind task` を付けてください。

## 担当者・起票者・メンバー ID

タスクの担当者（`assignee`）は1人までです。CLI でタスクを作成すると、トークンの持ち主が起票者（`owner`）になります。

`assignee.id`、`owner.id`、`space show` の `members[].id` は同じスペースのメンバー ID です。`me` は自分自身を表します。`seat: true` はアカウントを持たない席です。席にもタスクや TODO を割り当てられますが、通知は届きません。

## updated_at

タスク自体の更新日時です。コメントや TODO の追加では動きません。「最近動きがあったタスク」を知りたい場合は `progress_changed_at` を見てください。

## TODO

TODO はタスク内に作ります。`pitboard todo show 42 3` はタスク #42 の TODO #3 を開きます。番号は JSON の `task.number` と `number` です。起票者や担当者は親タスクと異なる場合があります。

| 確認したいもの | コマンド |
|---|---|
| マイTODO の未完了分 | `pitboard todo list --mine` |
| 自分が依頼した TODO の進み具合 | `pitboard todo list --requested-by me --status all` |
| 自分が依頼したうち鈴木さんの担当分が残っているもの | `pitboard todo list --requested-by me --assignee 鈴木` |
| 自分が起票した TODO（担当なしや自己担当も含む） | `pitboard todo list --owner me --status all` |

`todo list` はアーカイブ済みのタスクの TODO も対象です。`--status` は `open`（既定）、`done`、`all` から選びます。`--all` は条件に合う全ページを取得します。

- **完了**　`done` は全体、`assignees[].done` は担当者ごとの状態です。`--mine` や `--assignee` を付けると本人の分か全体のどちらかが終われば完了扱い、担当者の指定がなければ全体で判定します。
- **完了と再開の対象**　`todo done` と `todo reopen` の既定は自分の分です。全員の分が済むと全体も完了し、完了した人の分を再開すると全体も再開します。`--whole` は全体だけを変更し、個人の完了日時は維持します。
- **担当の変更**　`todo edit 42 3 --set-assignees 鈴木,田中 --yes` は担当者の一覧を置き換えます。残す人も指定してください。継続する人の完了日時は維持され、新しい担当者が加わると全体が再開します。
- **期限**　`due_date` と `due_time` は日本時間です。日付だけなら当日中は期限内です。マイTODO の未完了分は、明日までのものが期限順、そのあとが依頼順です。
- **確認待ち**　`request_pending` は自分がまだ確認していない依頼、`completion_pending` は自分の依頼が完了し、自分の確認を待っている状態です。CLI で表示しても確認待ちは解除されません。

## コメントとメンション

`pitboard comment list` はスレッドごとに最新の発言が新しい順に表示します。`--filter mine` は自分が起票・担当・コメントしたタスクに絞ります。`--filter mentions --unread` は自分宛ての未読があるスレッドを返します。既読の発言も一緒に返るため、個々の発言は `mentioned` と `unread` で判別します。表示しても既読にはなりません。

`comment add 42 --mention 鈴木 --body "確認をお願いします" --yes` は本文に `[@名前](mention:メンバーID)` を付けます。単に `@鈴木` と書いてもメンションにはなりません。自分宛てには直接のメンション（`explicit`）と、親の投稿者・以前の返信者・スレッドでメンションされた人に届く返信（`thread_reply`）があります。返信者本人は除きます。外部への通知は受け手の設定に従います。

- 返信には `comment add 42 --reply-to 123 --body "確認しました" --yes` のように親コメントの ID を使います。返信は1段です。削除済みの親に返信が残る場合、親は `removed: true`、本文は空になります。
- TODO に投稿するには `comment add 42 --todo 3 --body "確認しました" --yes` を使います。最初の発言でスレッドができ、以降はそこに返信が付きます。親の `todo_number` から TODO を特定できます。
