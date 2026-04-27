package agentkit

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const generatedBanner = "<!-- Сгенерировано из agent-prompt-kit (источник: prompts/*.template.md в kit); не редактировать вручную — перезапустите init-from-config.md -->\n"

const stackProfileBanner = "<!-- Копия профиля стека из kit; обновляется при init-from-config или ralph -->\n"

const sessionRouterPromptFile = "00-session-router.md"

const legacySessionRouterRule = "agent-kit-session-router.mdc"

// GenerateOptions дополняет генерацию.
type GenerateOptions struct {
	IncludeResearch bool
	// KitHint для вывода в CLI (путь к внешнему -kit или "embedded"); на подстановки в файлах не влияет.
	KitHint string
}

// GenerateResult кратко описывает результат генерации для UI.
type GenerateResult struct {
	GeneratedPromptPaths []string
	CursorRulePaths      []string
	StackRuleSkipped     string
	Agent                string
	PackageSlug          string
	StackID              string
	PackageRoot          string
	ProfilePath          string // относительный путь в репо, для логов
	KitHint              string
}

func promptFileNames(includeResearch bool) []string {
	names := []string{
		"01-create-prd.md",
		"02-prd-to-tasks.md",
		"03-execute-single-task.md",
	}
	if includeResearch {
		names = append(names, "04-research-rules.md")
	}
	return names
}

