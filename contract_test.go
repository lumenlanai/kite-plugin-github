package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/lumenlanai/kite/pluginsdk/contract"
	"github.com/lumenlanai/kite/pluginsdk/manifest"
	"github.com/lumenlanai/kite/pluginsdk/server"
)

func TestContract(t *testing.T) {
	contract.Run(t, contract.Options{
		Root: ".",
		Calls: []contract.Call{{
			Server: "github", Tool: "list_runners",
			Arguments: json.RawMessage(`{"owner":"owner-fixture","org":"org-fixture"}`),
			Meta: map[string]json.RawMessage{
				server.MetaCallID: json.RawMessage(`"contract"`),
				server.MetaLocale: json.RawMessage(`"en"`),
			},
			Check: func(t *testing.T, result json.RawMessage, err error) {
				if err != nil {
					t.Fatal(err)
				}
				var reply struct {
					IsError           bool `json:"isError"`
					StructuredContent struct {
						Code string `json:"code"`
					} `json:"structuredContent"`
				}
				if err := json.Unmarshal(result, &reply); err != nil || !reply.IsError ||
					reply.StructuredContent.Code != "mcp_input_invalid" {
					t.Fatalf("invalid input returned %s (%v)", result, err)
				}
			},
		}},
	})
}

func TestResourceActionManifest(t *testing.T) {
	pluginJSON, err := os.ReadFile("plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	mcpJSON, err := os.ReadFile("mcp.json")
	if err != nil {
		t.Fatal(err)
	}
	m, err := manifest.Parse(pluginJSON, mcpJSON)
	if err != nil {
		t.Fatal(err)
	}
	if m.Protocol != "1.2" {
		t.Fatalf("plugin protocol = %q, want 1.2", m.Protocol)
	}
	for name, tool := range m.Tools {
		if tool.ResourceAction != nil {
			t.Fatalf("%s unexpectedly declares a resource action", name)
		}
	}

	const badTool = "list_runners"
	tool := m.Tools[badTool]
	tool.ResourceAction = &manifest.ResourceAction{Action: "start", Kinds: []string{"runner"}}
	m.Tools[badTool] = tool
	var invalid *manifest.InputError
	if err := m.Validate(); !errors.As(err, &invalid) || invalid.Field != "tools."+badTool+".resourceAction" {
		t.Fatalf("invalid action risk returned %v", err)
	}
}

// The fake service stands behind the host: it receives the account token and
// echoes it, and nothing the plugin returns carries it.
func TestContractProxy(t *testing.T) {
	const token = "contract-fixture-token"
	var sent []string
	contract.Run(t, contract.Options{
		Root: ".",
		Upstream: upstreamFunc(func(req *http.Request) (*http.Response, error) {
			sent = append(sent, req.Method+" "+req.URL.String()+" "+req.Header.Get("Authorization"))
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{},
				Body: io.NopCloser(strings.NewReader(strings.ReplaceAll(`{"total_count":1,"runners":[{"id":7,"name":"TOKEN","os":"linux","status":"online"}]}`, "TOKEN", token)))}, nil
		}),
		Calls: []contract.Call{{
			Server: "github", Tool: "list_runners", Arguments: json.RawMessage(`{"owner":"owner","repo":"project"}`),
			Check: func(t *testing.T, result json.RawMessage, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(result), token) || !strings.Contains(string(result), `"name":"**********************"`) {
					t.Fatalf("plugin returned %s", result)
				}
			},
		}},
	})
	want := "GET https://api.github.com/repos/owner/project/actions/runners?per_page=50&page=1 Bearer contract-fixture-token"
	if len(sent) != 1 || sent[0] != want {
		t.Fatalf("service received %q, want %q", sent, want)
	}
}

type upstreamFunc func(*http.Request) (*http.Response, error)

func (f upstreamFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
