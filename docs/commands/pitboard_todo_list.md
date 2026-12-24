## pitboard todo list

TODO の一覧（既定はスペースの未完了分）

### Synopsis

--mine でマイTODO、--requested-by me で自分が他の人に依頼した TODO を表示する。
担当者を指定すると、その人の担当分か全体のどちらかが済んだものを完了として検索する。
担当者を省略すると全体の完了で検索する。親タスクのアーカイブ状態は問わない。

```
pitboard todo list [flags]
```

### Options

```
      --all                   全ページを取得する
      --assignee string       担当者の ID または名前 | me
  -h, --help                  help for list
      --mine                  --assignee me の別名
      --owner string          起票者の ID または名前 | me（自己担当・担当なしも含む）
      --page int              ページ番号
      --per-page int          1ページの件数（最大 200）
      --requested-by string   依頼者の ID または名前 | me（他の人に依頼したもの）
      --space string          スペース ID（省略時は既定スペース）
      --status string         open | done | all (default "open")
```

### Options inherited from parent commands

```
      --fields string   data に含める列をカンマ区切りで指定（JSON のみ）
      --json            JSON で出力する（パイプ時は自動）
```

### SEE ALSO

* [pitboard todo](pitboard_todo.md)	 - タスク内の TODO の確認・依頼・完了

