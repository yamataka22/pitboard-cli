package cli

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/yamataka22/pitboard-cli/internal/client"
)

func newTodoCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "todo",
		Short: "タスク内の TODO の確認・依頼・完了",
		Long:  "TODO の番号はタスク内で付く。タスク #42 の TODO #3 は pitboard todo show 42 3 で確認する。",
	}
	cmd.AddCommand(newTodoListCmd(a), newTodoShowCmd(a), newTodoCreateCmd(a), newTodoEditCmd(a), newTodoDoneCmd(a), newTodoReopenCmd(a))
	return cmd
}

func positiveNumber(s string) bool {
	n, err := strconv.ParseUint(s, 10, 63)
	return err == nil && n > 0
}

// TASK と TODO は URL に使う番号。TODO の DB 上の id とは区別する。
func (a *app) todoPath(space string, numbers ...string) (string, error) {
	for _, number := range numbers {
		if !positiveNumber(number) {
			return "", client.NewError(client.KindArgument, "Task and TODO numbers must be positive integers", "Example: pitboard todo show 42 3")
		}
	}
	id, err := a.resolveSpaceID(space)
	if err != nil {
		return "", err
	}
	if !positiveNumber(id) {
		return "", client.NewError(client.KindArgument, "Expected a positive space ID", "Run: pitboard space list")
	}
	path := "/spaces/" + id + "/tasks/" + numbers[0] + "/todos"
	if len(numbers) == 2 {
		path += "/" + numbers[1]
	}
	return path, nil
}

func newTodoListCmd(a *app) *cobra.Command {
	var space, assignee, owner, requestedBy, status string
	var mine bool
	var pages listFlags
	cmd := &cobra.Command{
		Use:   "list",
		Args:  cobra.NoArgs,
		Short: "TODO の一覧（既定はスペースの未完了分）",
		Long: `--mine でマイTODO、--requested-by me で自分が他の人に依頼した TODO を表示する。
担当者を指定すると、その人の担当分か全体のどちらかが済んだものを完了として検索する。
担当者を省略すると全体の完了で検索する。親タスクのアーカイブ状態は問わない。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if mine {
				assignee = "me"
			}
			if status != "open" && status != "done" && status != "all" {
				return client.NewError(client.KindArgument, "Invalid --status", "Use open, done or all")
			}
			id, err := a.resolveSpaceID(space)
			if err != nil {
				return err
			}
			q := url.Values{"status": {status}}
			for key, value := range map[string]string{"assignee": assignee, "owner": owner, "requested_by": requestedBy} {
				if value != "" {
					q.Set(key, value)
				}
			}
			env, err := a.list("/spaces/"+id+"/todos", q, pages)
			if err != nil {
				return err
			}
			var todos []todoDetail
			if err := env.DecodeData(&todos); err != nil {
				return client.NewError(client.KindServer, "Unexpected TODO list response", "")
			}
			return a.emit(env, func() {
				for _, td := range todos {
					a.printf("Task #%d %s  /  %s\n", td.Task.Number, td.Task.Name, td.line())
				}
				a.printPagination(env)
			})
		},
	}
	f := cmd.Flags()
	f.StringVar(&space, "space", "", "スペース ID（省略時は既定スペース）")
	f.StringVar(&assignee, "assignee", "", "担当者の ID または名前 | me")
	f.BoolVar(&mine, "mine", false, "--assignee me の別名")
	cmd.MarkFlagsMutuallyExclusive("mine", "assignee")
	f.StringVar(&owner, "owner", "", "起票者の ID または名前 | me（自己担当・担当なしも含む）")
	f.StringVar(&requestedBy, "requested-by", "", "依頼者の ID または名前 | me（他の人に依頼したもの）")
	f.StringVar(&status, "status", "open", "open | done | all")
	pages.bind(cmd)
	return cmd
}

func newTodoShowCmd(a *app) *cobra.Command {
	var space string
	cmd := &cobra.Command{
		Use:   "show TASK TODO",
		Short: "タスク番号と TODO 番号で依頼内容と担当者ごとの完了を確認する",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := a.todoPath(space, args...)
			if err != nil {
				return err
			}
			env, err := a.get(path, nil)
			if err != nil {
				return err
			}
			return a.emitTodo(env)
		},
	}
	cmd.Flags().StringVar(&space, "space", "", "スペース ID（省略時は既定スペース）")
	return cmd
}

func (a *app) emitTodo(env client.Envelope) error {
	var td todoDetail
	if err := env.DecodeData(&td); err != nil {
		return client.NewError(client.KindServer, "Unexpected TODO response", "")
	}
	return a.emit(env, func() {
		a.printf("%s\nTask #%d %s", env.Summary(), td.Task.Number, td.Task.Name)
		if td.Task.Archived {
			a.printf(" (archived)")
		}
		a.printf("\n%s\n", td.line())
		if td.CompletedAt != "" {
			a.printf("Completed: %s\n", td.CompletedAt)
		}
		if td.CommentID != 0 {
			a.printf("Thread:    [%d]\n", td.CommentID)
		}
		if td.URL != "" {
			a.printf("URL:       %s\n", td.URL)
		}
		if td.Document != "" {
			a.printf("\n%s\n", td.Document)
		}
	})
}

func (m todoMember) label() string {
	if m.Seat {
		return m.Name + " (seat)"
	}
	return m.Name
}

func checkMark(done bool) string {
	if done {
		return "[x]"
	}
	return "[ ]"
}

// 全体と各担当者のチェックは独立。旧 API のタスク詳細では番号などは省略する。
func (td todoDetail) line() string {
	if td.Number == 0 {
		return checkMark(td.Done) + " " + td.Name
	}
	parts := []string{fmt.Sprintf("%s TODO #%d %s", checkMark(td.Done), td.Number, td.Name)}
	if td.Owner != nil {
		parts = append(parts, "Owner: "+td.Owner.label())
	}
	if len(td.Assignees) > 0 {
		names := make([]string, len(td.Assignees))
		for i, m := range td.Assignees {
			names[i] = checkMark(m.Done) + " " + m.label()
		}
		parts = append(parts, "Assignees: "+strings.Join(names, ", "))
	}
	if td.DueDate != "" {
		due := strings.TrimSpace(td.DueDate + " " + td.DueTime)
		if td.Overdue {
			due += " (overdue)"
		}
		parts = append(parts, "Due: "+due)
	}
	if td.RequestPending {
		parts = append(parts, "new request")
	}
	if td.CompletionPending {
		parts = append(parts, "completion pending confirmation")
	}
	return strings.Join(parts, "  ")
}
