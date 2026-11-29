package pixspec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRejectsModifiedSpec(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pix.yaml")
	if err := os.WriteFile(path, []byte("openapi: 3.0.0\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("Load() error = %v, want checksum error", err)
	}
}
