## pitboard task

タスク（list / show / create / assign / move / point / archive）

### Options

```
  -h, --help   help for task
```

### Options inherited from parent commands

```
      --fields string   data に含める列をカンマ区切りで指定（JSON のみ）
      --json            JSON で出力する（パイプ時は自動）
```

### SEE ALSO

* [pitboard](pitboard.md)	 - 人と AI エージェントのための pitboard CLI
* [pitboard task archive](pitboard_task_archive.md)	 - タスクをアーカイブする（解除は task unarchive）
* [pitboard task assign](pitboard_task_assign.md)	 - 担当者を変更する（1タスク1担当）
* [pitboard task create](pitboard_task_create.md)	 - タスクを作成する（起票者は自分、kind の既定は task）
* [pitboard task list](pitboard_task_list.md)	 - タスクの一覧（既定: アーカイブ除外、番号の降順）
* [pitboard task move](pitboard_task_move.md)	 - 進捗カラムへ移動する（none は未着手）。イシューはタスクに確定し、アーカイブは解除する
* [pitboard task point](pitboard_task_point.md)	 - ポイント（サイズ）を設定する
* [pitboard task show](pitboard_task_show.md)	 - タスクの詳細（本文・TODO・コメント・関連タスク）
* [pitboard task unarchive](pitboard_task_unarchive.md)	 - アーカイブを解除する（タスクは元の担当・進捗カラムに戻る）

