package agentkit

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const bundledKitDirName = "bundled-promts-kit"

// PrepareKit возвращает fs.FS корня kit и короткую подсказку для логов (путь к внешнему kit или "embedded").
// Встроенный kit не распаковывается на диск — чтение только из переданного embedded FS.
func PrepareKit(repoRoot, agentWorkDir, externalKitPath string, embedded fs.FS) (kitFS fs.FS, kitHint string, err error) {
	repoRoot, err = filepath.Abs(repoRoot)
	if err != nil {
		return nil, "", err
	}
	agent := strings.TrimRight(strings.TrimSpace(agentWorkDir), `/\`)
	ext := strings.TrimSpace(externalKitPath)
	if ext != "" {
		root, err := filepath.Abs(ext)
		if err != nil {
			return nil, "", err
		}
		if !ValidKitRoot(root) {
			return nil, "", fmt.Errorf("некорректный -kit: нужны prompts/00-session-router.template.md (или legacy 00-session-router.md) и default-stack-profile.md в %s", root)
		}
		root = filepath.Clean(root)
		return os.DirFS(root), kitRootForTemplates(repoRoot, root), nil
	}
	if embedded == nil {
		return nil, "", fmt.Errorf("встроенный kit недоступен")
	}
	// Удаляем старую распаковку из прежних версий CLI (promptgen / ralph), если была.
	legacy := filepath.Join(repoRoot, filepath.FromSlash(agent), bundledKitDirName)
	_ = os.RemoveAll(legacy)
	return embedded, "embedded", nil
}
