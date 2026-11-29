package mcpserver

import (
	"encoding/json"
	"fmt"
	"jira-mcp/internal/jira"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMyUnresolvedChecklist(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			JQL   string `json:"jql"`
			Token string `json:"nextPageToken"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		if !strings.Contains(in.JQL, "assignee = currentUser()") || !strings.Contains(in.JQL, "resolution IS EMPTY") || in.Token != "next" {
			t.Errorf("query=%+v", in)
		}
		fmt.Fprint(w, `{"issues":[{"key":"A-1","fields":{"summary":"Fix [parser]\nnext"}}],"isLast":true}`)
	}))
	defer s.Close()
	client, err := jira.NewClient(s.URL, "fixture@example.com", "fixture", s.Client())
	if err != nil {
		t.Fatal(err)
	}
	_, out, err := myUnresolved(client)(t.Context(), nil, MyUnresolvedInput{NextPageToken: "next"})
	if err != nil || out.Checklist != `- [ ] A-1 Fix \[parser\] next` || !out.IsLast {
		t.Fatalf("out=%+v err=%v", out, err)
	}
}
