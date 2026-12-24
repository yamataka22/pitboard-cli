## pitboard todo done

自分の担当分を完了する（全員が完了すると TODO 全体も完了）

```
pitboard todo done TASK TODO [--assignee MEMBER | --whole] [--comment TEXT|-] --yes [flags]
```

### Options

```
      --assignee stringArray   担当者を 1 人指定（メンバー ID、名前、me。既定は me）
      --comment string         起票者への完了報告。- で標準入力
  -h, --help                   help for done
      --space string           スペース ID（省略時は既定スペース）
      --whole                  TODO 全体に適用する（個人の完了状態は変えない）
      --yes                    書き込みを確認したことを示す（必須）
```

### Options inherited from parent commands

```
      --fields string   data に含める列をカンマ区切りで指定（JSON のみ）
      --json            JSON で出力する（パイプ時は自動）
```

### SEE ALSO

* [pitboard todo](pitboard_todo.md)	 - タスク内の TODO の確認・依頼・完了

