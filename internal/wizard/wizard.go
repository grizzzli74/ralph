package wizard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"

	"github.com/grizzzli/ralph/internal/agentkit"
	"github.com/grizzzli/ralph/internal/kitembed"
)

// Answers — результат опроса перед генерацией.
type Answers struct {
	ProjectRoot           string
	ProjectTitle          string
	ProjectDesc           string
	DomainSoftware        bool
	StackPick             string
	StackCustom           string
	AgentWorkDir          string
	PackageSlug           string
	IncludeResearch       bool
	RulesURL              string
	GitignoreAgentWorkDir bool // добавить всю папку рабочей зоны (напр. .agent-work/) в .gitignore
}

// RunDefaults не задаёт вопросы: generic, app, .agent-work, без research и URL.
// Пустой projectRoot — корень целевого проекта как у мастера: текущая рабочая директория.
func RunDefaults(projectRoot, kitFlag string) error {
	root := strings.TrimSpace(projectRoot)
	if root == "" {
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		root = wd
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	a := Answers{
		ProjectRoot:           abs,
		ProjectTitle:          "Проект",
		ProjectDesc:           "",
		DomainSoftware:        false,
		StackPick:             "generic",
		AgentWorkDir:          ".agent-work",
		PackageSlug:           "app",
		IncludeResearch:       false,
		RulesURL:              "",
		GitignoreAgentWorkDir: true,
	}
	return runGenerate(a, kitFlag)
}

// Run задаёт вопросы в терминале и генерирует артефакты в каталоге проекта.
func Run(projectRoot, kitFlag string) error {
	root := strings.TrimSpace(projectRoot)
	if root == "" {
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		root = wd
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	var a Answers
	a.ProjectRoot = abs
	a.AgentWorkDir = ".agent-work"
	a.PackageSlug = "app"
	a.DomainSoftware = true
	a.StackPick = "golang"
	a.IncludeResearch = false
	a.GitignoreAgentWorkDir = true

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewNote().Title("Ralph").Description(
				"Ответьте на вопросы: это шаг init — конфиг, контекст для агента и готовые промпты в рабочей зоне. Kit в проекте не нужен — набор встроен в программу. Дальше в Cursor тот же логический порядок, что в документации agent-prompt-kit: после init — 00-session-router → 01 (PRD) → 02 (задачи) → 03 (одна задача); опционально 04. Полные пути @… не дублируем здесь — см. корневой README репозитория ralph (раздел «Единый маршрут») и doc/agent-prompt-kit.md. Прервать без записи файлов init можно до конца мастера (например Ctrl+C на этом экране) — см. раздел «UX консольного мастера ralph» в doc/agent-prompt-kit.md.",
			),
			huh.NewInput().Title("Корень проекта").Description("Куда писать конфиг, .cursor/rules и рабочую зону агента").
				Value(&a.ProjectRoot).Validate(func(s string) error {
				s = strings.TrimSpace(s)
				if s == "" {
					return fmt.Errorf("укажите путь")
				}
				st, err := os.Stat(s)
				if err != nil || !st.IsDir() {
					return fmt.Errorf("нужен существующий каталог")
				}
				return nil
			}),
			huh.NewInput().Title("Короткое название / тема").Value(&a.ProjectTitle).
				Placeholder("например: биллинг для фриланса"),
			huh.NewText().Title("Описание и пожелания (необязательно)").Value(&a.ProjectDesc).
				Lines(6).
				Placeholder("что за продукт, ограничения, аудитория…").
				Description("Новая строка: Shift+Enter (в поддерживающих терминалах), Alt+Enter или Ctrl+J; Enter — дальше по мастеру."),
		),
		huh.NewGroup(
			huh.NewConfirm().Title("Проект в основном про разработку ПО?").
				Description("Если нет — возьмём универсальный профиль без привязки к языку/фреймворку.").
				Value(&a.DomainSoftware).Affirmative("Да").Negative("Нет"),
		),
		huh.NewGroup(
			huh.NewSelect[string]().Title("Правила Cursor для стека").Description("Только если ответили «да» на разработку ПО: stack_id выбирает agent-kit-stack-<id>.mdc; stack-profile.md в проекте один универсальный").
				Options(
					huh.NewOption("Go", "golang"),
					huh.NewOption("Laravel", "laravel"),
					huh.NewOption("Vue", "vue"),
					huh.NewOption("Flutter", "flutter"),
					huh.NewOption("Универсально / не только код", "generic"),
					huh.NewOption("Другой stack_id (вручную)", "other"),
				).
				Value(&a.StackPick),
		).WithHideFunc(func() bool { return !a.DomainSoftware }),
		huh.NewGroup(
			huh.NewInput().Title("Свой stack_id").Description("Латиница, цифры, _ и -; иначе будет generic").
				Value(&a.StackCustom).Placeholder("например rails"),
		).WithHideFunc(func() bool { return !a.DomainSoftware || a.StackPick != "other" }),
		huh.NewGroup(
			huh.NewInput().Title("Рабочая зона агента (каталог)").Value(&a.AgentWorkDir).
				Description("Обычно в .gitignore, например .agent-work"),
			huh.NewInput().Title("Slug пакета по умолчанию").Value(&a.PackageSlug).
				Placeholder("app"),
		),
		huh.NewGroup(
			huh.NewConfirm().Title("Добавить рабочую зону агента в .gitignore?").
				Description("Промпты — в «рабочая зона/generated-prompts/»; в git игнорируется вся папка рабочей зоны (промпты, packages, stack-profile, wizard-context и т.д.). Файл .gitignore создаётся при необходимости.").
				Value(&a.GitignoreAgentWorkDir).Affirmative("Да").Negative("Нет"),
		),
		huh.NewGroup(
			huh.NewConfirm().Title("Добавить промпт «поиск rules в интернете»?").
				Description("Генерируется 04-research-rules.md: агент сам ищет публичные рекомендации, когда вы его запустите.").
				Value(&a.IncludeResearch).Affirmative("Да").Negative("Нет"),
			huh.NewInput().Title("Загрузить правила по HTTPS URL (необязательно)").Value(&a.RulesURL).
				Description("Сырой текст или markdown сохранится в .cursor/rules/fetched-remote-rules.mdc"),
		),
	).WithKeyMap(formKeyMap()).WithProgramOptions(
		tea.WithOutput(os.Stderr),
		tea.WithReportFocus(),
		tea.WithFilter(shiftEnterKeyFilter),
	)

	if err := form.Run(); err != nil {
		return err
	}
	a.ProjectRoot = strings.TrimSpace(a.ProjectRoot)
	if abs, err := filepath.Abs(a.ProjectRoot); err == nil {
		a.ProjectRoot = abs
	}
	return runGenerate(a, kitFlag)
}

