package main

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestRecordedRemoteToolRisks(t *testing.T) {
	recordingJSON, err := os.ReadFile("testdata/github-tools.json")
	if err != nil {
		t.Fatal(err)
	}
	var recording struct {
		Tools []struct {
			Name         string `json:"name"`
			ReadOnlyHint bool   `json:"readOnlyHint"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(recordingJSON, &recording); err != nil {
		t.Fatal(err)
	}
	expected := make(map[string]bool, len(recording.Tools))
	for _, tool := range recording.Tools {
		if _, duplicate := expected[tool.Name]; duplicate {
			t.Fatalf("duplicate recorded tool: %s", tool.Name)
		}
		expected[tool.Name] = tool.ReadOnlyHint
	}
	if len(expected) != 48 {
		t.Fatalf("recorded %d tools, want 48", len(expected))
	}
	// Opening and editing a pull request are ordinary writes the user is not
	// asked about each time. Every other writing tool stays unrated.
	writes := map[string]bool{"create_pull_request": true, "update_pull_request": true}
	manifestJSON, err := os.ReadFile("plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	type toolEntry struct {
		Server string  `json:"server"`
		Risk   *string `json:"risk"`
		Label  struct {
			ZH string `json:"zh"`
			EN string `json:"en"`
		} `json:"label"`
	}
	var manifest struct {
		Extensions map[string]struct {
			Tools map[string]toolEntry `json:"tools"`
		} `json:"extensions"`
	}
	if err := json.Unmarshal(manifestJSON, &manifest); err != nil {
		t.Fatal(err)
	}
	remote := make(map[string]toolEntry)
	for name, tool := range manifest.Extensions["com.lumenlan.kite"].Tools {
		if tool.Server == "github-remote" {
			remote[name] = tool
		}
	}
	got, want := slices.Sorted(maps.Keys(remote)), slices.Sorted(maps.Keys(expected))
	if !slices.Equal(got, want) {
		t.Fatalf("remote tool set is %v, want %v", got, want)
	}
	for _, name := range want {
		tool := remote[name]
		risk := tool.Risk
		if expected[name] {
			if risk == nil || *risk != "read" {
				t.Errorf("recorded read-only tool %q must declare read risk", name)
			}
			continue
		}
		if strings.TrimSpace(tool.Label.ZH) == "" || strings.TrimSpace(tool.Label.EN) == "" {
			t.Errorf("non-read-only tool %q must have Chinese and English labels", name)
		}
		if name == "actions_run_trigger" {
			for _, term := range []string{"Actions", "费用"} {
				if !strings.Contains(tool.Label.ZH, term) {
					t.Errorf("actions_run_trigger Chinese label must mention %q", term)
				}
			}
			for _, term := range []string{"Actions", "minutes", "charges"} {
				if !strings.Contains(tool.Label.EN, term) {
					t.Errorf("actions_run_trigger English label must mention %q", term)
				}
			}
		}
		if writes[name] {
			if risk == nil || *risk != "write" {
				t.Errorf("tool %q must declare write risk", name)
			}
		} else if risk != nil {
			t.Errorf("recorded non-read-only tool %q must omit risk, got %q", name, *risk)
		}
	}
}
