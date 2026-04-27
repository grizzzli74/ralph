package agentkit

import (
	"os"
	"path/filepath"
	"strings"
)

const gitignoreMarkerLine = "# ralph: рабочая зона агента (не коммитить)"

// GitignoreEntryForAgentWorkDir возвращает строку для .gitignore — вся папка agent (промпты, packages, профиль и т.д.).
func GitignoreEntryForAgentWorkDir(agentWorkDir string) string {
	a := strings.TrimRight(strings.TrimSpace(agentWorkDir), `/\`)
	if a == "" || a == "." {
		a = ".agent-work"
	}
	rel := filepath.ToSlash(filepath.Clean(a))
	if rel == "." {
		rel = ".agent-work"
	}
	return "/" + rel + "/"
}

// EnsureGitignoreAgentWorkDir создаёт или дописывает .gitignore в корне repoRoot.
// Возвращает changed=true, если файл появился или были добавлены строки.
func EnsureGitignoreAgentWorkDir(repoRoot, agentWorkDir string) (changed bool, err error) {
	entry := GitignoreEntryForAgentWorkDir(agentWorkDir)
	gitPath := filepath.Join(repoRoot, ".gitignore")
	raw, err := os.ReadFile(gitPath)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	body := string(raw)
	if gitignoreHasEntryLine(body, entry) || gitignoreCoversAgentDir(body, agentWorkDir) {
		return false, nil
	}

	var b strings.Builder
	b.WriteString(body)
	if len(body) > 0 && !strings.HasSuffix(body, "\n") {
		b.WriteByte('\n')
	}
	if len(body) > 0 {
		b.WriteByte('\n')
	}
	b.WriteString(gitignoreMarkerLine)
	b.WriteByte('\n')
	b.WriteString(entry)
	b.WriteByte('\n')

	if err := os.WriteFile(gitPath, []byte(b.String()), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

func gitignoreCoversAgentDir(body, agentWorkDir string) bool {
	entry := GitignoreEntryForAgentWorkDir(agentWorkDir)
	key := normGitignorePath(entry)
	for _, ln := range strings.Split(body, "\n") {
		s := strings.TrimSpace(ln)
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		if normGitignorePath(s) == key {
			return true
		}
	}
	return false
}

func normGitignorePath(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "/")
	return strings.TrimPrefix(s, "/")
}

func gitignoreHasEntryLine(body, entry string) bool {
	want := strings.TrimSpace(entry)
	alt := strings.TrimSuffix(want, "/")
	for _, ln := range strings.Split(body, "\n") {
		s := strings.TrimSpace(ln)
		if s == want || s == alt || s == strings.TrimPrefix(want, "/") {
			return true
		}
	}
	return false
}
