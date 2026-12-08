package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"windshift-agent/internal/llm"
)

func TestRunPromptRetriesEmptyCompletion(t *testing.T) {
	for _, tc := range []struct {
		name, second, wantType, wantText string
	}{
		{"still empty", " \n", "error", "no text or tool calls"},
		{"explained no change", "Already fixed; no change needed.", "message", "Already fixed; no change needed."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				text := ""
				if calls.Add(1) > 1 {
					text = tc.second
				}
				content, _ := json.Marshal(text)
				fmt.Fprintf(w, `{"choices":[{"message":{"role":"assistant","content":%s},"finish_reason":"stop"}]}`, content)
			}))
			defer server.Close()

			var out bytes.Buffer
			a := newAgent(llm.New(server.URL, "", 1024), toolDefs(false), 32000, &out)
			a.runPrompt(context.Background(), "Check the reported bug.")

			var terminal, retries int
			for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
				var event struct{ Type, Message, Text string }
				if err := json.Unmarshal([]byte(line), &event); err != nil {
					t.Fatal(err)
				}
				switch event.Type {
				case "retry":
					retries++
				case "message", "error", "finish":
					terminal++
					if event.Type != tc.wantType || !strings.Contains(event.Message+event.Text, tc.wantText) {
						t.Fatalf("unexpected terminal event: %s", line)
					}
				}
			}
			if calls.Load() != 2 || retries != 1 || terminal != 1 {
				t.Fatalf("calls=%d retries=%d terminal events=%d", calls.Load(), retries, terminal)
			}
		})
	}
}

func TestSelfCommentedOnItem(t *testing.T) {
	const itemID = "WI-471"
	tests := []struct {
		name    string
		command string
		itemID  string
		want    bool
	}{
		{
			name:    "documented form with env var",
			command: `ws comment add $WINDSHIFT_ITEM_ID -m "Found the cause and left a note"`,
			itemID:  itemID,
			want:    true,
		},
		{
			name:    "literal item id",
			command: `ws comment add WI-471 -m "done"`,
			itemID:  itemID,
			want:    true,
		},
		{
			name:    "compound command, comment second",
			command: `cd /workspace && ws comment add $WINDSHIFT_ITEM_ID -m "progress"`,
			itemID:  itemID,
			want:    true,
		},
		{
			name:    "quoted env var",
			command: `ws comment add "${WINDSHIFT_ITEM_ID}" -m "hi"`,
			itemID:  itemID,
			want:    true,
		},
		{
			name:    "comment list is not a post",
			command: `ws comment list $WINDSHIFT_ITEM_ID`,
			itemID:  itemID,
			want:    false,
		},
		{
			name:    "unrelated ws command",
			command: `ws task get $WINDSHIFT_ITEM_ID`,
			itemID:  itemID,
			want:    false,
		},
		{
			name:    "add verb without item reference",
			command: `ws comment add WI-999 -m "other item"`,
			itemID:  itemID,
			want:    false,
		},
		{
			name:    "empty item id never matches",
			command: `ws comment add $WINDSHIFT_ITEM_ID -m "hi"`,
			itemID:  "",
			want:    false,
		},
		{
			name:    "git commit mentioning the item key",
			command: `git commit -m "fix(x): handle edge case (WI-471)"`,
			itemID:  itemID,
			want:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := selfCommentedOnItem(tt.command, tt.itemID); got != tt.want {
				t.Fatalf("selfCommentedOnItem(%q, %q) = %v, want %v", tt.command, tt.itemID, got, tt.want)
			}
		})
	}
}
