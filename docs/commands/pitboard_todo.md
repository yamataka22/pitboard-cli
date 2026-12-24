## pitboard todo

タスク内の TODO の確認・依頼・完了

### Synopsis

TODO の番号はタスク内で付く。タスク #42 の TODO #3 は pitboard todo show 42 3 で確認する。

### Options

```
  -h, --help   help for todo
```

### Options inherited from parent commands

```
      --fields string   data に含める列をカンマ区切りで指定（JSON のみ）
      --json            JSON で出力する（パイプ時は自動）
```

### SEE ALSO

* [pitboard](pitboard.md)	 - 人と AI エージェントのための pitboard CLI
* [pitboard todo create](pitboard_todo_create.md)	 - タスクに TODO を作成する（起票者は自分）
* [pitboard todo done](pitboard_todo_done.md)	 - 自分の担当分を完了する（全員が完了すると TODO 全体も完了）
* [pitboard todo edit](pitboard_todo_edit.md)	 - タスク番号と TODO 番号を指定し、指定した項目だけを更新する
* [pitboard todo list](pitboard_todo_list.md)	 - TODO の一覧（既定はスペースの未完了分）
* [pitboard todo reopen](pitboard_todo_reopen.md)	 - 自分の担当分を再開する（完了済みの TODO 全体も再開）
* [pitboard todo show](pitboard_todo_show.md)	 - タスク番号と TODO 番号で依頼内容と担当者ごとの完了を確認する