func runGenerate(a Answers, kitFlag string) error {
	stackID := "generic"
	if a.DomainSoftware {
		if a.StackPick == "other" {
			stackID = agentkit.SanitizeStackID(a.StackCustom)
		} else {
			stackID = a.StackPick
		}
	}
	slug := strings.TrimSpace(a.PackageSlug)
	if slug == "" {
		slug = "app"
	}
	agent := strings.TrimSpace(a.AgentWorkDir)
	if agent == "" {
		agent = ".agent-work"
	}

	cfg := &agentkit.Config{
		Version:        1,
		AgentWorkDir:   agent,
		DefaultPackage: slug,
		Packages: map[string]agentkit.ConfigPackageMeta{
			slug: {StackID: stackID},
		},
	}
	cfgPath := agentkit.ConfigPath(a.ProjectRoot)
	if err := agentkit.SaveConfig(cfgPath, cfg); err != nil {
		return fmt.Errorf("конфиг: %w", err)
	}
	if err := writeWizardContext(a.ProjectRoot, agent, a); err != nil {
		return err
	}

	promptsDir := filepath.Join(a.ProjectRoot, filepath.FromSlash(agent), "generated-prompts")
	if err := os.MkdirAll(promptsDir, 0o755); err != nil {
		return fmt.Errorf("каталог промптов: %w", err)
	}

	if strings.TrimSpace(a.RulesURL) != "" {
		p, err := agentkit.FetchRulesFromURL(a.ProjectRoot, a.RulesURL)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Предупреждение: не удалось загрузить rules по URL: %v\n", err)
		} else if p != "" {
			fmt.Fprintf(os.Stderr, "Сохранено: %s\n", p)
		}
	}

	kitFS, kitHint, err := agentkit.PrepareKit(a.ProjectRoot, agent, strings.TrimSpace(kitFlag), kitembed.Embedded)
	if err != nil {
		return err
	}
	res, err := agentkit.Generate(a.ProjectRoot, kitFS, cfg, slug, agentkit.GenerateOptions{
		KitHint:         kitHint,
		IncludeResearch: a.IncludeResearch,
	})
	if err != nil {
		return err
	}

	var gitignoreLine string
	if a.GitignoreAgentWorkDir {
		changed, err := agentkit.EnsureGitignoreAgentWorkDir(a.ProjectRoot, agent)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Предупреждение: .gitignore: %v\n", err)
		} else {
			gitignoreLine = agentkit.GitignoreEntryForAgentWorkDir(agent)
			if changed {
				gitignoreLine = "добавлено " + gitignoreLine
			} else {
				gitignoreLine = "без изменений (правило уже есть): " + gitignoreLine
			}
		}
	}

	fmt.Println()
	fmt.Println("Готово.")
	if a.GitignoreAgentWorkDir && gitignoreLine != "" {
		fmt.Printf("  .gitignore:   %s\n", gitignoreLine)
	}
	fmt.Printf("  stack_id:     %s\n", res.StackID)
	fmt.Printf("  пакет:        %s\n", res.PackageSlug)
	fmt.Printf("  конфиг:       %s\n", cfgPath)
	fmt.Printf("  stack-profile:  %s\n", res.ProfilePath)
	if res.KitHint != "" {
		fmt.Printf("  источник kit: %s\n", res.KitHint)
	}
	fmt.Printf("  каталог промптов: %s\n", promptsDir)
	fmt.Println("  промпты:")
	for _, p := range res.GeneratedPromptPaths {
		fmt.Printf("    - %s\n", p)
	}
	fmt.Println("  Cursor rules:")
	for _, p := range res.CursorRulePaths {
		fmt.Printf("    - %s\n", p)
	}
	if res.StackRuleSkipped != "" {
		fmt.Printf("  заметка: %s\n", res.StackRuleSkipped)
	}
	return nil
}

