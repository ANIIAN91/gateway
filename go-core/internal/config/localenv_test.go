package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteEnvValuesUpdatesOnlyRequestedKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("# keep\nOPENAI_MODEL='mock'\nexport RESEARCHOPS_S3_BUCKET='old'\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := WriteEnvValues(path, map[string]string{
		"RESEARCHOPS_S3_BUCKET":            "researchops",
		"RESEARCHOPS_S3_SECRET_ACCESS_KEY": "secret'value",
	})
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	if !strings.Contains(text, "# keep\n") || !strings.Contains(text, "OPENAI_MODEL='mock'") {
		t.Fatalf("unrelated env content was not preserved: %s", text)
	}
	if !strings.Contains(text, "RESEARCHOPS_S3_BUCKET='researchops'") {
		t.Fatalf("bucket was not updated: %s", text)
	}
	if !strings.Contains(text, "RESEARCHOPS_S3_SECRET_ACCESS_KEY='secret'\\''value'") {
		t.Fatalf("secret was not shell-quoted safely: %s", text)
	}
}

func TestWriteEnvValuesRequiresPath(t *testing.T) {
	if err := WriteEnvValues("", map[string]string{"RESEARCHOPS_S3_BUCKET": "researchops"}); err == nil {
		t.Fatal("expected missing env path error")
	}
}

func TestReadEnvValuesParsesWrittenQuotedValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := WriteEnvValues(path, map[string]string{
		"RESEARCHOPS_LLM_PROVIDER": "openai-responses",
		"RESEARCHOPS_LLM_API_KEY":  "secret'value",
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# keep\nexport OPENAI_MODEL=\"gpt-5.5\"\n"+mustReadString(t, path)), 0o600); err != nil {
		t.Fatal(err)
	}
	values, err := ReadEnvValues(path)
	if err != nil {
		t.Fatal(err)
	}
	if values["RESEARCHOPS_LLM_PROVIDER"] != "openai-responses" || values["RESEARCHOPS_LLM_API_KEY"] != "secret'value" || values["OPENAI_MODEL"] != "gpt-5.5" {
		t.Fatalf("unexpected env values: %#v", values)
	}
}

func mustReadString(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
