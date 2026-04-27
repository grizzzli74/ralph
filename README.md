<div align="center">

# ralph

**CLI для развёртывания [agent-prompt-kit](doc/agent-prompt-kit.md) в репозитории** — мастер в терминале, конфиг, промпты и правила Cursor без ручного копирования шаблонов.

[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue?style=flat)](LICENSE)
[![Releases](https://img.shields.io/github/v/release/grizzzli/ralph?style=flat&logo=github&label=release)](https://github.com/grizzzli/ralph/releases)

<br>

[Назначение](#назначение) · [Установка](#установка) · [Быстрый старт](#быстрый-старт) · [Флаги](#флаги-cli) · [Alias в zsh](#alias-в-zsh) · [Документация](#документация) · [Сборка](#сборка-из-исходников) · [Лицензия](#лицензия)

</div>

---

## Назначение

| | |
| :--- | :--- |
| **Мастер** | Интерактивный опрос в терминале ([charmbracelet/huh](https://github.com/charmbracelet/huh)), запись в корень целевого проекта. |
| **Артефакты** | `agent-prompt-kit.config.json`, промпты в рабочей зоне агента, `.cursor/rules/`, профиль стека. |
| **Kit** | Встроен в бинарник; свой каталог — флаг **`-kit`**. |

Пути, схема конфига и устройство репозитория — **[doc/ralph.md](doc/ralph.md)**. Готовые строки **`@…`** для чата Cursor после init — **[doc/agent-prompt-kit.md](doc/agent-prompt-kit.md)** (раздел «Строки для вставки в чат»).

---

## Установка

### Бинарник из Releases

1. [**Releases**](https://github.com/grizzzli/ralph/releases) → файл под вашу ОС и архитектуру (`ralph-darwin-arm64`, `ralph-linux-amd64`, `ralph-windows-amd64.exe` и т.д.).
2. macOS/Linux: `chmod +x …`, затем каталог в **`PATH`** или вызов по полному пути.

Нет подходящего релиза — **`go install`** (ниже) или артефакт **Build** в **Actions** ([doc/github.md](doc/github.md)).

### Через Go

Нужен [Go](https://go.dev/dl/) **1.24+**:

```bash
go install github.com/grizzzli/ralph/cmd/ralph@latest
```

Добавьте в **`PATH`** каталог `$(go env GOPATH)/bin` (часто `~/go/bin`).

---

## Быстрый старт

**Текущий каталог** = корень проекта, куда пишутся файлы:

```bash
ralph
```

**Другой каталог** — явный корень проекта:

```bash
ralph -project /path/to/ваш-проект
```

**Без вопросов** — корень проекта как у `-project` (по умолчанию **текущая папка**):

```bash
ralph -defaults
ralph -d
ralph -project /path/to/ваш-проект -defaults
ralph -p /path/to/ваш-проект -d
```

**Справка по флагам:** `ralph -h`

### Единый маршрут: init → PRD → задачи → одна задача

Один рекомендуемый порядок шагов (без равнозначных «разных способов начать»), согласован с таблицей шагов в **[doc/agent-prompt-kit.md](doc/agent-prompt-kit.md)** (разделы «Быстрый старт», «Как запускать»). Префикс **`.agent-work`** — значение **`agent_work_dir`** по умолчанию; при другом каталоге в **`agent-prompt-kit.config.json`** подставьте его во все пути ниже.

1. **Init** (один раз в корне целевого проекта или после смены конфига / пакета) — **`ralph`**, **`ralph -defaults`**, либо в Cursor промпт **`@internal/kitembed/kit/prompts/init-from-config.md`** (если kit не из этого репозитория — путь к **`prompts/init-from-config.md`** вашего kit, см. [doc/agent-prompt-kit.md](doc/agent-prompt-kit.md)). Результат: **`{agent_work_dir}/generated-prompts/`** с файлами **`00-session-router.md`** … **`03-execute-single-task.md`**, конфиг, правила в **`.cursor/rules/`**.
2. **Фича / баг к плану** — **`@.agent-work/generated-prompts/00-session-router.md`** + краткое описание в том же сообщении.
3. **PRD** — **`@.agent-work/generated-prompts/01-create-prd.md`** → итог в **`{agent_work_dir}/packages/<slug>/PRD.md`** (частый случай: **`app`**).
4. **Задачи из PRD** — **`@.agent-work/generated-prompts/02-prd-to-tasks.md`** → JSON бэклог в каталоге пакета (переходный вариант — один **`tasks.json`**; целевая модель — несколько **`tasks-*.json`**, см. [doc/agent-prompt-kit.md](doc/agent-prompt-kit.md)).
5. **Одна задача** — **`@.agent-work/generated-prompts/03-execute-single-task.md`** (отдельный чат на каждую задачу).

Опционально после init: шаг **04** — **`generated-prompts/04-research-rules.md`**, если он был сгенерирован (см. ту же таблицу в [doc/agent-prompt-kit.md](doc/agent-prompt-kit.md)).

**Альтернатива — TUI:** **`ralph`** в терминале ведёт по тому же логическому порядку (установка, init, сценарии без ручного поиска путей к промптам); детали — **[doc/ralph.md](doc/ralph.md)** и PRD пакета в **`.agent-work/packages/<slug>/PRD.md`**.

---

## Флаги CLI

Справка в терминале: **`ralph -h`** или **`ralph -help`**.

| Флаг | Сокр. | Назначение |
| :--- | :--- | :--- |
| `-project` | `-p` | Корень целевого проекта: `agent-prompt-kit.config.json`, `.cursor/rules/`, рабочая зона. По умолчанию — `.` |
| `-kit` | `-k` | Корень kit на диске (`prompts/`, `default-stack-profile.md`, `cursor-rules-by-stack/` …). Пусто — встроенный kit |
| `-defaults` | `-d` | Без мастера: `generic`, slug `app`, `.agent-work`. Корень — как у `-project` (по умолчанию текущая директория) |
| `-clean-generated` | `-c` | Удалить сгенерированное: `generated-prompts/`, `stack-profile.md`, `wizard-context.md`, правила `agent-kit-*.mdc` и `fetched-remote-rules.mdc`, **`agent-prompt-kit.config.json`**. Каталог **`packages/`** не трогается, если в нём есть файлы; если **`packages/`** пуст — удаляется вся рабочая зона (`agent_work_dir`). Нужен существующий конфиг (ищется от `-project`/`-p` вверх по дереву) |
| `-help` | `-h` | Краткая справка по флагам и примерам |
| `-C` | — | Устарело; то же, что `-project` |

---

## Alias в zsh

Удобно, если бинарник **не в `PATH`** или нужна **короткая команда**.

1. Откройте **`~/.zshrc`** и добавьте строку с **абсолютным** путём:

```bash
alias ralph='$HOME/bin/ralph'
```

*(Пример для бинарника из Releases, лежащего как `~/bin/ralph`; подставьте свой путь.)*

2. Опционально — второй псевдоним (убедитесь, что имя не занято):

```bash
alias r='$HOME/bin/ralph'
```

3. Подхватить конфиг в **текущей** сессии:

```bash
source ~/.zshrc
```

> После **`go install`** и нормального **`PATH`** alias обычно не нужен: достаточно вызывать `ralph` по имени.

---

## Документация

| Документ | О чём |
| :--- | :--- |
| [doc/ralph.md](doc/ralph.md) | Модуль, файлы в проекте, конфиг, kit, сборка, тесты |
| [doc/agent-prompt-kit.md](doc/agent-prompt-kit.md) | PRD → задачи, монорепо, Cursor |
| [doc/github.md](doc/github.md) | Push, Actions, теги, Releases, Dependabot |
| [doc/README.md](doc/README.md) | Оглавление `doc/` |

---

## Сборка из исходников

```bash
go build -o ralph ./cmd/ralph
go test ./...
```

Кросс-сборка, `Makefile`, CI — **[doc/ralph.md](doc/ralph.md)** (раздел «Сборка»).

---

## Лицензия

**MIT** — [LICENSE](LICENSE).
