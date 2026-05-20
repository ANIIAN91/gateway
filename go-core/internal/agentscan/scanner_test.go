package agentscan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDirParsesAgentProfileDefinitions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lab-server-ops.agent.json")
	if err := os.WriteFile(path, []byte(`{"name":"Lab Server Ops","kind":"ops","capability":"ssh maintenance"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	result := ScanDir(dir)
	if len(result.Errors) != 0 {
		t.Fatalf("unexpected scan errors: %#v", result.Errors)
	}
	if len(result.Profiles) != 1 {
		t.Fatalf("expected one profile, got %#v", result.Profiles)
	}
	profile := result.Profiles[0]
	if profile.ID != "file-lab-server-ops" || profile.Name != "Lab Server Ops" || profile.Kind != "ops" || profile.Capability != "ssh maintenance" {
		t.Fatalf("unexpected profile: %#v", profile)
	}
}

func TestScanDirRejectsUnsupportedFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "unsafe.json")
	if err := os.WriteFile(path, []byte(`{"name":"Unsafe","api_key":"secret"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	result := ScanDir(dir)
	if len(result.Profiles) != 0 {
		t.Fatalf("unsafe profile should not be parsed: %#v", result.Profiles)
	}
	if len(result.Errors) != 1 {
		t.Fatalf("expected one scan error, got %#v", result.Errors)
	}
}

func TestScanDirMissingDirectoryIsEmpty(t *testing.T) {
	result := ScanDir(filepath.Join(t.TempDir(), "missing"))
	if len(result.Profiles) != 0 || len(result.Errors) != 0 {
		t.Fatalf("missing scan directory should be empty, got %#v", result)
	}
}
