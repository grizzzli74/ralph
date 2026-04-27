# Шаблоны agent-prompt-kit (kit)

Исходники промптов, правил Cursor и вспомогательных файлов лежат в этом каталоге и **встраиваются в бинарник** `ralph` (см. `internal/kitembed/embed.go` в репозитории ralph).

**Сценарии, монорепо, быстрый старт:** [doc/agent-prompt-kit.md](../../../doc/agent-prompt-kit.md) — каноничное описание для пользователей; ниже только **индекс состава kit**, без повторения длинных инструкций.

## Состав каталога (верхний уровень)

| Путь | Назначение |
|------|------------|
| `prompts/` | `init-from-config.md`, шаблоны `*.template.md` (`00-session-router`, `01`–`04`, плейсхолдеры `{{…}}`). |
| `default-stack-profile.md` | Универсальный текст → `{agent_work_dir}/stack-profile.md` (не зависит от `stack_id`). |
| `cursor-rules-by-stack/` | `_workspace.template.mdc`, правила `golang.mdc`, `vue.mdc`, … под **`stack_id`**. |
| `config/` | `agent-prompt-kit.config.example.json`, `agent-prompt-kit.schema.json`, `packages.manifest.example.json`, `stacks.json`. |
| `schemas/` | `tasks.schema.json` — опциональная валидация `tasks.json` (поля `category`, `execution_strategy.category_order` и др.). |
| `optional/` | `automation-ru.md`, `cursor-user-rule-snippet.md` — справка, не подставляются в промпты автоматически. |
| `gitignore.snippet` | Фрагмент для `.gitignore` рабочей зоны агента. |
| `STACK_PROFILE.md` | Как добавить новый стек в kit (для контрибьюторов). |

Артефакты **в целевом проекте** (`generated-prompts/`, `.cursor/rules/`, `{agent_work_dir}/packages/` …) создаёт **init** / **ralph**; их смысл и порядок работы — в **doc/agent-prompt-kit.md**.
