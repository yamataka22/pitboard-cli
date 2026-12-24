package cli

import (
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/yamataka22/pitboard-cli/internal/client"
)

type listFlags struct {
	all           bool
	page, perPage int
}

func (f *listFlags) bind(cmd *cobra.Command) {
	fl := cmd.Flags()
	fl.BoolVar(&f.all, "all", false, "全ページを取得する")
	fl.IntVar(&f.page, "page", 0, "ページ番号")
	fl.IntVar(&f.perPage, "per-page", 0, "1ページの件数（最大 200）")
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if (fl.Changed("page") && f.page < 1) || (fl.Changed("per-page") && f.perPage < 1) {
			return client.NewError(client.KindArgument, "--page and --per-page must be positive", "")
		}
		if f.all && f.page > 1 {
			return client.NewError(client.KindArgument, "--all starts at page 1", "Omit --page to fetch all pages")
		}
		return nil
	}
}

func (a *app) list(path string, params url.Values, f listFlags) (client.Envelope, error) {
	if f.page > 0 {
		params.Set("page", strconv.Itoa(f.page))
	}
	if f.perPage > 0 {
		params.Set("per_page", strconv.Itoa(f.perPage))
	}
	first, err := a.get(path, params)
	if err != nil || !f.all {
		return first, err
	}
	return a.fetchAllPages(path, params, first)
}

func (a *app) printPagination(env client.Envelope) {
	a.printf("\n%s\n", env.Summary())
	if p, ok := envPagination(env); ok && p.HasNext {
		a.printf("(page %d of more; use --all or --page %d)\n", p.Page, p.Page+1)
	}
}

// fetchAllPages は has_next が false になるまで辿り、data を結合したエンベロープを返す
func (a *app) fetchAllPages(path string, params url.Values, first client.Envelope) (client.Envelope, error) {
	all, _ := first["data"].([]any)
	env := first
	for {
		p, ok := envPagination(env)
		if !ok || !p.HasNext {
			break
		}
		params.Set("page", strconv.Itoa(p.Page+1))
		next, err := a.get(path, params)
		if err != nil {
			return nil, err
		}
		rows, _ := next["data"].([]any)
		all = append(all, rows...)
		env = next
	}
	first["data"] = all
	if p, ok := envPagination(env); ok {
		first.SetContext("pagination", map[string]any{"page": 1, "per_page": len(all), "has_next": false, "total": p.Total})
	}
	return first, nil
}

func envPagination(env client.Envelope) (pagination, bool) {
	ctx, _ := env["context"].(map[string]any)
	raw, ok := ctx["pagination"]
	if !ok {
		return pagination{}, false
	}
	b, _ := json.Marshal(raw)
	var p pagination
	if err := json.Unmarshal(b, &p); err != nil {
		return pagination{}, false
	}
	return p, true
}
