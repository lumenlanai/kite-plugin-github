package main

import (
	"encoding/json"
	"errors"
	"os"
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
				server.MetaCredentials: json.RawMessage(`{"token":"contract-placeholder"}`),
				server.MetaCallID:      json.RawMessage(`"contract"`),
				server.MetaLocale:      json.RawMessage(`"en"`),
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
	if m.Protocol != "1.1" {
		t.Fatalf("plugin protocol = %q, want 1.1", m.Protocol)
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
