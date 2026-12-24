## pitboard comment list

スペースのコメントをスレッドごとに新着順で表示する

### Synopsis

スペース内のタスクと TODO の会話を最新の発言順で表示する。取得しても既読にはならない。
--filter mentions --unread は、自分宛ての未読があるスレッドを会話全体で返す。

```
pitboard comment list [flags]
```

### Options

```
      --all             全ページを取得する
      --filter string   all | mine（自分が起票・担当・コメントしたタスク）| mentions（自分宛て） (default "all")
  -h, --help            help for list
      --page int        ページ番号
      --per-page int    1ページの件数（最大 200）
      --space string    スペース ID（省略時は既定スペース）
      --unread          未読の発言があるスレッドに絞る
```

### Options inherited from parent commands

```
      --fields string   data に含める列をカンマ区切りで指定（JSON のみ）
      --json            JSON で出力する（パイプ時は自動）
```

### SEE ALSO

* [pitboard comment](pitboard_comment.md)	 - コメント（list / add）

