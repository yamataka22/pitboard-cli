## pitboard todo edit

タスク番号と TODO 番号を指定し、指定した項目だけを更新する

```
pitboard todo edit TASK TODO [変更する項目] --yes [flags]
```

### Options

```
      --clear-assignees             担当者を全員外す
      --clear-due                   期限日と時刻を両方外す
      --clear-due-time              期限の時刻だけを外す
      --document string             説明（Markdown）。ファイルパスか、- で標準入力
      --due-date string             期限日（YYYY-MM-DD）
      --due-time string             期限時刻（日本時間 HH:MM。期限日が必要）
  -h, --help                        help for edit
      --name string                 TODO 名（作成時は必須）
      --owner string                新しい起票者（メンバー ID、名前、me）
      --set-assignees stringArray   担当者全員を置き換える（ID、名前、me。繰り返し・カンマ区切り可）
      --space string                スペース ID（省略時は既定スペース）
      --yes                         書き込みを確認したことを示す（必須）
```

### Options inherited from parent commands

```
      --fields string   data に含める列をカンマ区切りで指定（JSON のみ）
      --json            JSON で出力する（パイプ時は自動）
```

### SEE ALSO

* [pitboard todo](pitboard_todo.md)	 - タスク内の TODO の確認・依頼・完了

