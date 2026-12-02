package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestTaskUpdatePropertyCommands(t *testing.T) {
	for _, tc := range []struct {
		name            string
		args            []string
		property, value string
	}{
		{"clear assignee", []string{"--agent-assignee", ""}, "agent-assignee", ""},
		{"move and rename", []string{"--parent", "milestone", "--title", "Playable"}, "parent", "milestone"},
		{"follow-up", []string{"--resume", "--comment", "Retest the build"}, "resume", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := setupMockTransport(t, http.StatusOK, `{"ok":true}`)
			t.Setenv("KANDEV_API_URL", "http://kandev.test")
			t.Setenv("KANDEV_API_KEY", "test-key-123")
			t.Setenv("KANDEV_TASK_ID", "card")
			if n := runKandevCLI(append([]string{"task", "update"}, tc.args...)); n != 0 {
				t.Fatal(n)
			}
			var body map[string]string
			if err := json.Unmarshal([]byte(got.Body), &body); err != nil {
				t.Fatal(err)
			}
			if got.Method != "PATCH" || got.Path != "/api/v1/office/runtime/tasks/card" || body["property"] != tc.property || body["value"] != tc.value {
				t.Fatalf("unexpected request %s %s %v", got.Method, got.Path, body)
			}
			if tc.property == "parent" && body["title"] != "Playable" {
				t.Fatal(body)
			}
			if tc.property == "resume" && body["comment"] != "Retest the build" {
				t.Fatal(body)
			}
		})
	}
}
