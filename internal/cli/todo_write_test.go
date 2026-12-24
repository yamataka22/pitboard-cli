package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTodoWritesRequireConfirmation(t *testing.T) {
	newFakeAPI(t)
	for _, args := range [][]string{
		{"create", "42", "--name", "確認"},
		{"edit", "42", "3", "--clear-assignees"},
		{"done", "42", "3"},
		{"reopen", "42", "3", "--whole"},
	} {
		env, _, code := run(t, append([]string{"todo"}, args...)...)
		if code != 1 || env["error"] != "confirmation_required" {
			t.Fatalf("%v: code=%d env=%v", args, code, env)
		}
	}
}

func TestTodoCreateAndEdit(t *testing.T) {
	api, _ := newFakeAPI(t)
	writeConfig(t, map[string]any{"token": "pb_test", "space_id": 12})
	create := captureWrite(api, "/spaces/13/tasks/42/todos", 3)
	edit := captureWrite(api, "/spaces/12/tasks/42/todos/3", 3)

	doc := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(doc, []byte("確認事項\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	code := Execute("test", []string{"todo", "create", "42", "--space", "13", "--name", "レビュー",
		"--assignee", "鈴木 美咲", "--assignee", "24", "--due-date", "2028-02-29", "--due-time", "00:00",
		"--document", doc, "--comment", "-", "--yes", "--json"}, &out, io.Discard, strings.NewReader("お願いします\n"))
	want := map[string]any{"name": "レビュー", "assignees": []any{"鈴木 美咲", "24"}, "due_date": "2028-02-29",
		"due_time": "00:00", "document": "確認事項\n", "comment": "お願いします\n"}
	if code != 0 || create.method != "POST" || !reflect.DeepEqual(create.body, want) {
		t.Fatalf("create: code=%d response=%s request=%v", code, out.String(), create)
	}

	out.Reset()
	code = Execute("test", []string{"todo", "edit", "42", "3", "--document", "-", "--name", "再確認", "--owner", "me",
		"--set-assignees", "鈴木 美咲, 17", "--set-assignees", "me", "--due-date", "2028-03-01", "--clear-due-time", "--yes"},
		&out, io.Discard, strings.NewReader("追記"))
	want = map[string]any{"name": "再確認", "owner": "me", "document": "追記", "assignees": []any{"鈴木 美咲", "17", "me"},
		"due_date": "2028-03-01", "due_time": nil}
	if code != 0 || edit.method != "PATCH" || !reflect.DeepEqual(edit.body, want) {
		t.Fatalf("edit: code=%d response=%s request=%v", code, out.String(), edit)
	}
	// 指定していない項目の変更や担当の解除がないことも確認する。
	for _, tc := range []struct {
		args []string
		want map[string]any
	}{
		{[]string{"--name", "更新"}, map[string]any{"name": "更新"}},
		{[]string{"--due-time", "08:00"}, map[string]any{"due_time": "08:00"}},
		{[]string{"--clear-due", "--clear-assignees"}, map[string]any{"due_date": nil, "assignees": []any{}}},
	} {
		args := append([]string{"todo", "edit", "42", "3", "--yes"}, tc.args...)
		if _, _, code := run(t, args...); code != 0 || !reflect.DeepEqual(edit.body, tc.want) {
			t.Fatalf("%v: code=%d body=%v", args, code, edit.body)
		}
	}
}

func TestTodoCompletionTarget(t *testing.T) {
	api, _ := newFakeAPI(t)
	writeConfig(t, map[string]any{"token": "pb_test", "space_id": 12})
	var method string
	var body map[string]any
	var query url.Values
	api.routes["/api/v1/spaces/12/tasks/42/todos/3/completion"] = func(w http.ResponseWriter, r *http.Request) {
		method, query, body = r.Method, r.URL.Query(), nil
		if method == "PUT" {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("invalid completion body: %v", err)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": map[string]any{"number": 3}})
	}
	for _, tc := range []struct {
		command, method string
		args            []string
		body            map[string]any
		query           url.Values
	}{
		{"done", "PUT", nil, map[string]any{"assignee": "me"}, url.Values{}},
		{"done", "PUT", []string{"--assignee", "鈴木", "--comment", "確認しました"}, map[string]any{"assignee": "鈴木", "comment": "確認しました"}, url.Values{}},
		{"done", "PUT", []string{"--whole"}, map[string]any{}, url.Values{}},
		{"reopen", "DELETE", nil, nil, url.Values{"assignee": {"me"}}},
		{"reopen", "DELETE", []string{"--assignee", "鈴木 & 田中"}, nil, url.Values{"assignee": {"鈴木 & 田中"}}},
		{"reopen", "DELETE", []string{"--whole"}, nil, url.Values{}},
	} {
		args := append([]string{"todo", tc.command, "42", "3", "--yes"}, tc.args...)
		env, _, code := run(t, args...)
		if code != 0 || method != tc.method || !reflect.DeepEqual(body, tc.body) || !reflect.DeepEqual(query, tc.query) {
			t.Fatalf("%v: code=%d env=%v method=%s body=%v query=%v", args, code, env, method, body, query)
		}
	}
}

func TestTodoWriteInvalidFlags(t *testing.T) {
	api, _ := newFakeAPI(t)
	writeConfig(t, map[string]any{"token": "pb_test", "space_id": 12})
	for _, suffix := range []string{"", "/3", "/3/completion"} {
		api.routes["/api/v1/spaces/12/tasks/42/todos"+suffix] = func(w http.ResponseWriter, r *http.Request) {
			t.Errorf("unexpected write: %s %s", r.Method, r.URL)
		}
	}
	for _, args := range [][]string{
		{"create", "42", "--name", "  "},
		{"create", "42", "--name", "x", "--assignee", ""},
		{"create", "42", "--name", "x", "--due-time", "12:34"},
		{"create", "42", "--name", "x", "--due-date", "2027-02-29"},
		{"create", "42", "--name", "x", "--comment", "依頼先なし"},
		{"create", "42", "--name", "x", "--assignee", "17", "--document", "-", "--comment", "-"},
		{"edit", "42", "3"},
		{"edit", "42", "3", "--name", ""},
		{"edit", "42", "3", "--owner", " "},
		{"edit", "42", "3", "--set-assignees", ""},
		{"edit", "42", "3", "--set-assignees", "me,,3"},
		{"edit", "42", "3", "--set-assignees", "me", "--clear-assignees"},
		{"edit", "42", "3", "--clear-due", "--due-date", "2027-01-01"},
		{"edit", "42", "3", "--clear-due", "--due-time", "17:30"},
		{"edit", "42", "3", "--clear-due-time", "--due-time", "17:30"},
		{"edit", "42", "3", "--due-time", "24:00"},
		{"edit", "42", "3", "--document", "-"},
		{"done", "42", "3", "--assignee", ""},
		{"done", "42", "3", "--assignee", "17", "--assignee", "me"},
		{"done", "42", "3", "--assignee", "me", "--whole"},
		{"done", "42", "3", "--comment", "-"},
		{"done", "42", "3", "--space", ""},
		{"done", "42", "0"},
		{"reopen", "42", "3", "--assignee", "  "},
		{"reopen", "42", "3", "--assignee", "7", "--whole"},
		{"reopen", "42", "3", "--comment", "x"},
	} {
		env, _, code := run(t, append(append([]string{"todo"}, args...), "--yes")...)
		if code != 1 || env["error"] != "argument" {
			t.Fatalf("%v: code=%d env=%v", args, code, env)
		}
	}
}
