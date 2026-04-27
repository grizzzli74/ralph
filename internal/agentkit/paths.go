package agentkit

import (
	"os"
	"path/filepath"
	"strings"
)

func joinNoClean(elem ...string) string {
	return filepath.Clean(filepath.Join(elem...))
}

// FindKitRoot ищет корень kit (есть prompts/00-session-router.template.md или legacy 00-session-router.md), поднимаясь от startDir вверх.
func FindKitRoot(startDir string) (string, bool) {
	d, err := filepath.Abs(startDir)
	if err != nil {
		return "", false
	}
	for {
		if isKitDir(d) {
			return d, true
		}
		for _, nested := range kitNestedCandidates(d) {
			if isKitDir(nested) {
				return nested, true
			}
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
		d = parent
	}
	return "", false
}

func kitNestedCandidates(repoDir string) []string {
	return []string{
		filepath.Join(repoDir, "internal", "kitembed", "kit"),
		filepath.Join(repoDir, "promts-universal-kit"), // старый путь при копировании kit в проект
	}
}

func isKitDir(dir string) bool {
	if !hasKitSessionRouterPrompt(filepath.Join(dir, "prompts")) {
		return false
	}
	st, err := os.Stat(filepath.Join(dir, "default-stack-profile.md"))
	return err == nil && !st.IsDir()
}

func hasKitSessionRouterPrompt(promptsDir string) bool {
	for _, name := range []string{"00-session-router.template.md", "00-session-router.md"} {
		st, err := os.Stat(filepath.Join(promptsDir, name))
		if err == nil && !st.IsDir() {
			return true
		}
	}
	return false
}

// ValidKitRoot true, если dir — корень kit с шаблоном роутера в prompts/ (см. hasKitSessionRouterPrompt).
func ValidKitRoot(dir string) bool {
	d := strings.TrimSpace(dir)
	if d == "" {
		return false
	}
	abs, err := filepath.Abs(d)
	if err != nil {
		return false
	}
	return isKitDir(abs)
}

// FindRepoRoot ищет каталог с agent-prompt-kit.config.json, поднимаясь от startDir вверх.
func FindRepoRoot(startDir string) (string, bool) {
	d, err := filepath.Abs(startDir)
	if err != nil {
		return "", false
	}
	for {
		cfg := filepath.Join(d, "agent-prompt-kit.config.json")
		if st, err := os.Stat(cfg); err == nil && !st.IsDir() {
			return d, true
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
		d = parent
	}
	return "", false
}

// SlashPath нормализует путь для подстановки в Markdown (слэши `/`, без хвостового `/`).
func SlashPath(p string) string {
	s := filepath.ToSlash(filepath.Clean(p))
	return strings.TrimSuffix(s, "/")
}
