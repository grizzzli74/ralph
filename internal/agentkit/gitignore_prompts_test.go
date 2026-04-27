package agentkit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureGitignoreAgentWorkDir_idempotent(t *testing.T) {
	dir := t.TempDir()
	changed, err := EnsureGitignoreAgentWorkDir(dir, ".agent-work")
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("ожидалось changed при первом вызове")
	}
	raw, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	s := string(raw)
	if !strings.Contains(s, "/.agent-work/") {
		t.Fatalf("ожидалось правило на всю папку: %s", s)
	}
	changed2, err := EnsureGitignoreAgentWorkDir(dir, ".agent-work")
	if err != nil {
		t.Fatal(err)
	}
	if changed2 {
		t.Fatal("повторный вызов не должен менять файл")
	}
}

func TestEnsureGitignoreAgentWorkDir_skipsIfAlreadyIgnored(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("/.agent-work/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := EnsureGitignoreAgentWorkDir(dir, ".agent-work")
	if err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Fatal("правило уже покрывает папку — не должны дописывать")
	}
}
