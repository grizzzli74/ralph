package wizard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWizardContextBlockquote(t *testing.T) {
	t.Parallel()
	got := wizardContextBlockquote("a\n\nb")
	want := "> a\n>\n> b"
	if got != want {
		t.Fatalf("blockquote: want %q, got %q", want, got)
	}
}

func TestWriteWizardContextIncludesDescription(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	agent := ".agent-work"
	a := Answers{
		ProjectRoot:           dir,
		ProjectTitle:          "Тестовый проект",
		ProjectDesc:           "Описание для агента: аудитория B2B.",
		DomainSoftware:        true,
		StackPick:             "golang",
		AgentWorkDir:          agent,
		PackageSlug:           "app",
		IncludeResearch:       false,
		GitignoreAgentWorkDir: true,
	}
	if err := writeWizardContext(dir, agent, a); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, agent, "wizard-context.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if !strings.Contains(s, "## Описание и пожелания") || !strings.Contains(s, "> "+a.ProjectDesc) {
		t.Fatalf("ожидалось секция «Описание» с цитатой и текстом пользователя, получено:\n%s", s)
	}
	if !strings.Contains(s, "## Параметры мастера") {
		t.Fatalf("ожидалась секция параметров, получено:\n%s", s)
	}
	if !strings.Contains(s, "00") || !strings.Contains(s, "01") || !strings.Contains(s, "Единый маршрут") {
		t.Fatalf("ожидалось упоминание шагов 00/01 и отсылки к README (единый маршрут), получено:\n%s", s)
	}
}
