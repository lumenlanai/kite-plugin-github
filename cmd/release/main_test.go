package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildRelease(t *testing.T) {
	t.Chdir(t.TempDir())
	manifest := []byte("{\n  \"name\": \"sample\", \"version\": \"1.3.0\",\n  \"extensions\": {\"com.lumenlan.kite\": {\"protocol\": \"1.3\"}}\n}\n")
	if err := os.WriteFile("plugin.json", manifest, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("packages", 0o755); err != nil {
		t.Fatal(err)
	}
	expectedPlatforms := []string{"any", "darwin-amd64", "darwin-arm64", "linux-amd64", "linux-arm64", "windows-amd64", "windows-arm64"}
	for _, platform := range expectedPlatforms {
		filename := "sample-1.3.0-" + platform + ".zip"
		if err := os.WriteFile(filepath.Join("packages", filename), []byte("fixture:"+platform), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := run([]string{"build", "-dist", "packages"}, "v1.3.0", true); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("packages/release.json")
	if err != nil {
		t.Fatal(err)
	}
	var output struct {
		Name           string `json:"name"`
		Version        string `json:"version"`
		Protocol       string `json:"protocol"`
		MinCore        string `json:"minCore"`
		Source         string `json:"source"`
		ManifestSHA256 string `json:"manifestSha256"`
		Artifacts      []struct {
			Platform string `json:"platform"`
			URL      string `json:"url"`
			SHA256   string `json:"sha256"`
		} `json:"artifacts"`
	}
	if err := json.Unmarshal(raw, &output); err != nil {
		t.Fatal(err)
	}
	if output.Name != "sample" || output.Version != "1.3.0" || output.Protocol != "1.3" ||
		output.MinCore != "v0.53.0" || output.Source != "official" ||
		output.ManifestSHA256 != fmt.Sprintf("%x", sha256.Sum256(manifest)) ||
		len(output.Artifacts) != len(expectedPlatforms) {
		t.Fatalf("invalid release: %s", raw)
	}
	for i, platform := range expectedPlatforms {
		entry := output.Artifacts[i]
		wantURL := "https://plugins.lumenlan.com/v1/packages/sample/1.3.0/sample-1.3.0-" + platform + ".zip"
		wantSHA := fmt.Sprintf("%x", sha256.Sum256([]byte("fixture:"+platform)))
		if entry.Platform != platform || entry.URL != wantURL || entry.SHA256 != wantSHA {
			t.Fatalf("artifact %d: %+v, want %s %s %s", i, entry, platform, wantURL, wantSHA)
		}
	}
	copied, err := os.ReadFile("packages/plugin.json")
	if err != nil || !bytes.Equal(copied, manifest) {
		t.Fatalf("manifest copy differs from input: %v", err)
	}
	if err := run([]string{"build", "-dist", "packages"}, "", false); err != nil {
		t.Fatalf("rehearsal without a tag: %v", err)
	}
	for _, tag := range []string{"v9.9.9", ""} {
		if err := run([]string{"build", "-dist", "packages"}, tag, true); err == nil ||
			!strings.Contains(err.Error(), "does not match manifest version") {
			t.Fatalf("mismatched release tag %q returned %v", tag, err)
		}
	}
}

func TestPackagesCarryTheGuide(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	manifestRaw, err := os.ReadFile(filepath.Join(root, "plugin.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		t.Fatal(err)
	}
	distDirs := []string{t.TempDir(), t.TempDir()}
	for i, tz := range []string{"UTC", "Asia/Shanghai"} {
		if i > 0 {
			time.Sleep(2100 * time.Millisecond)
		}
		cmd := exec.Command("make", "package", "CURDIR="+distDirs[i], "GO=true")
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "TZ="+tz)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("make package in %s: %v\n%s", tz, err, out)
		}
	}
	const guideName = "skills/github/SKILL.md"
	const guidePrefix = "---\nname: github\ndescription: "
	wantModified := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, platform := range platforms {
		filename := fmt.Sprintf("%s-%s-%s.zip", manifest.Name, manifest.Version, platform)
		first, err := os.ReadFile(filepath.Join(distDirs[0], "dist", filename))
		if err != nil {
			t.Fatal(err)
		}
		second, err := os.ReadFile(filepath.Join(distDirs[1], "dist", filename))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first, second) {
			t.Errorf("%s differs between UTC and Asia/Shanghai packages", filename)
		}
		archive, err := zip.NewReader(bytes.NewReader(first), int64(len(first)))
		if err != nil {
			t.Fatalf("%s: %v", filename, err)
		}
		var guide []byte
		for _, entry := range archive.File {
			if strings.HasPrefix(entry.Name, "./") {
				t.Errorf("%s entry %q has a ./ prefix", filename, entry.Name)
			}
			if !entry.Modified.Equal(wantModified) {
				t.Errorf("%s entry %q modified at %s, want %s", filename, entry.Name,
					entry.Modified.UTC().Format(time.RFC3339), wantModified.Format(time.RFC3339))
			}
			if entry.Name == guideName {
				reader, err := entry.Open()
				if err != nil {
					t.Fatalf("%s %s: %v", filename, guideName, err)
				}
				guide, err = io.ReadAll(reader)
				if closeErr := reader.Close(); err == nil {
					err = closeErr
				}
				if err != nil {
					t.Fatalf("%s %s: %v", filename, guideName, err)
				}
			}
		}
		if len(guide) == 0 || !strings.HasPrefix(string(guide), guidePrefix) {
			t.Errorf("%s is missing a non-empty %s with GitHub frontmatter", filename, guideName)
		}
	}
}
