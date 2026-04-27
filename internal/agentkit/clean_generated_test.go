package agentkit

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCleanGeneratedKeepsPackages(t *testing.T) {
	repo := t.TempDir()
	cfg := &Config{
		Version:        1,
		AgentWorkDir:   ".agent-work",
		DefaultPackage: "app",
		Packages: map[string]ConfigPackageMeta{
			"app": {StackID: "golang"},
		},
	}
	if err := SaveConfig(ConfigPath(repo), cfg); err != nil {
		t.Fatal(err)
	}
	agent := filepath.Join(repo, ".agent-work")
	pkgFile := filepath.Join(agent, "packages", "app", "PRD.md")
	if err := os.MkdirAll(filepath.Dir(pkgFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pkgFile, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{
		".agent-work/stack-profile.md",
		".agent-work/wizard-context.md",
		".agent-work/generated-prompts/01-create-prd.md",
	} {
		p := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rules := filepath.Join(repo, ".cursor", "rules")
	if err := os.MkdirAll(rules, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"agent-kit-session-router.mdc", "agent-kit-workspace.mdc", "agent-kit-stack-golang.mdc"} {
		if err := os.WriteFile(filepath.Join(rules, name), []byte("r"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	res, err := CleanGenerated(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) < 5 {
		t.Fatalf("ожидалось несколько удалений, получено %v", res.Removed)
	}
	if _, err := os.Stat(pkgFile); err != nil {
		t.Fatalf("packages должен сохраниться: %v", err)
	}
	if _, err := os.Stat(filepath.Join(agent, "stack-profile.md")); !os.IsNotExist(err) {
		t.Fatal("stack-profile.md должен быть удалён")
	}
	if _, err := os.Stat(filepath.Join(agent, "generated-prompts")); !os.IsNotExist(err) {
		t.Fatal("generated-prompts должен быть удалён")
	}
	if _, err := os.Stat(filepath.Join(rules, "agent-kit-session-router.mdc")); !os.IsNotExist(err) {
		t.Fatal("agent-kit-session-router.mdc должен быть удалён")
	}
	if _, err := os.Stat(filepath.Join(rules, "agent-kit-workspace.mdc")); !os.IsNotExist(err) {
		t.Fatal("agent-kit-workspace.mdc должен быть удалён")
	}
	if _, err := os.Stat(ConfigPath(repo)); !os.IsNotExist(err) {
		t.Fatal("agent-prompt-kit.config.json должен быть удалён")
	}
	if _, err := os.Stat(agent); err != nil {
		t.Fatalf("рабочая зона с непустым packages/ должна остаться: %v", err)
	}
}

func TestCleanGeneratedRemovesAgentWorkWhenPackagesEmpty(t *testing.T) {
	repo := t.TempDir()
	cfg := &Config{
		Version:        1,
		AgentWorkDir:   ".agent-work",
		DefaultPackage: "app",
		Packages: map[string]ConfigPackageMeta{
			"app": {StackID: "golang"},
		},
	}
	if err := SaveConfig(ConfigPath(repo), cfg); err != nil {
		t.Fatal(err)
	}
	agent := filepath.Join(repo, ".agent-work")
	pkgDir := filepath.Join(agent, "packages")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{
		".agent-work/stack-profile.md",
		".agent-work/generated-prompts/01-create-prd.md",
	} {
		p := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rules := filepath.Join(repo, ".cursor", "rules")
	if err := os.MkdirAll(rules, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rules, "agent-kit-session-router.mdc"), []byte("r"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := CleanGenerated(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) < 1 {
		t.Fatalf("ожидались удаления, получено %v", res.Removed)
	}
	if _, err := os.Stat(ConfigPath(repo)); !os.IsNotExist(err) {
		t.Fatal("конфиг должен быть удалён")
	}
	if _, err := os.Stat(agent); !os.IsNotExist(err) {
		t.Fatal("при пустой packages/ рабочая зона должна быть удалена целиком")
	}
}

func TestResolveRepoWithConfigWalksUp(t *testing.T) {
	repo := t.TempDir()
	if err := SaveConfig(ConfigPath(repo), &Config{
		Version:        1,
		AgentWorkDir:   ".agent-work",
		DefaultPackage: "app",
		Packages:       map[string]ConfigPackageMeta{"app": {StackID: "generic"}},
	}); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(repo, "deep", "nested")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := ResolveRepoWithConfig(sub)
	if err != nil {
		t.Fatal(err)
	}
	if got != repo {
		t.Fatalf("ResolveRepoWithConfig: %q, want %q", got, repo)
	}
}

func TestResolveAgentDirAbsRejectsEscape(t *testing.T) {
	repo := t.TempDir()
	_, err := resolveAgentDirAbs(repo, ".."+string(filepath.Separator)+"etc")
	if err == nil {
		t.Fatal("ожидалась ошибка для agent_work_dir вне репозитория")
	}
}
