package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/grizzzli/ralph/internal/agentkit"
	"github.com/grizzzli/ralph/internal/wizard"
)

func printHelp() {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ralph — развёртывание agent-prompt-kit в проекте (мастер, промпты, правила Cursor).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Использование:")
	fmt.Fprintln(w, "  ralph\tинтерактивный мастер")
	fmt.Fprintln(w, "  ralph -d\tбыстрый init без вопросов (корень — текущая папка; опционально -p <dir>)")
	fmt.Fprintln(w, "  ralph -c\tудалить сгенерированное и agent-prompt-kit.config.json; всю рабочую зону — только если packages/ пуста")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "После init цепочка промптов в Cursor (00→01→02→03, опц. 04) — в README репозитория ralph, раздел «Единый маршрут», и в doc/agent-prompt-kit.md.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Флаги:")
	fmt.Fprintln(w, "  -p, -project path\tкорень проекта (по умолчанию — текущая директория)")
	fmt.Fprintln(w, "  -k, -kit path\tвнешний kit (prompts/, default-stack-profile.md, …); иначе встроенный")
	fmt.Fprintln(w, "  -d, -defaults\tбез мастера: generic, slug app, .agent-work; корень как у -p (по умолчанию текущая папка)")
	fmt.Fprintln(w, "  -c, -clean-generated\tудалить промпты, stack-profile, wizard-context, правила agent-kit-*, конфиг; всю рабочую зону целиком — если packages/ пуста")
	fmt.Fprintln(w, "  -C path\tустарело: то же, что -project")
	fmt.Fprintln(w, "  -h, -help\tэта справка")
	_ = w.Flush()
}

func main() {
	var (
		project        string
		kit            string
		defaults       bool
		cleanGenerated bool
		legacyC        string
		help           bool
	)

	fs := flag.NewFlagSet("ralph", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	const (
		projectUsage = "корень проекта: конфиг, .cursor/rules, рабочая зона агента"
		kitUsage     = "корень kit на диске (prompts/, default-stack-profile.md, cursor-rules-by-stack/); пусто — встроенный kit"
		defUsage     = "без мастера: generic, slug app, .agent-work; корень проекта как у -project (по умолчанию .)"
		cleanUsage   = "удалить сгенерированные артефакты и agent-prompt-kit.config.json; всю рабочую зону целиком — если packages/ существует и пуст"
	)

	fs.StringVar(&project, "project", "", projectUsage)
	fs.StringVar(&project, "p", "", projectUsage+" (сокращение)")
	fs.StringVar(&kit, "kit", "", kitUsage)
	fs.StringVar(&kit, "k", "", kitUsage+" (сокращение)")
	fs.BoolVar(&defaults, "defaults", false, defUsage)
	fs.BoolVar(&defaults, "d", false, defUsage+" (сокращение)")
	fs.BoolVar(&cleanGenerated, "clean-generated", false, cleanUsage)
	fs.BoolVar(&cleanGenerated, "c", false, cleanUsage+" (сокращение)")
	fs.StringVar(&legacyC, "C", "", "устарело: то же, что -project")
	fs.BoolVar(&help, "help", false, "показать справку и выйти")
	fs.BoolVar(&help, "h", false, "показать справку и выйти (сокращение)")

	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "ralph: %v\n", err)
		fmt.Fprintln(os.Stderr, "Справка: ralph -h")
		os.Exit(2)
	}
	if help {
		printHelp()
		return
	}

	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	root := project
	if root == "" && legacyC != "" {
		root = legacyC
	}
	if root == "" {
		root = wd
	}

	if cleanGenerated {
		repoRoot, err := agentkit.ResolveRepoWithConfig(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := agentkit.CleanGenerated(repoRoot)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("Очистка: сгенерированные файлы и конфиг; рабочая зона удалена только при пустой packages/.")
		fmt.Printf("  корень проекта: %s\n", res.RepoRoot)
		fmt.Printf("  рабочая зона:   %s\n", res.AgentDir)
		if len(res.Removed) > 0 {
			fmt.Println("  удалено:")
			for _, p := range res.Removed {
				fmt.Printf("    - %s\n", p)
			}
		} else {
			fmt.Println("  удалено: (ничего не найдено)")
		}
		return
	}

	var runErr error
	if defaults {
		runErr = wizard.RunDefaults(root, kit)
	} else {
		runErr = wizard.Run(root, kit)
	}
	if runErr != nil {
		msg := runErr.Error()
		fmt.Fprintln(os.Stderr, msg)
		if strings.Contains(msg, "-defaults") || strings.Contains(msg, "-project") || strings.Contains(msg, "(-d)") {
			fmt.Fprintln(os.Stderr, "Подсказка: ralph -h")
		}
		os.Exit(1)
	}
}