// wizardContextBlockquote оформляет многострочный текст как markdown-цитату:
// не ломает нумерацию списков и в превью читается отдельным блоком.
func wizardContextBlockquote(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			fmt.Fprintln(&b, ">")
			continue
		}
		fmt.Fprintf(&b, "> %s\n", line)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func writeWizardContext(repoRoot, agentDir string, a Answers) error {
	dir := filepath.Join(repoRoot, filepath.FromSlash(agentDir))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	p := filepath.Join(dir, "wizard-context.md")
	title := strings.TrimSpace(a.ProjectTitle)
	desc := strings.TrimSpace(a.ProjectDesc)

	var b strings.Builder
	fmt.Fprintf(&b, "# Контекст из ralph (CLI)\n\n")
	fmt.Fprintf(&b, "Создан при интерактивном запуске `ralph`. Можно дополнять вручную.\n\n")
	fmt.Fprintf(&b, "## Название / тема\n\n")
	if title == "" {
		fmt.Fprintf(&b, "_(не указано)_\n\n")
	} else {
		fmt.Fprintf(&b, "%s\n\n", title)
	}
	if desc != "" {
		fmt.Fprintf(&b, "## Описание и пожелания\n\n")
		fmt.Fprintf(&b, "%s\n\n", wizardContextBlockquote(desc))
	}
	fmt.Fprintf(&b, "## Параметры мастера\n\n")
	fmt.Fprintf(&b, "- **Корень проекта:** `%s`\n", repoRoot)
	fmt.Fprintf(&b, "- **В основном разработка ПО:** %v\n", a.DomainSoftware)
	if a.DomainSoftware {
		sp := a.StackPick
		if sp == "other" {
			sp = agentkit.SanitizeStackID(a.StackCustom)
		}
		fmt.Fprintf(&b, "- **stack_id (правила Cursor):** %s\n", sp)
	} else {
		fmt.Fprintf(&b, "- **stack_id (правила Cursor):** generic\n")
	}
	fmt.Fprintf(&b, "- **Промпт исследования rules (04):** %v\n", a.IncludeResearch)
	fmt.Fprintf(&b, "- **Добавить рабочую зону агента в .gitignore:** %v\n", a.GitignoreAgentWorkDir)
	fmt.Fprintf(&b, "\n---\n\n**Дальше** (тот же порядок, что в README ralph «Единый маршрут» и в `doc/agent-prompt-kit.md`): этот запуск завершил **init**. В Cursor по промптам из `%s/generated-prompts/`: **00** (фича/баг к плану) → **01** (PRD) → **02** (JSON задач) → **03** (одна задача); при генерации **04** — опционально research. Подробные пути `@…` — в README и `doc/agent-prompt-kit.md`, не здесь.\n", agentDir)
	return os.WriteFile(p, []byte(b.String()), 0o644)
}
