package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	chmctx "windshift-agent/internal/ctx"
)

func TestMultiEditReportsPartialSuccessInOrder(t *testing.T) {
	root := workspaceRoot
	workspaceRoot = t.TempDir()
	t.Cleanup(func() { workspaceRoot = root })
	path := filepath.Join(workspaceRoot, "sample")
	if err := os.WriteFile(path, []byte("old keep dup dup remove"), 0o600); err != nil {
		t.Fatal(err)
	}
	edits := []any{
		map[string]any{"old_string": "old", "new_string": "middle"},
		map[string]any{"old_string": "dup", "new_string": "ambiguous"},
		map[string]any{"old_string": "keep"},
		map[string]any{"old_string": "middle", "new_string": "final"},
		map[string]any{"old_string": " remove", "new_string": ""},
	}
	result := Execute(context.Background(), chmctx.ToolCall{Name: MultiEditName, Arguments: map[string]any{"path": "sample", "edits": edits}})
	for _, want := range []string{"applied 3/5", "1: applied", "2: skipped (ambiguous", "3: skipped", "4: applied", "5: applied"} {
		if !strings.Contains(result.Content, want) {
			t.Errorf("missing %q in %q", want, result.Content)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "final keep dup dup" {
		t.Fatalf("content = %q, err = %v", got, err)
	}
}