// Generate выполняет подстановки и записывает файлы по сценарию init-from-config.md.
func Generate(repoRoot string, kit fs.FS, cfg *Config, packageSlug string, opts GenerateOptions) (*GenerateResult, error) {
	if cfg == nil {
		return nil, fmt.Errorf("конфиг не задан")
	}
	meta, ok := cfg.Packages[packageSlug]
	if !ok {
		keys := make([]string, 0, len(cfg.Packages))
		for k := range cfg.Packages {
			keys = append(keys, k)
		}
		return nil, fmt.Errorf("пакет %q не найден в packages; допустимые: %s", packageSlug, strings.Join(keys, ", "))
	}
	if meta.StackID == "" {
		return nil, fmt.Errorf("у пакета %q пустой stack_id", packageSlug)
	}

	agent := strings.TrimRight(strings.TrimSpace(cfg.AgentWorkDir), `/\`)
	packageRoot := SlashPath(agent + "/packages/" + packageSlug)
	stackProfilePath := SlashPath(agent + "/stack-profile.md")
	profileRel := stackProfilePath

	res := &GenerateResult{
		Agent:                agent,
		PackageSlug:          packageSlug,
		StackID:              meta.StackID,
		PackageRoot:          packageRoot,
		ProfilePath:          profileRel,
		KitHint:              opts.KitHint,
		GeneratedPromptPaths: make([]string, 0, 8),
		CursorRulePaths:      make([]string, 0, 3),
	}

	agentDir := filepath.Join(repoRoot, filepath.FromSlash(agent))
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		return nil, fmt.Errorf("рабочая зона: %w", err)
	}

	packageDir := filepath.Join(agentDir, "packages", packageSlug)
	if err := os.MkdirAll(packageDir, 0o755); err != nil {
		return nil, fmt.Errorf("каталог пакета %s: %w", packageDir, err)
	}

	if err := writeStackProfile(repoRoot, kit, agent); err != nil {
		return nil, err
	}

	promptsDir := filepath.Join(agentDir, "generated-prompts")
	if err := os.MkdirAll(promptsDir, 0o755); err != nil {
		return nil, fmt.Errorf("создание %s: %w", promptsDir, err)
	}

	srDst, err := writeSessionRouterPrompt(promptsDir, kit, agent, packageSlug, meta.StackID, packageRoot, stackProfilePath)
	if err != nil {
		return nil, err
	}
	res.GeneratedPromptPaths = append(res.GeneratedPromptPaths, srDst)

	for _, name := range promptFileNames(opts.IncludeResearch) {
		raw, err := readKitPromptTemplate(kit, name)
		if err != nil {
			return nil, err
		}
		out := substitutePrompts(string(raw), agent, packageSlug, meta.StackID, packageRoot, stackProfilePath)
		dst := filepath.Join(promptsDir, name)
		if err := os.WriteFile(dst, []byte(generatedBanner+out), 0o644); err != nil {
			return nil, fmt.Errorf("запись %s: %w", dst, err)
		}
		res.GeneratedPromptPaths = append(res.GeneratedPromptPaths, dst)
	}

	rulesDir := filepath.Join(repoRoot, ".cursor", "rules")
	if err := os.MkdirAll(rulesDir, 0o755); err != nil {
		return nil, fmt.Errorf("создание %s: %w", rulesDir, err)
	}
	legacyRouter := filepath.Join(rulesDir, legacySessionRouterRule)
	if err := os.Remove(legacyRouter); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("удаление устаревшего %s: %w", legacyRouter, err)
	}

	wsRel := kitPathWorkspaceTemplate()
	wsRaw, err := fs.ReadFile(kit, wsRel)
	if err != nil {
		return nil, fmt.Errorf("чтение workspace-шаблона: %w", err)
	}
	wsOut := substituteWorkspace(string(wsRaw), profileRel, agent, packageSlug, meta.StackID, packageRoot)
	wsDst := filepath.Join(rulesDir, "agent-kit-workspace.mdc")
	if err := os.WriteFile(wsDst, []byte(wsOut), 0o644); err != nil {
		return nil, fmt.Errorf("запись %s: %w", wsDst, err)
	}
	res.CursorRulePaths = append(res.CursorRulePaths, wsDst)

	stackRel := kitPathStackRule(meta.StackID)
	if _, err := fs.Stat(kit, stackRel); err != nil {
		if errors.Is(err, fs.ErrNotExist) || os.IsNotExist(err) {
			res.StackRuleSkipped = fmt.Sprintf("нет шаблона стека в kit: %s", stackRel)
		} else {
			return nil, fmt.Errorf("проверка правила стека: %w", err)
		}
	} else {
		stackRaw, err := fs.ReadFile(kit, stackRel)
		if err != nil {
			return nil, fmt.Errorf("чтение %s: %w", stackRel, err)
		}
		stackDst := filepath.Join(rulesDir, "agent-kit-stack-"+meta.StackID+".mdc")
		if err := os.WriteFile(stackDst, stackRaw, 0o644); err != nil {
			return nil, fmt.Errorf("запись %s: %w", stackDst, err)
		}
		res.CursorRulePaths = append(res.CursorRulePaths, stackDst)
	}

	return res, nil
}

// readKitPromptTemplate читает шаблон промпта: сначала prompts/<name>.template.<ext>,
// при отсутствии — legacy prompts/<name> (совместимость со старыми внешними kit).
func readKitPromptTemplate(kit fs.FS, outputFileName string) ([]byte, error) {
	modern := kitPathPrompt(kitPromptTemplateFileName(outputFileName))
	raw, err := fs.ReadFile(kit, modern)
	if err == nil {
		return raw, nil
	}
	if !errors.Is(err, fs.ErrNotExist) && !os.IsNotExist(err) {
		return nil, fmt.Errorf("чтение %s: %w", modern, err)
	}
	legacy := kitPathPrompt(outputFileName)
	raw, err = fs.ReadFile(kit, legacy)
	if err != nil {
		return nil, fmt.Errorf("чтение %s (нет и legacy %s): %w", modern, legacy, err)
	}
	return raw, nil
}

func writeSessionRouterPrompt(promptsDir string, kit fs.FS, agent, slug, stackID, packageRoot, stackProfilePath string) (string, error) {
	raw, err := readKitPromptTemplate(kit, "00-session-router.md")
	if err != nil {
		return "", err
	}
	body := substitutePrompts(string(raw), agent, slug, stackID, packageRoot, stackProfilePath)
	dst := filepath.Join(promptsDir, sessionRouterPromptFile)
	if err := os.WriteFile(dst, []byte(generatedBanner+body), 0o644); err != nil {
		return "", fmt.Errorf("запись %s: %w", dst, err)
	}
	return dst, nil
}

func writeStackProfile(repoRoot string, kit fs.FS, agent string) error {
	const rel = "default-stack-profile.md"
	raw, err := fs.ReadFile(kit, rel)
	if err != nil {
		return fmt.Errorf("чтение %s: %w", rel, err)
	}
	dst := filepath.Join(repoRoot, filepath.FromSlash(agent), "stack-profile.md")
	return os.WriteFile(dst, []byte(stackProfileBanner+string(raw)), 0o644)
}

func substitutePrompts(s, agent, slug, stackID, packageRoot, stackProfilePath string) string {
	s = strings.ReplaceAll(s, "{{PACKAGE_ROOT}}", packageRoot)
	s = strings.ReplaceAll(s, "{{AGENT_WORK_DIR}}", agent)
	s = strings.ReplaceAll(s, "{{PACKAGE_SLUG}}", slug)
	s = strings.ReplaceAll(s, "{{STACK_ID}}", stackID)
	s = strings.ReplaceAll(s, "{{STACK_PROFILE_PATH}}", stackProfilePath)
	return s
}

func substituteWorkspace(s, profilePath, agent, slug, stackID, packageRoot string) string {
	s = strings.ReplaceAll(s, "{{PROFILE_PATH}}", profilePath)
	s = strings.ReplaceAll(s, "{{AGENT}}", agent)
	s = strings.ReplaceAll(s, "{{PACKAGE_SLUG}}", slug)
	s = strings.ReplaceAll(s, "{{STACK_ID}}", stackID)
	s = strings.ReplaceAll(s, "{{PACKAGE_ROOT}}", packageRoot)
	return s
}

func kitRootForTemplates(repoRoot, kitRoot string) string {
	repoAbs, err1 := filepath.Abs(repoRoot)
	kitAbs, err2 := filepath.Abs(kitRoot)
	if err1 != nil || err2 != nil {
		return SlashPath(kitRoot)
	}
	rel, err := filepath.Rel(repoAbs, kitAbs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return SlashPath(kitAbs)
	}
	return SlashPath(rel)
}
