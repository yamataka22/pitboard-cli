## pitboard todo create

タスクに TODO を作成する（起票者は自分）

```
pitboard todo create TASK --name NAME [--assignee MEMBER]... [--comment TEXT|-] --yes [flags]
```

### Options

```
      --assignee stringArray   担当者（メンバー ID、名前、me。繰り返し指定可）
      --comment string         自分以外の担当者への依頼コメント。- で標準入力
      --document string        説明（Markdown）。ファイルパスか、- で標準入力
      --due-date string        期限日（YYYY-MM-DD）
      --due-time string        期限時刻（日本時間 HH:MM。期限日が必要）
  -h, --help                   help for create
      --name string            TODO 名（作成時は必須）
      --space string           スペース ID（省略時は既定スペース）
      --yes                    書き込みを確認したことを示す（必須）
```

### Options inherited from parent commands

```
      --fields string   data に含める列をカンマ区切りで指定（JSON のみ）
      --json            JSON で出力する（パイプ時は自動）
```

### SEE ALSO

* [pitboard todo](pitboard_todo.md)	 - タスク内の TODO の確認・依頼・完了

