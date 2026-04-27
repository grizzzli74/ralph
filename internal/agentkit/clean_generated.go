package agentkit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CleanGeneratedResult перечисляет удалённые пути для вывода в CLI.
type CleanGeneratedResult struct {
	RepoRoot   string
	AgentDir   string
	Removed    []string
	NotPresent []string
}

// ResolveRepoWithConfig возвращает абсолютный корень репозитория с agent-prompt-kit.config.json:
// либо startDir, если там есть конфиг, либо первый родительский каталог из FindRepoRoot.
func ResolveRepoWithConfig(startDir string) (string, error) {
	abs, err := filepath.Abs(startDir)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(ConfigPath(abs)); err == nil {
		return abs, nil
	}
	if r, ok := FindRepoRoot(abs); ok {
		return r, nil
	}
	return "", fmt.Errorf("не найден agent-prompt-kit.config.json (от %s вверх по каталогам)", abs)
}

// resolveAgentDirAbs нормализует рабочую зону агента и проверяет, что она не выходит за пределы repoRoot.
func resolveAgentDirAbs(repoRoot, agentWorkDir string) (string, error) {
	repoAbs, err := filepath.Abs(repoRoot)
	if err != nil {
		return "", err
	}
	raw := strings.TrimSpace(agentWorkDir)
	raw = strings.TrimRight(raw, `/\`)
	if raw == "" {
		return "", fmt.Errorf("пустое agent_work_dir")
	}
	var agentAbs string
	if filepath.IsAbs(filepath.FromSlash(raw)) {
		agentAbs = filepath.Clean(filepath.FromSlash(raw))
	} else {
		agentAbs = filepath.Join(repoAbs, filepath.FromSlash(raw))
		agentAbs = filepath.Clean(agentAbs)
	}
	rel, err := filepath.Rel(repoAbs, agentAbs)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("agent_work_dir вне корня проекта: %q", agentWorkDir)
	}
	return agentAbs, nil
}

// packagesDirIsEmpty возвращает true, если path существует, это каталог и в нём нет записей.
func packagesDirIsEmpty(path string) (bool, error) {
	st, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if !st.IsDir() {
		return false, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return false, err
	}
	return len(entries) == 0, nil
}

// CleanGenerated удаляет артефакты, которые создаёт ralph / Generate.
// Каталог {agent_work_dir}/packages/ не трогается, если он не пустой (PRD, tasks и т.д.).
//
// Удаляется: stack-profile.md, wizard-context.md, каталог generated-prompts/, legacy bundled-promts-kit/;
// в .cursor/rules/: agent-kit-session-router.mdc (устаревший, после старых init), agent-kit-workspace.mdc, agent-kit-stack-*.mdc, fetched-remote-rules.mdc;
// agent-prompt-kit.config.json; если {agent_work_dir}/packages/ существует и пуст — весь {agent_work_dir}.
func CleanGenerated(repoRoot string) (*CleanGeneratedResult, error) {
	repoAbs, err := filepath.Abs(repoRoot)
	if err != nil {
		return nil, err
	}
	cfgPath := ConfigPath(repoAbs)
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("конфиг: %w", err)
	}
	agentAbs, err := resolveAgentDirAbs(repoAbs, cfg.AgentWorkDir)
	if err != nil {
		return nil, err
	}

	out := &CleanGeneratedResult{RepoRoot: repoAbs, AgentDir: agentAbs}

	tryRemove := func(p string) error {
		st, err := os.Stat(p)
		if err != nil {
			if os.IsNotExist(err) {
				out.NotPresent = append(out.NotPresent, p)
				return nil
			}
			return fmt.Errorf("%s: %w", p, err)
		}
		if st.IsDir() {
			if err := os.RemoveAll(p); err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
		} else {
			if err := os.Remove(p); err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
		}
		out.Removed = append(out.Removed, p)
		return nil
	}

	entries := []string{
		filepath.Join(agentAbs, "stack-profile.md"),
		filepath.Join(agentAbs, "wizard-context.md"),
		filepath.Join(agentAbs, "generated-prompts"),
		filepath.Join(agentAbs, bundledKitDirName),
	}
	for _, p := range entries {
		if err := tryRemove(p); err != nil {
			return nil, err
		}
	}

	rulesDir := filepath.Join(repoAbs, ".cursor", "rules")
	for _, p := range []string{
		filepath.Join(rulesDir, "agent-kit-session-router.mdc"),
		filepath.Join(rulesDir, "agent-kit-workspace.mdc"),
		filepath.Join(rulesDir, "fetched-remote-rules.mdc"),
	} {
		if err := tryRemove(p); err != nil {
			return nil, err
		}
	}

	matches, err := filepath.Glob(filepath.Join(rulesDir, "agent-kit-stack-*.mdc"))
	if err != nil {
		return nil, fmt.Errorf("glob agent-kit-stack-*.mdc: %w", err)
	}
	for _, p := range matches {
		if err := tryRemove(p); err != nil {
			return nil, err
		}
	}

	if err := tryRemove(cfgPath); err != nil {
		return nil, err
	}

	pkgDir := filepath.Join(agentAbs, "packages")
	emptyPackages, err := packagesDirIsEmpty(pkgDir)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", pkgDir, err)
	}
	if emptyPackages {
		if err := tryRemove(agentAbs); err != nil {
			return nil, err
		}
	}

	return out, nil
}
