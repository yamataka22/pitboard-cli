package cli

import "testing"

func TestListRejectsInvalidPagination(t *testing.T) {
	newFakeAPI(t)
	writeConfig(t, map[string]any{"token": "pb_test", "space_id": 12})
	for _, resource := range []string{"task", "todo", "comment"} {
		for _, flags := range [][]string{{"--page", "0"}, {"--per-page", "-1"}, {"--all", "--page", "2"}} {
			args := append([]string{resource, "list"}, flags...)
			if _, _, code := run(t, args...); code != 1 {
				t.Fatalf("args=%v code=%d", args, code)
			}
		}
	}
}
