package cli

import (
	"net/url"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/yamataka22/pitboard-cli/internal/client"
)

type todoWriteOptions struct {
	space string
	yes   bool
}

func (o *todoWriteOptions) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&o.space, "space", "", "スペース ID（省略時は既定スペース）")
	cmd.Flags().BoolVar(&o.yes, "yes", false, "書き込みを確認したことを示す（必須）")
}

func (o *todoWriteOptions) path(a *app, cmd *cobra.Command, args []string) (string, error) {
	if err := requireYes(o.yes, "run todo "+cmd.Name()); err != nil {
		return "", err
	}
	if cmd.Flags().Changed("space") && strings.TrimSpace(o.space) == "" {
		return "", client.NewError(client.KindArgument, "--space cannot be empty", "")
	}
	return a.todoPath(o.space, args...)
}

func newTodoCreateCmd(a *app) *cobra.Command {
	return newTodoSaveCmd(a, false)
}

func newTodoEditCmd(a *app) *cobra.Command {
	return newTodoSaveCmd(a, true)
}

// 作成と編集で共通の項目は同じ書式で送る。編集時には指定した項目だけを送る。
func newTodoSaveCmd(a *app, edit bool) *cobra.Command {
	var (
		opts                                             todoWriteOptions
		name, document, owner, dueDate, dueTime, comment string
		assignees                                        []string
		clearAssignees, clearDue, clearDueTime           bool
	)
	cmd := &cobra.Command{
		Use:   "create TASK --name NAME [--assignee MEMBER]... [--comment TEXT|-] --yes",
		Short: "タスクに TODO を作成する（起票者は自分）",
		Args:  cobra.ExactArgs(1),
	}
	opts.bind(cmd)
	fl := cmd.Flags()
	fl.StringVar(&name, "name", "", "TODO 名（作成時は必須）")
	fl.StringVar(&document, "document", "", "説明（Markdown）。ファイルパスか、- で標準入力")
	fl.StringVar(&dueDate, "due-date", "", "期限日（YYYY-MM-DD）")
	fl.StringVar(&dueTime, "due-time", "", "期限時刻（日本時間 HH:MM。期限日が必要）")
	if edit {
		cmd.Use = "edit TASK TODO [変更する項目] --yes"
		cmd.Short = "タスク番号と TODO 番号を指定し、指定した項目だけを更新する"
		cmd.Args = cobra.ExactArgs(2)
		fl.StringVar(&owner, "owner", "", "新しい起票者（メンバー ID、名前、me）")
		fl.StringArrayVar(&assignees, "set-assignees", nil, "担当者全員を置き換える（ID、名前、me。繰り返し・カンマ区切り可）")
		fl.BoolVar(&clearAssignees, "clear-assignees", false, "担当者を全員外す")
		fl.BoolVar(&clearDue, "clear-due", false, "期限日と時刻を両方外す")
		fl.BoolVar(&clearDueTime, "clear-due-time", false, "期限の時刻だけを外す")
	} else {
		fl.StringArrayVar(&assignees, "assignee", nil, "担当者（メンバー ID、名前、me。繰り返し指定可）")
		fl.StringVar(&comment, "comment", "", "自分以外の担当者への依頼コメント。- で標準入力")
	}

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		path, err := opts.path(a, cmd, args)
		if err != nil {
			return err
		}
		if !edit && strings.TrimSpace(name) == "" {
			return client.NewError(client.KindArgument, "--name is required", "")
		}
		for _, flag := range []string{"name", "owner", "document", "due-date", "due-time"} {
			if fl.Changed(flag) && strings.TrimSpace(fl.Lookup(flag).Value.String()) == "" {
				return client.NewError(client.KindArgument, "--"+flag+" cannot be empty", "")
			}
		}
		if clearAssignees && len(assignees) != 0 {
			return client.NewError(client.KindArgument, "--set-assignees and --clear-assignees are mutually exclusive", "")
		}
		if clearDue && (dueDate != "" || dueTime != "" || clearDueTime) {
			return client.NewError(client.KindArgument, "Cannot combine --clear-due with another due option", "")
		}
		if clearDueTime && dueTime != "" {
			return client.NewError(client.KindArgument, "--due-time and --clear-due-time are mutually exclusive", "")
		}
		if document == "-" && comment == "-" {
			return client.NewError(client.KindArgument, "Cannot read both --document and --comment from stdin", "")
		}
		if fl.Changed("comment") && len(assignees) == 0 {
			return client.NewError(client.KindArgument, "A request comment requires --assignee", "")
		}

		body := map[string]any{}
		setIf(body, "name", name)
		setIf(body, "owner", owner)
		if dueDate != "" {
			if _, err := time.Parse(time.DateOnly, dueDate); err != nil {
				return client.NewError(client.KindArgument, "Invalid --due-date", "Use YYYY-MM-DD")
			}
			body["due_date"] = dueDate
		}
		if dueTime != "" {
			if !edit && dueDate == "" {
				return client.NewError(client.KindArgument, "--due-time requires --due-date when creating a TODO", "")
			}
			if _, err := time.Parse("15:04", dueTime); err != nil || len(dueTime) != 5 {
				return client.NewError(client.KindArgument, "Invalid --due-time", "Use HH:MM")
			}
			body["due_time"] = dueTime
		}
		if clearDue {
			body["due_date"] = nil
		}
		if clearDueTime {
			body["due_time"] = nil
		}
		if clearAssignees {
			body["assignees"] = []string{}
		} else if len(assignees) != 0 {
			if edit {
				assignees = strings.Split(strings.Join(assignees, ","), ",")
			}
			for i, member := range assignees {
				assignees[i] = strings.TrimSpace(member)
				if assignees[i] == "" {
					return client.NewError(client.KindArgument, "TODO assignee cannot be empty", "")
				}
			}
			body["assignees"] = assignees
		}
		if document != "" {
			text, err := readDocument(document, a.stdin)
			if err != nil {
				return err
			}
			if strings.TrimSpace(text) == "" {
				return client.NewError(client.KindArgument, "TODO document is empty", "")
			}
			body["document"] = text
		}
		if fl.Changed("comment") {
			if err := a.addTodoComment(body, comment); err != nil {
				return err
			}
		}
		if len(body) == 0 {
			return client.NewError(client.KindArgument, "No TODO fields to update", "Run: pitboard todo edit --help")
		}
		var env client.Envelope
		if edit {
			env, err = a.patch(path, body)
		} else {
			env, err = a.post(path, body)
		}
		if err != nil {
			return err
		}
		return a.emitTodo(env)
	}
	return cmd
}

