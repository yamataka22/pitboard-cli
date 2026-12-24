package cli

import (
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/yamataka22/pitboard-cli/internal/client"
)

func newCommentCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{Use: "comment", Short: "コメント（list / add）"}
	cmd.AddCommand(newCommentListCmd(a), newCommentAddCmd(a))
	return cmd
}

func newCommentListCmd(a *app) *cobra.Command {
	var space, filter string
	var unread bool
	var pages listFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "スペースのコメントをスレッドごとに新着順で表示する",
		Long: `スペース内のタスクと TODO の会話を最新の発言順で表示する。取得しても既読にはならない。
--filter mentions --unread は、自分宛ての未読があるスレッドを会話全体で返す。`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if filter != "all" && filter != "mine" && filter != "mentions" {
				return client.NewError(client.KindArgument, "Invalid --filter", "Use all, mine or mentions")
			}
			spaceID, err := a.resolveSpaceID(space)
			if err != nil {
				return err
			}
			params := url.Values{"filter": {filter}}
			if unread {
				params.Set("unread", "true")
			}
			env, err := a.list("/spaces/"+spaceID+"/comments", params, pages)
			if err != nil {
				return err
			}
			var threads []taskComment
			if err := env.DecodeData(&threads); err != nil {
				return client.NewError(client.KindServer, "Unexpected response from comment list", "")
			}
			return a.emit(env, func() {
				for _, thread := range threads {
					a.printThread(thread)
				}
				a.printPagination(env)
			})
		},
	}
	fl := cmd.Flags()
	fl.StringVar(&space, "space", "", "スペース ID（省略時は既定スペース）")
	fl.StringVar(&filter, "filter", "all", "all | mine（自分が起票・担当・コメントしたタスク）| mentions（自分宛て）")
	fl.BoolVar(&unread, "unread", false, "未読の発言があるスレッドに絞る")
	pages.bind(cmd)
	return cmd
}

// 一覧ではタスク名も表示する。task show には同じ見出しがあるので省く。
func (a *app) printThread(c taskComment) {
	if c.Task != nil {
		a.printf("#%d %s\n", c.Task.Number, c.Task.Name)
	}
	a.printComment(c, "  ", "    ")
	for _, reply := range c.Replies {
		a.printComment(reply, "    ↳ ", "      ")
	}
}

func (a *app) printComment(c taskComment, prefix, indent string) {
	a.printf("%s[%d] %s (%s)", prefix, c.ID, c.Author.Name, c.CreatedAt)
	if c.TodoNumber > 0 {
		a.printf(" [TODO #%d]", c.TodoNumber)
	}
	if c.Removed {
		a.printf(" [removed]\n")
		return
	}
	if c.Unread {
		a.printf(" [unread]")
	}
	if c.Mentioned {
		if c.MentionKind == "thread_reply" {
			a.printf(" [thread reply]")
		} else {
			a.printf(" [mention]")
		}
	}
	a.printf(":\n%s%s\n", indent, strings.ReplaceAll(c.Content, "\n", "\n"+indent))
}

func newCommentAddCmd(a *app) *cobra.Command {
	var (
		space, body, replyTo, todo string
		mentions                   []string
		yes                        bool
	)
	cmd := &cobra.Command{
		Use:   "add TASK --body TEXT|- [--reply-to COMMENT_ID | --todo TODO] [--mention ID|NAME]... --yes",
		Short: "タスクや TODO にコメントを追加する（返信・メンション可）",
		Long: `タスクにコメントを追加する。--body - なら本文を標準入力から読む。
--reply-to に親コメントの ID を渡すと返信になる（ID は task show または comment list で確認）。
--todo にタスク内の TODO 番号を渡すと、その TODO の会話を開始する。すでに会話があれば返信になる。
--mention にメンバー ID または名前を渡すと本文の先頭に [@名前](mention:ID) が付く。本文に直接この記法を書いてもよい。`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireYes(yes, "add a comment"); err != nil {
				return err
			}
			if body == "" {
				return client.NewError(client.KindArgument, "--body is required", "Pass the text with --body, or --body - to read stdin")
			}
			if cmd.Flags().Changed("reply-to") && !positiveNumber(replyTo) {
				return client.NewError(client.KindArgument, "--reply-to must be a positive comment ID", "")
			}
			var path string
			if cmd.Flags().Changed("todo") {
				var err error
				path, err = a.todoPath(space, args[0], todo)
				if err != nil {
					return err
				}
			} else {
				if !positiveNumber(args[0]) {
					return client.NewError(client.KindArgument, "Expected a positive task number", "")
				}
				spaceID, err := a.resolveSpaceID(space)
				if err != nil {
					return err
				}
				path = "/spaces/" + spaceID + "/tasks/" + args[0]
			}
			text := body
			if body == "-" {
				var err error
				if text, err = readDocument("-", a.stdin); err != nil {
					return err
				}
			}
			if strings.TrimSpace(text) == "" {
				return client.NewError(client.KindArgument, "Comment body is empty", "")
			}
			payload := map[string]any{"content": text}
			setIf(payload, "parent", replyTo)
			if len(mentions) > 0 {
				payload["mentions"] = mentions
			}
			env, err := a.post(path+"/comments", payload)
			if err != nil {
				return err
			}
			return a.emitTask(env)
		},
	}
	fl := cmd.Flags()
	fl.StringVar(&space, "space", "", "スペース ID（省略時は既定スペース）")
	fl.StringVar(&body, "body", "", "本文（markdown）。- で標準入力")
	fl.StringVar(&replyTo, "reply-to", "", "返信先の親コメント ID")
	fl.StringVar(&todo, "todo", "", "タスク内の TODO 番号")
	fl.StringSliceVar(&mentions, "mention", nil, "メンションするメンバー ID または名前（繰り返し指定可）")
	fl.BoolVar(&yes, "yes", false, "書き込みを確認したことを示す（必須）")
	cmd.MarkFlagsMutuallyExclusive("todo", "reply-to")
	return cmd
}
