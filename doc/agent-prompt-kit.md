# Универсальный набор промптов PRD → tasks → одна задача

Набор для **любого стека** (сейчас: Go, Laravel, Vue, Flutter). Шаблоны в `internal/kitembed/kit/` встраиваются в бинарник **ralph**; при ручном переносе в другой проект скопируйте **содержимое** корня kit (`prompts/`, `cursor-rules-by-stack/`, `default-stack-profile.md`, `config/` и т.д.). **Индекс состава kit**: **`internal/kitembed/kit/README.md`**.

## Идея

1. **Рабочая зона** лежит в каталоге в **`.gitignore`**, чтобы не засорять репозиторий.
2. **Монорепо:** у **каждого пакета** свой каталог `packages/<slug>/` с **`PRD.md`**, **`progress.md`** и **машинным бэклогом в JSON**. **Целевая модель** (см. PRD пакета и раздел ниже) — **несколько файлов** вида `tasks-<область>.json`, которые логически **объединяются** при выборе одной задачи на шаге **03**. **Переходный режим** в текущем kit и во многих репозиториях: **один** `tasks.json` на пакет — это допустимо до выравнивания шаблонов и промптов под multi-file.
3. В **шаблонах** `prompts/*.template.md` остаются плейсхолдеры `{{AGENT_WORK_DIR}}`, `{{PACKAGE_SLUG}}`, `{{STACK_ID}}`, `{{PACKAGE_ROOT}}`, `{{STACK_PROFILE_PATH}}` (универсальный `{agent_work_dir}/stack-profile.md` из **`default-stack-profile.md`** в kit). Готовые копии без плейсхолдеров — в **`generated-prompts/`** под именами **без** `.template` (например `00-session-router.md`, `01-create-prd.md`).
4. **Первый шаг:** промпт **`prompts/init-from-config.md`** читает `agent-prompt-kit.config.json`, пишет **готовые** промпты **`00`–`04`** в `{agent_work_dir}/generated-prompts/` (в **`00`** — маршрут «фича/баг → план») и по **`stack_id`** добавляет/обновляет **`agent-kit-workspace.mdc`**, **`agent-kit-stack-<stack>.mdc`** в **`.cursor/rules/`** (устаревший **`agent-kit-session-router.mdc`** при повторном init удаляют).
5. **Идентификаторы задач:** в **целевой** модели у каждой задачи **глобально уникальный** `id` среди **всех** `tasks-*.json` одного пакета; **`priority`** (1–100) и **`dependsOn`** согласованы между файлами. В **текущем** сценарии **одного** `tasks.json` нумерация вида `TASK-001`, `TASK-002`, … относится **только к этому файлу**; между разными slug пакетов номера по-прежнему не связываются.
6. **Категории задач:** в одном JSON-файле (или в объединённом представлении бэклога) каждая задача может иметь поле **`category`**; порядок волн работ задаётся в **`execution_strategy.category_order`** (и при необходимости **`category_focus`**). Промпты **02**, **03** и **`00-session-router`** это учитывают.

### Как выбирать пакеты (`slug`)

**`slug` — это не обязанность «один язык / один фреймворк».** Это граница **PRD + бэклога**: отдельный каталог `packages/<slug>/` со своим набором JSON задач (**цель** — маска `tasks-*.json`; **сейчас** часто один `tasks.json`).

- **По дорожке продукта** (часто удобнее для агента и приоритизации): например `ui`, `platform`, `data`, `integrations` — PRD описывает зону ответственности, а в **`agent-packages.json`** поле **`code_roots`** связывает slug с реальными каталогами в репозитории (в одной дорожке может лежать и фронт, и общие типы, если вы так решите).
- **По деплою / репо-слою** (`api`, `web`, `mobile`) — имеет смысл, когда команды и релизы реально разделены и планирование идёт вокруг артефактов деплоя.

У разных slug может быть **разный** `stack_id` в конфиге (Vue у `ui`, Go у `platform`) или **`generic`**, если отдельное правило Cursor для стека не нужно.

**Три разных оси:** **`slug`** — пакет / дорожка планирования; **`category`** у задачи — тип работы внутри бэклога; **`stack_id`** — какое правило **`.cursor/rules/agent-kit-stack-<stack>.mdc`** подключить (команды и layout для Go, Laravel и т.д.). Пакет `platform` может содержать задачи `category: ui` и `category: infrastructure`: это нормально.

