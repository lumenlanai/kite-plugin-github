package github

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestGitHubRunners(t *testing.T) {
	const runner = `{"id":123,"name":"worker","os":"linux","status":"online","busy":true,"labels":[{"name":"self-hosted"},{"name":"arm64"}]}`
	const allRows = `[{"id":"123","kind":"runner","name":"worker","state":"busy","detail":"linux · self-hosted · arm64","actions":[]}]`
	var requests []string
	plugin, err := New(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet || req.URL.Scheme != "https" || req.URL.Hostname() != "api.github.com" ||
			req.Header.Get("Authorization") != "" ||
			req.Header.Get("Accept") != "application/vnd.github+json" {
			t.Fatal("unexpected GitHub endpoint, method, or headers")
		}
		route := req.URL.RequestURI()
		requests = append(requests, route)
		var body string
		status := http.StatusOK
		switch route {
		case "/user/orgs?per_page=10&page=1":
			body = `[{"login":"denied"},{"login":"team"}]`
		case "/repos/owner/unchosen/actions/runners?per_page=50&page=1":
			status, body = http.StatusNotFound, `{"message":"Not Found"}`
		case "/orgs/denied/actions/runners?per_page=50&page=1":
			status, body = http.StatusForbidden, `{"message":"forbidden"}`
		case "/orgs/team/actions/runners?per_page=50&page=1",
			"/repos/owner/project/actions/runners?per_page=50&page=1":
			body = `{"total_count":51,"runners":[` + runner + `]}`
		case "/orgs/team/actions/runners?per_page=50&page=2",
			"/repos/owner/project/actions/runners?per_page=50&page=2":
			body = `{"total_count":51,"runners":[]}`
		default:
			return nil, fmt.Errorf("unexpected GitHub request %s", route)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, arguments, status, rows, next string
		routes                              []string
	}{
		{"organization first page", `{"org":"team"}`, "ok", allRows, "2", []string{
			"/orgs/team/actions/runners?per_page=50&page=1",
		}},
		{"organization second page", `{"org":"team","cursor":"2"}`, "ok", "[]", "", []string{
			"/orgs/team/actions/runners?per_page=50&page=2",
		}},
		{"repository first page", `{"owner":"owner","repo":"project"}`, "ok", allRows, "2", []string{
			"/repos/owner/project/actions/runners?per_page=50&page=1",
		}},
		{"repository second page", `{"owner":"owner","repo":"project","cursor":"2"}`, "ok", "[]", "", []string{
			"/repos/owner/project/actions/runners?per_page=50&page=2",
		}},
		{"repository out of reach", `{"owner":"owner","repo":"unchosen"}`, "empty", "[]", "", []string{
			"/repos/owner/unchosen/actions/runners?per_page=50&page=1",
		}},
		{"organizations first page", `{}`, "permission_denied", allRows, "1.2.0", []string{
			"/user/orgs?per_page=10&page=1", "/orgs/denied/actions/runners?per_page=50&page=1",
			"/orgs/team/actions/runners?per_page=50&page=1",
		}},
		{"organizations continued", `{"cursor":"1.2.0"}`, "ok", "[]", "", []string{
			"/user/orgs?per_page=10&page=1", "/orgs/team/actions/runners?per_page=50&page=2",
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			requests = nil
			request := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_runners","arguments":%s,"_meta":{}}}`, test.arguments)
			reply := plugin.Handle(t.Context(), []byte(request))
			var output struct {
				Result struct {
					Content []struct {
						Type string `json:"type"`
						Text string `json:"text"`
					} `json:"content"`
					IsError bool `json:"isError"`
					Data    struct {
						Status    string          `json:"status"`
						Total     int             `json:"total"`
						Rows      json.RawMessage `json:"rows"`
						Next      string          `json:"next"`
						FetchedAt *string         `json:"fetchedAt"`
					} `json:"structuredContent"`
				} `json:"result"`
				Error json.RawMessage `json:"error"`
			}
			if err := json.Unmarshal(reply, &output); err != nil || output.Error != nil || output.Result.IsError {
				t.Fatalf("invalid tool response %s (%v)", reply, err)
			}
			data := output.Result.Data
			total := 51
			if test.status == "empty" {
				total = 0
			}
			if data.Status != test.status || data.Total != total || data.Next != test.next ||
				data.FetchedAt == nil || *data.FetchedAt != "" || string(data.Rows) != test.rows {
				t.Fatalf("unexpected runner data: %s", reply)
			}
			if len(output.Result.Content) != 1 || output.Result.Content[0].Type != "text" ||
				!strings.Contains(output.Result.Content[0].Text, `"rows":`+test.rows) {
				t.Fatalf("unexpected text content: %s", reply)
			}
			if !slices.Equal(requests, test.routes) {
				t.Fatalf("calls %q, want %q", requests, test.routes)
			}
		})
	}
}
