package cli

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/yamataka22/pitboard-cli/internal/client"
)

func TestTodoList(t *testing.T) {
	api, _ := newFakeAPI(t)
	writeConfig(t, map[string]any{"token": "pb_test", "space_id": 12})
	api.routes["/api/v1/spaces/12/todos"] = func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("assignee") != "me" || q.Get("status") != "open" || q.Get("requested_by") != "山田" || q.Has("owner") || q.Get("per_page") != "1" {
			t.Errorf("unexpected params %v", q)
		}
		first := q.Get("page") == ""
		page := 1
		if !first {
			page = 2
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": []any{map[string]any{"number": page, "task": map[string]int{"number": 42}, "name": "確認"}},
			"context": map[string]any{"pagination": pagination{Page: page, HasNext: first, Total: 2, PerPage: 1}}})
	}
	env, _, code := run(t, "todo", "list", "--mine", "--requested-by", "山田", "--per-page", "1", "--all", "--fields", "number,task")
	if code != 0 || len(env["data"].([]any)) != 2 {
		t.Fatalf("code=%d env=%v", code, env)
	}
	second := env["data"].([]any)[1].(map[string]any)
	if second["number"] != float64(2) || second["task"].(map[string]any)["number"] != float64(42) || second["name"] != nil {
		t.Fatalf("unexpected fields %v", second)
	}
}

func TestTodoShowAndTaskDetails(t *testing.T) {
	api, _ := newFakeAPI(t)
	writeConfig(t, map[string]any{"token": "pb_test", "space_id": 12})
	row := map[string]any{
		"task": map[string]any{"number": 42, "name": "機能追加"}, "number": 3, "name": "確認", "done": false,
		"owner": map[string]any{"name": "山田"}, "due_date": "2027-01-15", "due_time": "16:30", "overdue": true,
		"assignees":       []any{map[string]any{"name": "鈴木", "done": true}, map[string]any{"name": "佐藤", "seat": true}},
		"request_pending": true, "comment_id": 10,
	}
	api.ok("/spaces/12/tasks/42/todos/3", row, "TODO #3")
	env, _, code := run(t, "todo", "show", "42", "3")
	if code != 0 || env["data"].(map[string]any)["comment_id"] != float64(10) {
		t.Fatalf("code=%d env=%v", code, env)
	}
	var task taskDetail
	if err := (client.Envelope{"data": map[string]any{"todos": []any{row}}}).DecodeData(&task); err != nil {
		t.Fatal(err)
	}
	line := task.Todos[0].line()
	for _, want := range []string{"[ ] TODO #3 確認", "Owner: 山田", "[x] 鈴木", "[ ] 佐藤 (seat)", "2027-01-15 16:30 (overdue)", "new request"} {
		if !strings.Contains(line, want) {
			t.Errorf("missing %q in %q", want, line)
		}
	}
	if old := (todoDetail{Name: "旧形式", Done: true}).line(); old != "[x] 旧形式" {
		t.Errorf("old API: %s", old)
	}
}

func TestTodoReadInvalidArguments(t *testing.T) {
	newFakeAPI(t)
	writeConfig(t, map[string]any{"token": "pb_test", "space_id": 12})
	for _, args := range [][]string{{"list", "--mine", "--assignee", "山田"}, {"list", "--status", "invalid"}, {"show", "0", "3"}, {"show", "42", "3?"}} {
		if _, _, code := run(t, append([]string{"todo"}, args...)...); code != 1 {
			t.Fatalf("args=%v code=%d", args, code)
		}
	}
}
