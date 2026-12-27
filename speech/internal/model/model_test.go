package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChangedModelFilesAreRefused(t *testing.T) {
	dir := t.TempDir()
	if _, err := Open(dir, 1); !os.IsNotExist(err) {
		t.Fatalf("empty folder gave %v", err)
	}
	var sums strings.Builder
	for _, name := range required {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
		digest, err := sum(path)
		if err != nil {
			t.Fatal(err)
		}
		sums.WriteString(digest + "  " + name + "\n")
	}
	if err := os.WriteFile(filepath.Join(dir, checksums), []byte(sums.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verify(dir, required); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "joiner.onnx"), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verify(dir, required); err == nil || !strings.Contains(err.Error(), "joiner.onnx") {
		t.Fatalf("changed file gave %v", err)
	}
}
