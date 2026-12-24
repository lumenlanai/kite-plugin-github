package main

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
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
	var manifest struct {
		Extensions map[string]struct {
			Tools map[string]struct {
				Server string  `json:"server"`
				Risk   *string `json:"risk"`
			} `json:"tools"`
		} `json:"extensions"`
	}
	if err := json.Unmarshal(manifestJSON, &manifest); err != nil {
		t.Fatal(err)
	}
	remote := make(map[string]*string)
	for name, tool := range manifest.Extensions["com.lumenlan.kite"].Tools {
		if tool.Server == "github-remote" {
			remote[name] = tool.Risk
		}
	}
	got, want := slices.Sorted(maps.Keys(remote)), slices.Sorted(maps.Keys(expected))
	if !slices.Equal(got, want) {
		t.Fatalf("remote tool set is %v, want %v", got, want)
	}
	for _, name := range want {
		risk := remote[name]
		if expected[name] {
			if risk == nil || *risk != "read" {
				t.Errorf("recorded read-only tool %q must declare read risk", name)
			}
		} else if writes[name] {
			if risk == nil || *risk != "write" {
				t.Errorf("tool %q must declare write risk", name)
			}
		} else if risk != nil {
			t.Errorf("recorded non-read-only tool %q must omit risk, got %q", name, *risk)
		}
	}
}
