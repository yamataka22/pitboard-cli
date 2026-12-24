package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCommentAdd(t *testing.T) {
	api, _ := newFakeAPI(t)
	writeConfig(t, map[string]any{"token": "pb_test", "space_id": 12})
	c := captureWrite(api, "/spaces/12/tasks/42/comments", 42)

	if _, _, code := run(t, "comment", "add", "42", "--body", "確認しました"); code != 1 {
		t.Fatalf("without --yes should exit 1, got %d", code)
	}
	_, _, code := run(t, "comment", "add", "42", "--body", "確認しました", "--reply-to", "7", "--mention", "5", "--mention", "6", "--yes")
	if code != 0 || c.method != "POST" || c.body["content"] != "確認しました" || c.body["parent"] != "7" {
		t.Fatalf("code=%d body=%v", code, c.body)
	}
	if m, _ := c.body["mentions"].([]any); len(m) != 2 {
		t.Fatalf("mentions %v", c.body["mentions"])
	}

	var out strings.Builder
	code = Execute("test", []string{"comment", "add", "42", "--body", "-", "--yes", "--json"}, &out, io.Discard, strings.NewReader("stdin から\n"))
	if code != 0 || c.body["content"] != "stdin から\n" {
		t.Fatalf("stdin: code=%d body=%v", code, c.body)
	}
	if _, ok := c.body["parent"]; ok {
		t.Fatalf("parent should be omitted: %v", c.body)
	}
}

func TestCommentList(t *testing.T) {
	api, _ := newFakeAPI(t)
	writeConfig(t, map[string]any{"token": "pb_test", "space_id": 12})
	api.routes["/api/v1/spaces/34/comments"] = func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != http.MethodGet || q.Get("filter") != "mentions" || q.Get("unread") != "true" || q.Get("per_page") != "1" {
			t.Errorf("%s %v", r.Method, q)
		}
		page := map[string]int{"1": 1, "2": 2}[q.Get("page")]
		if page == 0 {
			t.Errorf("wrong page %v", q)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true, "summary": "2 threads",
			"data":    []any{map[string]any{"id": page, "todo_number": 3, "task": map[string]any{"number": 42}, "replies": []any{map[string]any{"unread": true, "mentioned": true}}}},
			"context": map[string]any{"pagination": map[string]any{"page": page, "per_page": 1, "has_next": page == 1, "total": 2}},
		})
	}

	env, _, code := run(t, "comment", "list", "--filter", "mentions", "--unread", "--page", "1", "--per-page", "1", "--all", "--space", "34")
	if code != 0 || len(env["data"].([]any)) != 2 {
		t.Fatalf("code=%d env=%v", code, env)
	}
	row := env["data"].([]any)[1].(map[string]any)
	if row["id"] != float64(2) || row["todo_number"] != float64(3) || row["replies"].([]any)[0].(map[string]any)["unread"] != true {
		t.Fatalf("unexpected thread %v", row)
	}
}

func TestCommentAddToTodo(t *testing.T) {
	api, _ := newFakeAPI(t)
	writeConfig(t, map[string]any{"token": "pb_test", "space_id": 12})
	c := captureWrite(api, "/spaces/12/tasks/42/todos/3/comments", 42)
	env, _, code := run(t, "comment", "add", "42", "--todo", "3", "--body", "回答します", "--mention", "山田", "--yes")
	if code != 0 || c.method != "POST" || c.body["content"] != "回答します" || c.body["mentions"].([]any)[0] != "山田" {
		t.Fatalf("code=%d body=%v env=%v", code, c.body, env)
	}
	if _, ok := c.body["parent"]; ok {
		t.Fatalf("unexpected parent %v", c.body)
	}
}

func TestCommentInvalidArguments(t *testing.T) {
	api, _ := newFakeAPI(t)
	writeConfig(t, map[string]any{"token": "pb_test", "space_id": 12})
	task := captureWrite(api, "/spaces/12/tasks/42/comments", 42)
	todo := captureWrite(api, "/spaces/12/tasks/42/todos/3/comments", 42)
	for _, args := range [][]string{
		{"comment", "list", "--filter", "invalid"},
		{"comment", "list", "--page", "0"},
		{"comment", "list", "--per-page", "-1"},
		{"comment", "add", "42", "--todo", "3", "--body", "x"},
		{"comment", "add", "42", "--todo", "3", "--body", "x", "--reply-to", "7", "--yes"},
		{"comment", "add", "42", "--todo=", "--body", "x", "--yes"},
		{"comment", "add", "42", "--todo", "0", "--body", "x", "--yes"},
		{"comment", "add", "42", "--todo", "3", "--body", "  ", "--yes"},
		{"comment", "add", "42", "--reply-to", "bad", "--body", "x", "--yes"},
		{"comment", "add", "bad", "--body", "x", "--yes"},
	} {
		env, _, code := run(t, args...)
		if code != 1 || task.method != "" || todo.method != "" {
			t.Fatalf("%v: code=%d env=%v", args, code, env)
		}
	}
}

func TestPrintThread(t *testing.T) {
	var out strings.Builder
	a := &app{stdout: &out}
	a.printThread(taskComment{
		Task: &todoTask{Number: 42, Name: "確認"}, TodoNumber: 3,
		ID: 8, Removed: true, Content: "削除本文",
		Replies: []taskComment{{ID: 9, Author: ref{Name: "山田"}, Content: "1行目\n2行目", Unread: true, Mentioned: true, MentionKind: "thread_reply"}},
	})
	for _, want := range []string{"#42 確認", "[TODO #3]", "[removed]", "[9] 山田", "[unread]", "[thread reply]", "1行目\n      2行目"} {
		if !strings.Contains(out.String(), want) || strings.Contains(out.String(), "削除本文") {
			t.Fatalf("want %q in %q without removed content", want, out.String())
		}
	}
}
