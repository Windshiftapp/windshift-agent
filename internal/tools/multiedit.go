package tools

import (
	"fmt"
	"os"
	"strings"
)

const MultiEditName = "multiedit"

func multiEdit(path string, edits []any) string {
	if len(edits) == 0 {
		return "(edits must be a non-empty array)"
	}
	resolved, err := resolveWorkspacePath(path, false)
	if err != nil {
		return fmt.Sprintf("(path error: %v)", err)
	}
	raw, err := os.ReadFile(resolved)
	if err != nil {
		return fmt.Sprintf("(read error: %v)", err)
	}
	content := string(raw)
	var report strings.Builder
	applied := 0
	for i, item := range edits {
		args, _ := item.(map[string]any)
		old, okOld := args["old_string"].(string)
		newText, okNew := args["new_string"].(string)
		if !okOld || !okNew {
			fmt.Fprintf(&report, "\n%d: skipped (expected string old_string and new_string)", i+1)
			continue
		}
		next, reason := replaceUnique(content, path, old, newText)
		if reason != "" {
			fmt.Fprintf(&report, "\n%d: skipped %s", i+1, reason)
			continue
		}
		content = next
		applied++
		fmt.Fprintf(&report, "\n%d: applied", i+1)
	}
	if applied > 0 {
		if err := os.WriteFile(resolved, []byte(content), 0o644); err != nil {
			return fmt.Sprintf("(write error: %v)", err)
		}
	}
	return fmt.Sprintf("%s: applied %d/%d edits%s", path, applied, len(edits), report.String())
}

func MultiEditSchema() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        MultiEditName,
			"description": "Apply ordered exact replacements to one existing file. Each old_string must match once after prior successful edits. Failed entries are skipped; retry only the numbered skipped edits. An explicit empty new_string deletes the match.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{"type": "string", "description": "File under /workspace."},
					"edits": map[string]any{"type": "array", "items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"old_string": map[string]any{"type": "string"},
							"new_string": map[string]any{"type": "string"},
						},
						"required": []string{"old_string", "new_string"},
					}},
				},
				"required": []string{"path", "edits"},
			},
		},
	}
}
