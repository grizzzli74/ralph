# ralph: модуль, репозиторий и детали

Модуль Go: **`github.com/grizzzli/ralph`**. После публикации на GitHub: `git clone https://github.com/grizzzli/ralph.git` (при другом пользователе или имени репозитория поправьте путь в `go.mod` и импортах).

CLI **`ralph`** (название в честь [Ральфа Виггама](https://simpsons.fandom.com/wiki/Ralph_Wiggum) из «Симпсонов») разворачивает **agent-prompt-kit** в целевом проекте: интерактивный мастер, конфиг `agent-prompt-kit.config.json`, промпты PRD → задачи → одна задача, правила Cursor по **`stack_id`** и универсальный **`stack-profile.md`** в рабочей зоне. Шаблоны встроены в бинарник; отдельная копия kit в проекте не обязательна.

Раньше CLI и каталог назывались **`promptgen`** / `cmd/promptgen`, модуль — **`promts-starter-kit`**; поведение и флаги те же.

Справка по CLI: **`ralph -h`** (или `-help`). Сокращения: **`-p`** = `-project`, **`-k`** = `-kit`, **`-d`** = `-defaults`, **`-c`** = `-clean-generated`.

## Что создаётся в целевом проекте

| Путь | Назначение |
|------|------------|
| `agent-prompt-kit.config.json` | Версия схемы, `agent_work_dir`, пакеты и `stack_id`. |
| `{agent_work_dir}/generated-prompts/*.md` | Готовые промпты без плейсхолдеров `{{…}}`. |
| `{agent_work_dir}/stack-profile.md` | Копия **`kit/default-stack-profile.md`** (универсальный текст, без каталога `profiles/`). |
| `{agent_work_dir}/wizard-context.md` | Краткий контекст из мастера (при интерактивном запуске). |
| `{agent_work_dir}/generated-prompts/00-session-router.md` | Промпт маршрутизации фичи/бага к PRD и бэклогу (`tasks-*.json`, при переходном режиме — `tasks.json`; раньше лежал в `.cursor/rules/agent-kit-session-router.mdc`; при **ralph** / init старый файл правила удаляется). |
| `.cursor/rules/agent-kit-workspace.mdc` | Workspace-правило с подставленными путями. |
| `.cursor/rules/agent-kit-stack-<stack_id>.mdc` | Правило стека, если есть шаблон в kit. |

Опционально: при указании HTTPS URL в мастере — `.cursor/rules/fetched-remote-rules.mdc`; при согласии — правка `.gitignore` для игнорирования всей рабочей зоны агента.

### Очистка сгенерированного (`-clean-generated` / `-c`)

Флаг **`ralph -clean-generated`** или **`ralph -c`** (корень проекта — как у `-project`/`-p`, конфиг ищется вверх по каталогам) удаляет перечисленные выше генерируемые файлы и каталог `generated-prompts/`, правила **`agent-kit-*.mdc`**, опционально **`fetched-remote-rules.mdc`**, а также **`agent-prompt-kit.config.json`**. Каталог **`{agent_work_dir}/packages/`** не удаляется, если в нём есть записи (PRD, задачи и т.д.); если **`packages/`** существует и **пуст** — удаляется вся **`{agent_work_dir}`**. После очистки снова запустите мастер или **`ralph -defaults`** / **`ralph -d`**, чтобы заново создать конфиг и артефакты.

## Конфигурация

Формат описан в **`internal/kitembed/kit/config/agent-prompt-kit.schema.json`**. Пример: **`internal/kitembed/kit/config/agent-prompt-kit.config.example.json`**.

Основные поля:

- **`version`** — сейчас только `1`.
- **`agent_work_dir`** — каталог рабочей зоны (часто `.agent-work`, рекомендуется в `.gitignore`).
- **`default_package`** — slug по умолчанию.
- **`packages`** — для каждого slug задаётся **`stack_id`** (`golang`, `laravel`, `vue`, `flutter`, `generic`, …).

## Структура репозитория

```text
cmd/ralph/              # точка входа, разбор флагов
internal/wizard/        # интерактивный опрос (charmbracelet/huh) и вызов генерации
internal/agentkit/      # конфиг, генерация файлов, пути, .gitignore, загрузка rules по URL
internal/kitembed/      # встраивание шаблонов (embed) + каталог kit
  embed.go              # go:embed → fs.Sub("kit")
  kit/                  # prompts, default-stack-profile.md, cursor-rules-by-stack, config, …
```

Логика чтения шаблонов и путей внутри kit сосредоточена в **`internal/agentkit/kitlayout.go`** и **`internal/agentkit/generate.go`**.

## Встроенный kit и внешний `-kit`

- По умолчанию используется **`internal/kitembed.Embedded`**: содержимое `internal/kitembed/kit/` собирается в бинарник.
- **`-kit /path/to/root`** — для своего форка или отладки; корень должен содержать `prompts/00-session-router.template.md` или legacy `prompts/00-session-router.md` (проверка **`agentkit.ValidKitRoot`**).
- Поиск корня kit при обходе вверх по дереву: **`agentkit.FindKitRoot`** (в т.ч. `internal/kitembed/kit` в этом репозитории и устаревший путь `promts-universal-kit` для совместимости).

## Сценарии промптов и документация набора

Подробно про PRD, монорепо, **категории задач** в бэклоге (`tasks-*.json` / переходный `tasks.json`), `init-from-config` и порядок файлов — в **[agent-prompt-kit.md](agent-prompt-kit.md)**.

## Сборка под Linux, macOS, Windows

Для пользователей CLI достаточно бинарника из Releases или `go install` (см. корневой [README.md](../README.md)). Ниже — варианты для разработчиков, клонирующих репозиторий.

**Один бинарник под текущую ОС** (из корня клона):

```bash
go build -o ralph ./cmd/ralph
```

**Кросс-сборка в `dist/`** — **`Makefile`**: `make dist` — бинарники `ralph-linux-{amd64,arm64}`, `ralph-darwin-{amd64,arm64}`, `ralph-windows-amd64.exe`, без CGO (`CGO_ENABLED=0`), флаги `-trimpath` и `-s -w`. Также: `make build` (текущая ОС → `./ralph`), `make test`, `make clean`.

**GitHub Actions**:

- [`.github/workflows/build.yml`](../.github/workflows/build.yml) — на push и pull request в ветки `main` и `master` (и вручную **Run workflow**): тесты, затем матричная сборка; артефакты по одному на пару GOOS/GOARCH.
- [`.github/workflows/release.yml`](../.github/workflows/release.yml) — при push тега `v*`: тесты, сборка всех платформ, публикация **GitHub Release** с бинарниками (см. **[doc/github.md](github.md)**).

## Тесты

```bash
go test ./...
```

Или `make test`.