### `stack_id` и `stack-profile.md`

- **`stack-profile.md`** в рабочей зоне **один и тот же** для всех пакетов: копия **`kit/default-stack-profile.md`** (каталога **`profiles/`** в kit больше нет).
- Конкретные команды и соглашения по стеку — в **`cursor-rules-by-stack/<stack_id>.mdc`**, которое init кладёт в **`.cursor/rules/`**.

## Роли артефактов: PRD, бэклог JSON, сгенерированные промпты

| Артефакт | Назначение |
|----------|------------|
| **`{agent_work_dir}/packages/<slug>/PRD.md`** | Источник правды по продукту для шага **02** (PRD → задачи). |
| **`tasks-*.json`** в каталоге пакета (**целевая модель**) | Части **единого** бэклога; при шаге **03** агент читает **все** файлы, попадающие под согласованную маску, и выбирает **одну** задачу по правилам приоритета и зависимостей. |
| **`generated-prompts/`** | Готовые промпты **00–04** без плейсхолдеров `{{…}}`; в чат подставляются **они**, а не `prompts/*.template.md` из kit. |

**Текущий однофайловый сценарий:** во многих установках kit по-прежнему один файл **`tasks.json`** на пакет — поведение промптов и примеров в репозитории может опираться на него. Это **не противоречит** целевой модели, если в документации явно разделены «как будет» и «как сейчас удобно мигрировать».

