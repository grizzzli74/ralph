package agentkit

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestFindKitRootEmbeddedRepoLayout(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	got, found := FindKitRoot(repoRoot)
	if !found {
		t.Fatal("FindKitRoot: ожидался kit в этом репозитории")
	}
	want := filepath.Join(repoRoot, "internal", "kitembed", "kit")
	if got != want {
		t.Fatalf("FindKitRoot: получено %q, ожидалось %q", got, want)
	}
}