func (a *app) addTodoComment(body map[string]any, text string) error {
	if text == "-" {
		var err error
		text, err = readDocument("-", a.stdin)
		if err != nil {
			return err
		}
	}
	if strings.TrimSpace(text) == "" {
		return client.NewError(client.KindArgument, "TODO comment is empty", "")
	}
	body["comment"] = text
	return nil
}

func newTodoDoneCmd(a *app) *cobra.Command {
	return newTodoCompletionCmd(a, false)
}

func newTodoReopenCmd(a *app) *cobra.Command {
	return newTodoCompletionCmd(a, true)
}

func newTodoCompletionCmd(a *app, reopen bool) *cobra.Command {
	var opts todoWriteOptions
	var assignees []string
	var comment string
	var whole bool
	cmd := &cobra.Command{
		Use:   "done TASK TODO [--assignee MEMBER | --whole] [--comment TEXT|-] --yes",
		Short: "自分の担当分を完了する（全員が完了すると TODO 全体も完了）",
		Args:  cobra.ExactArgs(2),
	}
	opts.bind(cmd)
	fl := cmd.Flags()
	fl.StringArrayVar(&assignees, "assignee", nil, "担当者を 1 人指定（メンバー ID、名前、me。既定は me）")
	fl.BoolVar(&whole, "whole", false, "TODO 全体に適用する（個人の完了状態は変えない）")
	if reopen {
		cmd.Use = "reopen TASK TODO [--assignee MEMBER | --whole] --yes"
		cmd.Short = "自分の担当分を再開する（完了済みの TODO 全体も再開）"
	} else {
		fl.StringVar(&comment, "comment", "", "起票者への完了報告。- で標準入力")
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		path, err := opts.path(a, cmd, args)
		if err != nil {
			return err
		}
		if whole && fl.Changed("assignee") {
			return client.NewError(client.KindArgument, "--assignee and --whole are mutually exclusive", "")
		}
		member := "me"
		if len(assignees) > 0 {
			member = strings.TrimSpace(assignees[0])
			if len(assignees) != 1 || member == "" {
				return client.NewError(client.KindArgument, "Specify one member with --assignee", "")
			}
		}

		// API は assignee の省略で全体に作用する。--whole のときだけ省略する。
		path += "/completion"
		var env client.Envelope
		if reopen {
			params := url.Values{}
			if !whole {
				params.Set("assignee", member)
			}
			env, err = a.delete(path, params)
		} else {
			body := map[string]any{}
			if !whole {
				body["assignee"] = member
			}
			if fl.Changed("comment") {
				if err := a.addTodoComment(body, comment); err != nil {
					return err
				}
			}
			env, err = a.put(path, body)
		}
		if err != nil {
			return err
		}
		return a.emitTodo(env)
	}
	return cmd
}