**Миграция (согласованность с PRD пакета, §11):** от одного `tasks.json` к нескольким `tasks-*.json` — через (1) явную заметку в доке / шаблоне **02**, (2) обновление шаблонов **02**/**03** и **`doc/agent-prompt-kit.md`** под чтение объединённого бэклога, (3) при необходимости **двухрежимность** (старый один файл + новая маска) до вывода старого пути из употребления. Конкретные шаги фиксируются в PRD и задачах бэклога репозитория.

## JSON-контракт одной задачи (v1, PRD §5.2)

Описание **одной** записи задачи в массиве задач объединённого бэклога. Имена полей — **camelCase** (как в PRD); в существующих примерах репозитория до выравнивания шаблонов **02** может встречаться переходный вариант (например `acceptance_criteria`, `dependencies`) — смысл полей ниже остаётся тем же.

### Обязательные поля

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | string | Глобально уникальный идентификатор среди **всех** `tasks-*.json` одного пакета (или одного `tasks.json` в переходном режиме). |
| `title` | string | Краткое название задачи. |
| `description` | string | Что сделать (для человека и агента). |
| `acceptanceCriteria` | string **или** array of string | Проверяемые условия готовности. |
| `priority` | integer | Диапазон **1–100**; **большее число = выше критичность** при выборе следующей задачи на шаге **03** (см. PRD §3.4). |
| `dependsOn` | array of string | Список `id` задач-предшественников; пустой массив `[]`, если зависимостей нет. |
| `status` | enum | Допустимые значения: `todo` \| `in_progress` \| `done` \| `cancelled` (жизненный цикл — PRD §3.5). |
| `completedAt` | string \| null | Семантика по статусу см. ниже. |
| `notes` | string | При создании шагом **02** допускается `""`. На шаге **03** агент **обязан** обновить перед завершением: краткий итог (результат, пути, риски); при `cancelled` — причина отмены. |

### Поле `completedAt`

| `status` | Значение `completedAt` |
|----------|-------------------------|
| `todo`, `in_progress` | **`null`** |
| `cancelled` | **`null`** (всегда, без исключений) |
| `done` | **Одна** метка времени в **ISO 8601** (рекомендуется UTC, например `2026-04-27T12:00:00Z`) |

### Опционально

| Поле | Тип | Описание |
|------|-----|----------|
| `epic` | string | Дублирование области / имени файла для удобства агента и отчётов. |

Шкала **`priority` 1–100** согласована с PRD §5.2 и §3.4: при выборе задачи среди допустимых по зависимостям берётся **максимальное** числовое значение `priority`.

## Структура каталогов (рекомендуется)

```text
.agent-work/                          # в .gitignore
  stack-profile.md                    # копия kit/default-stack-profile.md (init / ralph)
  generated-prompts/                  # сюда init-from-config пишет готовые промпты (00–04)
    00-session-router.md              # фича/баг → PRD/tasks
    01-create-prd.md
    02-prd-to-tasks.md
    03-execute-single-task.md
  packages/
    ui/                    # пример: дорожка «интерфейсы», не обязательно только Vue
      PRD.md
      tasks-infrastructure.json       # целевая модель: несколько JSON по областям
      tasks-ui.json                   # (маска имён договорная, напр. tasks-*.json)
      progress.md
    platform/              # пример: ядро, инфра, API — как вы договоритесь в PRD
      PRD.md
      tasks.json                      # переходный вариант: один файл на пакет
      progress.md
```

Тот же layout подойдёт и для классических имён `api` / `web`, если так удобнее команде. В одном пакете **не смешивайте** без договорённости два стиля (и один `tasks.json`, и набор `tasks-*.json`) — выберите один режим или опишите переключатель в PRD.

Для **одного** приложения достаточно одного slug в конфиге, например `app` или `default`.

## Быстрый старт

1. Либо запустите **`ralph`** из этого репозитория (kit уже в бинарнике), либо скопируйте в целевой проект каталог kit с **`prompts/`**, **`default-stack-profile.md`**, **`cursor-rules-by-stack/`**, **`config/`** и остальным.
2. В чате с агентом откройте **`prompts/init-from-config.md`** относительно корня kit (в Cursor — `@…/init-from-config.md`). Агент при необходимости создаст **`agent-prompt-kit.config.json`**, подскажет про **`.gitignore`**, сгенерирует **`generated-prompts/`** и положит правила в **`.cursor/rules/`** под выбранный стек.
3. Дальше для сценариев PRD/задач используйте файлы из **`generated-prompts/`** (таблица ниже). Маршрут фичи/бага к плану — в **`generated-prompts/00-session-router.md`**. Смена пакета или правки конфига — снова **init** (в сообщении можно указать slug, например «пакет ui» или «дорожка platform»).

Опционально для монорепо: **`agent-packages.json`** по образцу `internal/kitembed/kit/config/packages.manifest.example.json` — агент может помочь и с ним по вашей просьбе.

## Как запускать

После **init** в каталоге из конфига появятся **`generated-prompts/*.md`** (`00`–`04`) — в чат вставляйте их (или `@`-ссылки), не исходники **`KIT_ROOT/prompts/*.template.md`** с `{{...}}`. Поведение «фича/баг → PRD/tasks» — в **`generated-prompts/00-session-router.md`**.

| Шаг | Что открыть / вставить в чат |
|-----|-------------------------------|
| Фича/баг к плану | `generated-prompts/00-session-router.md` + описание |
| PRD | `generated-prompts/01-create-prd.md` + ваше описание идеи |
| Задачи | `generated-prompts/02-prd-to-tasks.md` |
| Одна задача | `generated-prompts/03-execute-single-task.md` (отдельный чат на каждую `TASK`) |
| Поиск публичных rules (опционально) | `generated-prompts/04-research-rules.md` — если включали при генерации (CLI `ralph`) |

### Строки для вставки в чат (Cursor)

Скопируйте блок в новое сообщение агента. Префикс **`.agent-work`** соответствует значению **`agent_work_dir`** по умолчанию; если в **`agent-prompt-kit.config.json`** указан другой каталог — замените префикс во всех путях.

**Первый запуск или обновление после смены конфига / пакета** (init из исходников этого репозитория):

```text
@internal/kitembed/kit/prompts/init-from-config.md
```

Если kit лежит у вас отдельно на диске — подставьте свой путь, например `@/path/to/kit/prompts/init-from-config.md`.

**Фича / баг к существующему плану:**

```text
@.agent-work/generated-prompts/00-session-router.md

<кратко: что меняем или что не так>
```

**PRD** (вторая и далее строки — ваш текст; можно одной строкой после промпта):

```text
@.agent-work/generated-prompts/01-create-prd.md

<описание идеи: цели, MVP, границы, контекст>
```

Если PRD **не появляется на диске**, часто мешают **User Rules** или другой сохранённый промпт в духе «PRD Creation Assistant» (длинный опрос по одному вопросу, сначала только чат, имя `PRD-…-Дата.md`, вымышленные инструменты). Для сценария **01** путь фиксирован: **`{agent_work_dir}/packages/<slug>/PRD.md`** (см. конфиг). Либо отключите конфликтующее правило на время, либо явно допишите в том же сообщении: «создай файл `…/PRD.md` инструментами IDE; не откладывай запись после опроса».

**Задачи из PRD:**

```text
@.agent-work/generated-prompts/02-prd-to-tasks.md
```

**Ровно одна задача из бэклога:**

```text
@.agent-work/generated-prompts/03-execute-single-task.md
```

**Исследование публичных rules** (если при генерации включали research — тогда файл есть):

```text
@.agent-work/generated-prompts/04-research-rules.md
```

Сборка **`ralph`**: kit встроен в бинарник; отдельная папка kit в целевом проекте **не обязательна**. Флаг **`-kit`** задаёт внешний каталог с тем же layout (`prompts/`, `default-stack-profile.md`, `cursor-rules-by-stack/`, …). В рабочую зону копируется **`stack-profile.md`** и генерируются промпты; стековые подсказки — из **`.cursor/rules/agent-kit-stack-*.mdc`**.

Поля конфига и пример в исходниках: **`internal/kitembed/kit/config/agent-prompt-kit.schema.json`**, **`internal/kitembed/kit/config/agent-prompt-kit.config.example.json`**.

### Подстановки (справка по шаблонам; в `generated-prompts/` они уже раскрыты)

| Было в шаблоне | Смысл |
|----------------|--------|
| `{{AGENT_WORK_DIR}}` | корень рабочей зоны |
| `{{PACKAGE_SLUG}}` | slug пакета |
| `{{STACK_ID}}` | ключ в конфиге: выбор **`cursor-rules-by-stack/<stack>.mdc`** → **`.cursor/rules/agent-kit-stack-<stack>.mdc`** |
| `{{PACKAGE_ROOT}}` | `{AGENT}/packages/{slug}` |
| `{{STACK_PROFILE_PATH}}` | `{AGENT}/stack-profile.md` — универсальный текст из **`kit/default-stack-profile.md`** (init / **ralph**) |

Исходник **`stack-profile.md`** в kit: **`default-stack-profile.md`** в корне kit (не зависит от `STACK_ID`).

### Cursor

- **User Rules:** `internal/kitembed/kit/optional/cursor-user-rule-snippet.md` (адаптируйте пути; можно указать `generated-prompts/`).
- **Автоматизация:** `internal/kitembed/kit/optional/automation-ru.md`.

## Порядок файлов в kit

- **`prompts/init-from-config.md`** — первый сценарий в новом проекте: конфиг, `generated-prompts/` (`01`–`04` при необходимости), правила в `.cursor/rules/` по `stack_id`.
- **`prompts/00-session-router.template.md`** — шаблон с `{{…}}` → **`generated-prompts/00-session-router.md`**.
- **`prompts/01-create-prd.template.md` … `03-execute-single-task.template.md`** — шаблоны с подстановками; в чат после init — файлы из `generated-prompts/` (**без** суффикса `.template`).
- **`prompts/04-research-rules.template.md`** — только если при генерации включали research (например в мастере **ralph**).

Остальное (`config/`, `schemas/`, `optional/`, `gitignore.snippet`, `STACK_PROFILE.md`) — в таблице **`internal/kitembed/kit/README.md`**.

## Перенос между Cursor, Claude Code, Codex

- Промпты — plain Markdown; **`init-from-config`** можно запускать в любом агенте с доступом к ФС.
- После генерации для пошаговых сценариев передавайте файлы из **`generated-prompts/`** (включая **`00-session-router.md`** для маршрута фичи/бага).

## Что не коммитить / что можно

- **Не коммитить:** всё под `agent_work_dir` из конфига (в т.ч. `generated-prompts/`, `packages/`, планы).
- **Можно коммитить:** свой форк kit (если копировали), `agent-prompt-kit.config.json`, опционально `agent-packages.json`.

---

`internal/kitembed/kit/schemas/tasks.schema.json` — опциональная подсказка для валидации **`tasks.json`** и/или **`tasks-*.json`** (при эволюции схемы — см. PRD §5.3, поле `schemaVersion`).
