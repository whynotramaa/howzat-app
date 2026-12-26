package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhoneAndServerAgree(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	wasm := filepath.Join(t.TempDir(), "engine.wasm")
	build := exec.Command("go", "build", "-o", wasm, ".")
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob("../../engine/testdata/*.json")
	args := append([]string{"parity.mjs", wasm, filepath.Join(strings.TrimSpace(string(root)), "lib/wasm/wasm_exec.js")}, files...)
	node := exec.Command("node", args...)
	node.Stderr = os.Stderr
	out, err := node.Output()
	if err != nil {
		t.Fatal(err)
	}
	var phone []struct{ Last, History string }
	if err := json.Unmarshal(out, &phone); err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 || len(phone) != len(files) {
		t.Fatalf("got %d results for %d matches", len(phone), len(files))
	}
	server := newBridge()
	for i, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if got := server.open(string(raw)); got != phone[i].Last {
			t.Errorf("%s differs\nserver %s\nphone  %s", filepath.Base(file), got, phone[i].Last)
		}
		if got := server.history(i + 1); got != phone[i].History {
			t.Errorf("%s history differs", filepath.Base(file))
		}
	}
}
