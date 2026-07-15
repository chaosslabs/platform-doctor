package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunScanWritesJSONWhenOutputExtensionIsJSON(t *testing.T) {
	tmp := t.TempDir()
	output := filepath.Join(tmp, "report.json")

	code := Run([]string{"scan", fixturePath(t, "healthy-repo"), "--output", output}, &bytes.Buffer{}, &bytes.Buffer{})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !bytes.Contains(data, []byte(`"tool": "platform-doctor"`)) {
		t.Fatalf("expected json report, got:\n%s", string(data))
	}
}

func TestRunScanReturnsNonZeroForCriticalFindings(t *testing.T) {
	tmp := t.TempDir()
	output := filepath.Join(tmp, "report.md")
	var stderr bytes.Buffer

	code := Run([]string{"scan", fixturePath(t, "risky-repo"), "--output", output}, &bytes.Buffer{}, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d; stderr=%s", code, stderr.String())
	}
	if !bytes.Contains(stderr.Bytes(), []byte("critical finding")) {
		t.Fatalf("expected critical finding warning, got %s", stderr.String())
	}
}

func fixturePath(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join("..", "..", "testdata", name)
}
