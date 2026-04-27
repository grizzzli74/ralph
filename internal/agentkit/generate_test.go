package agentkit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/grizzzli/ralph/internal/kitembed"
)

func TestGenerateSmoke(t *testing.T) {
	repo := t.TempDir()
	cfg := &Config{
		Version:        1,
		AgentWorkDir:   ".agent-work",
		DefaultPackage: "app",
		Packages: map[string]ConfigPackageMeta{
			"app": {StackID: "golang"},
		},
	}
	kitFS, kitHint, err := PrepareKit(repo, cfg.AgentWorkDir, "", kitembed.Embedded)
	if err != nil {
		t.Fatal(err)
	}
	if kitHint != "embedded" {
		t.Fatalf("kitHint: %q", kitHint)
	}
	res, err := Generate(repo, kitFS, cfg, "app", GenerateOptions{
		KitHint:         kitHint,
		IncludeResearch: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.GeneratedPromptPaths) != 5 {
		t.Fatalf("ожидалось 5 промптов (00 + 01–04 с research), получено %d", len(res.GeneratedPromptPaths))
	}
	prdPath := filepath.Join(repo, ".agent-work", "generated-prompts", "01-create-prd.md")
	prdRaw, err := os.ReadFile(prdPath)
	if err != nil {
		t.Fatal(err)
	}
	prd := string(prdRaw)
	if !strings.Contains(prd, "# PRD Creation Assistant") {
		t.Fatalf("01-create-prd: ожидался PRD Creation Assistant, префикс %q", prd[:min(120, len(prd))])
	}
	if strings.Contains(prd, "{{AGENT_WORK_DIR}}") || strings.Contains(prd, "{{PACKAGE_ROOT}}") {
		t.Fatalf("01-create-prd: остались нераскрытые плейсхолдеры")
	}
	if !strings.Contains(prd, ".agent-work/packages/app") || !strings.Contains(prd, ".agent-work/stack-profile.md") {
		t.Fatalf("01-create-prd: ожидались раскрытые пути PACKAGE_ROOT / STACK_PROFILE_PATH")
	}

	tasksPath := filepath.Join(repo, ".agent-work", "generated-prompts", "02-prd-to-tasks.md")
	tasksRaw, err := os.ReadFile(tasksPath)
	if err != nil {
		t.Fatal(err)
	}
	s := string(tasksRaw)
	if !strings.Contains(s, ".agent-work") || strings.Contains(s, "{{AGENT_WORK_DIR}}") {
		t.Fatalf("02-prd-to-tasks: подстановка agent_work_dir не применена: префикс %q", s[:min(120, len(s))])
	}
	if strings.Contains(s, "{{STACK_PROFILE_PATH}}") || !strings.Contains(s, ".agent-work/stack-profile.md") {
		t.Fatalf("02-prd-to-tasks: ожидалась подстановка STACK_PROFILE_PATH")
	}
	sr := filepath.Join(repo, ".agent-work", "generated-prompts", "00-session-router.md")
	srRaw, err := os.ReadFile(sr)
	if err != nil {
		t.Fatal(err)
	}
	srStr := string(srRaw)
	if strings.Contains(srStr, "{{AGENT_WORK_DIR}}") {
		t.Fatalf("00-session-router: остались нераскрытые плейсхолдеры")
	}
	if !strings.Contains(srStr, ".agent-work/stack-profile.md") {
		t.Fatalf("ожидалась подстановка STACK_PROFILE_PATH в 00-session-router")
	}
	if _, err := os.Stat(filepath.Join(repo, ".cursor", "rules", "agent-kit-session-router.mdc")); err == nil {
		t.Fatal("устаревший agent-kit-session-router.mdc не должен создаваться при Generate")
	}
	ws := filepath.Join(repo, ".cursor", "rules", "agent-kit-workspace.mdc")
	if _, err := os.Stat(ws); err != nil {
		t.Fatal(err)
	}
	prof := filepath.Join(repo, ".agent-work", "stack-profile.md")
	if _, err := os.Stat(prof); err != nil {
		t.Fatal(err)
	}
	pkgDir := filepath.Join(repo, ".agent-work", "packages", "app")
	if st, err := os.Stat(pkgDir); err != nil || !st.IsDir() {
		t.Fatalf("ожидался каталог пакета %s: %v", pkgDir, err)
	}
	if _, err := os.Stat(filepath.Join(repo, ".agent-work", "bundled-promts-kit")); err == nil {
		t.Fatal("не ожидается каталог bundled-promts-kit")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
