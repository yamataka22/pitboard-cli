package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/yamataka22/pitboard-cli/internal/client"
	"github.com/yamataka22/pitboard-cli/internal/skill"
)

func newSkillCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{Use: "skill", Short: "AI エージェントへのスキル登録（install / show）"}
	cmd.AddCommand(newSkillInstallCmd(a), newSkillShowCmd(a))
	return cmd
}

func newSkillInstallCmd(a *app) *cobra.Command {
	var target string
	cmd := &cobra.Command{
		Use:   "install",
		Short: "pitboard スキルを AI エージェントに登録する",
		RunE: func(cmd *cobra.Command, args []string) error {
			if target != "claude" && target != "codex" && target != "all" {
				return client.NewError(client.KindArgument, "Unknown target: "+target, "Use one of: claude, codex, all")
			}
			var results []map[string]any
			if target == "claude" || target == "all" {
				path, err := skill.InstallClaude()
				if err != nil {
					return client.NewError(client.KindArgument, fmt.Sprintf("Cannot install skill: %v", err), "")
				}
				results = append(results, map[string]any{"target": "claude", "path": path, "message": "Installed SKILL.md to " + path})
			}
			if target == "codex" || target == "all" {
				snippet := "Run `pitboard skill show` and follow it before using the pitboard CLI."
				results = append(results, map[string]any{"target": "codex", "snippet": snippet,
					"message": "Codex: add the following line to your AGENTS.md\n  " + snippet})
			}
			env := client.Envelope{"ok": true, "data": results, "summary": "skill install (" + target + ")", "context": map[string]any{}}
			return a.emit(env, func() {
				for _, r := range results {
					a.printf("%s\n", r["message"])
				}
			})
		},
	}
	cmd.Flags().StringVar(&target, "target", "claude", "claude | codex | all")
	return cmd
}

func newSkillShowCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "スキル（pitboard の決まりと語彙、コマンドの使い方）を表示する",
		RunE: func(cmd *cobra.Command, args []string) error {
			r := a.fetchRules()
			content := skill.Compose(r.content)
			data := map[string]any{"content": content, "source": r.source, "updated_at": r.updatedAt, "claude_path": skill.ClaudePath()}
			ctx := map[string]any{}
			if r.note != "" {
				ctx["notice"] = r.note
			}
			env := client.Envelope{"ok": true, "data": data, "summary": fmt.Sprintf("pitboard skill (rules from %s, updated %s)", r.source, r.updatedAt), "context": ctx}
			return a.emit(env, func() {
				if r.note != "" {
					fmt.Fprintf(a.stderr, "note: %s\n", r.note)
				}
				a.printf("%s", content)
			})
		},
	}
}

type rules struct {
	content   string
	updatedAt string
	source    string // "server" | "bundled"
	note      string // サーバーから取れなかった理由と、どうすればよいか
	err       *client.Error
}

// fetchRules は pitboard の決まりと語彙をサーバーから取る。取れなければ同梱の控えを返す（エラーにはしない）
func (a *app) fetchRules() rules {
	bundled, bundledAt := skill.BundledRules()
	fallback := func(e *client.Error, note string) rules {
		return rules{content: bundled, updatedAt: bundledAt, source: "bundled", note: note, err: e}
	}
	cfg, err := a.config()
	if err != nil {
		return fallback(nil, "showing the bundled copy of the rules: "+err.Error())
	}
	if cfg.Token() == "" {
		return fallback(nil, "showing the bundled copy of the rules. Run `pitboard auth login` to get the latest from pitboard")
	}
	c := client.New(cfg, "", a.version)
	c.Timeout = 5 * time.Second
	env, err := c.Get("/skill", nil)
	if err != nil {
		e, ok := err.(*client.Error)
		if !ok {
			e = client.NewError(client.KindServer, err.Error(), "")
		}
		note := "showing the bundled copy of the rules (" + e.Message + ")"
		if e.Hint != "" {
			note += ". " + e.Hint
		}
		return fallback(e, note)
	}
	var d struct {
		Content   string `json:"content"`
		UpdatedAt string `json:"updated_at"`
	}
	if err := env.DecodeData(&d); err != nil || d.Content == "" {
		return fallback(client.NewError(client.KindServer, "empty skill content", ""), "showing the bundled copy of the rules (the server returned no content)")
	}
	return rules{content: d.Content, updatedAt: d.UpdatedAt, source: "server"}
}
