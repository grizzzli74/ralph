# Инициализация: конфиг → готовые промпты без плейсхолдеров

**Запускайте этот промпт первым** в новом проекте, после смены пакета (`slug`) или после правки `agent-prompt-kit.config.json`. Исходники с плейсхолдерами лежат в **`{KIT_ROOT}/prompts/*.template.md`** (и **`init-from-config.md`**) — **не редактируйте** их как «рабочие» промпты; агент пишет в **`generated-prompts/`** копии **без** суффикса `.template` и с уже подставленными путями.

## Вход

1. Определи каталог kit: **`KIT_ROOT`** = корень набора шаблонов (рядом лежат `prompts/`, `cursor-rules-by-stack/`, `config/`, файл **`default-stack-profile.md`** в корне kit). Найди его в дереве проекта или спроси пользователя. В репозитории **[github.com/grizzzli/ralph](https://github.com/grizzzli/ralph)** это часто `internal/kitembed/kit/`. Корень репозитория приложения — каталог с `.git`, если он есть.
2. **Конфиг:** если в корне репозитория **нет** `agent-prompt-kit.config.json` — это твоя задача: прочитай `{KIT_ROOT}/config/agent-prompt-kit.config.example.json`, создай в корне **`agent-prompt-kit.config.json`** с подходящими для проекта значениями (`agent_work_dir`, `default_package`, `packages` / `stack_id`). Если неочевидно — **один** короткий вопрос пользователю (например один пакет или slug по умолчанию). Затем продолжай сценарий ниже.
3. **`.gitignore`:** если каталог из `agent_work_dir` ещё не игнорируется — предложи пользователю добавить строку из `{KIT_ROOT}/gitignore.snippet` или добавь сам, только если пользователь явно разрешил менять `.gitignore`.

## Выбор пакета

- Если пользователь в сообщении указал slug пакета (например «дорожка ui», «пакет platform» или `slug: web`) — используй этот slug.
- Иначе возьми **`default_package`** из JSON.
- Если slug нет в объекте **`packages`** — остановись и перечисли допустимые ключи из конфига.

## Вычисления

Из JSON прочитай:

- `agent_work_dir` → строка без хвостового `/`, далее **`AGENT`**.
- Выбранный **`PACKAGE_SLUG`** (см. выше).
- `packages[PACKAGE_SLUG].stack_id` → **`STACK_ID`**.

Собери:

- **`PACKAGE_ROOT`** = `{AGENT}/packages/{PACKAGE_SLUG}` (один слэш между частями).
- **`STACK_PROFILE_PATH`** = `{AGENT}/stack-profile.md` (один слэш между частями).
- **`PROFILE_PATH`** для workspace-правила — то же значение, что и **`STACK_PROFILE_PATH`** (как в подстановках шаблона `_workspace.template.mdc`).

## Каталог пакета (`PACKAGE_ROOT`)

После вычисления **`PACKAGE_ROOT`** = `{AGENT}/packages/{PACKAGE_SLUG}/`:

1. Создай этот каталог (**`MkdirAll`** / эквивалент), если его ещё нет.
2. **Не** удаляй и **не** перезаписывай существующие **`PRD.md`**, **`progress.md`**, **`tasks.json`**, **`tasks-*.json`** — только обеспечь наличие каталога для дальнейших шагов **01**/**02**/**03** и multi-file бэклога. Повторный init безопасен для уже заполненного пакета.

То же делает бинарник **`ralph`** при генерации (**`internal/agentkit.Generate`**).

## Файл `stack-profile.md` в рабочей зоне

Каталога **`profiles/`** в kit **нет**: универсальный текст лежит в **`{KIT_ROOT}/default-stack-profile.md`**.

1. Создай каталог **`{AGENT}`**, если его ещё нет.
2. Прочитай **`{KIT_ROOT}/default-stack-profile.md`**.
3. Запиши в **`{AGENT}/stack-profile.md`**: первая строка — маркер

   `<!-- Копия профиля стека из kit; обновляется при init-from-config или ralph -->`

   затем перенос строки, затем **без изменений** тело из п.2.

(Это совпадает с тем, что делает бинарник **ralph** при генерации.)

## Задача

1. Прочитай **исходные** файлы шаблонов (только чтение, без правок исходников). Имена в kit — с суффиксом **`.template.md`** (отличаются от готовых файлов в `generated-prompts/`):
   - `{KIT_ROOT}/prompts/00-session-router.template.md`
   - `{KIT_ROOT}/prompts/01-create-prd.template.md`
   - `{KIT_ROOT}/prompts/02-prd-to-tasks.template.md`
   - `{KIT_ROOT}/prompts/03-execute-single-task.template.md`
   - Опционально, если пользователь просит промпт исследования правил или явно «с research» — также `{KIT_ROOT}/prompts/04-research-rules.template.md` (как у флага research у **ralph**).
   - Если какого-то `*.template.md` нет, но есть legacy-файл **без** `.template` (например `01-create-prd.md`) — можно прочитать его (старый внешний kit).
2. В **копии** содержимого каждого выбранного файла замени **везде** строки:
   - `{{AGENT_WORK_DIR}}` → значение `AGENT`
   - `{{PACKAGE_SLUG}}` → значение `PACKAGE_SLUG`
   - `{{STACK_ID}}` → значение `STACK_ID`
   - `{{PACKAGE_ROOT}}` → значение `PACKAGE_ROOT`
   - `{{STACK_PROFILE_PATH}}` → значение `STACK_PROFILE_PATH`
3. Создай каталог **`{AGENT}/generated-prompts/`** (если его нет).
4. Запиши в **`{AGENT}/generated-prompts/`** **готовые** промпты (имена **без** суффикса `.template`):

   - `{AGENT}/generated-prompts/00-session-router.md` — из подставленной копии `{KIT_ROOT}/prompts/00-session-router.template.md` (при отсутствии — legacy `00-session-router.md`).
   - `{AGENT}/generated-prompts/01-create-prd.md`
   - `{AGENT}/generated-prompts/02-prd-to-tasks.md`
   - `{AGENT}/generated-prompts/03-execute-single-task.md`
   - и при включении research — `{AGENT}/generated-prompts/04-research-rules.md`

В начале **каждого** из этих файлов добавь **одну** строку-комментарий в самом верху (обычный markdown):

```markdown
<!-- Сгенерировано из agent-prompt-kit (источник: prompts/*.template.md в kit); не редактировать вручную — перезапустите init-from-config.md -->
```

5. **Cursor — правила в `.cursor/rules/`** (корень репозитория, не внутри `KIT_ROOT`):

   - Прочитай **`{KIT_ROOT}/cursor-rules-by-stack/_workspace.template.mdc`**. В тексте шаблона подставь плейсхолдеры **`{{PROFILE_PATH}}`**, **`{{AGENT}}`**, **`{{PACKAGE_SLUG}}`**, **`{{STACK_ID}}`**, **`{{PACKAGE_ROOT}}`** (значения: `PROFILE_PATH` = `STACK_PROFILE_PATH`, остальные — как в п.2; в шаблоне **нет** `{{KIT_ROOT}}` — не добавляй его). Запиши результат в **`.cursor/rules/agent-kit-workspace.mdc`** (файл **всегда перезаписывай**).
   - Если существует **`{KIT_ROOT}/cursor-rules-by-stack/{STACK_ID}.mdc`**, скопируй его содержимое в **`.cursor/rules/agent-kit-stack-{STACK_ID}.mdc`** (создай или **полностью перезапиши**). Имя файла должно совпадать с текущим `STACK_ID` (например `agent-kit-stack-laravel.mdc`).
   - Если шаблона стека нет — не создавай `agent-kit-stack-*.mdc` и одной строкой предупреди пользователя.
   - Если в **`.cursor/rules/`** остался устаревший **`agent-kit-session-router.mdc`** (старый init) — **удали** его: роутер перенесён в **`{AGENT}/generated-prompts/00-session-router.md`**.

6. В ответ пользователю кратко выведи таблицу: `AGENT`, `PACKAGE_SLUG`, `STACK_ID`, `PACKAGE_ROOT`, `STACK_PROFILE_PATH`, `KIT_ROOT` и списки путей: все файлы в **`generated-prompts/`** (`00`–`04`), плюс созданные/обновлённые **`.cursor/rules/agent-kit-*.mdc`** (workspace и при наличии stack). Напомни: в чат по сценариям копировать содержимое из **`generated-prompts/`**, а не файлы **`prompts/*.template.md`** с `{{...}}`; маршрут «фича/баг → план» — файл **`00-session-router.md`**.

## Ошибки

- Невалидный JSON в уже существующем `agent-prompt-kit.config.json` — опиши ошибку, не затирай файл частично и не создавай `generated-prompts` с неверными данными.
- Нет `KIT_ROOT` (папка kit не найдена в проекте) — объясни пользователю: либо запустить **`ralph`**, либо скопировать в репозиторий каталог kit с `prompts/`, `default-stack-profile.md`, `cursor-rules-by-stack/`, `config/` (как у встроенного kit).

## Повторный запуск

При смене `default_package`, `slug` или путей — выполни этот промпт снова с нужным пакетом: обнови **`{AGENT}/stack-profile.md`**, перезапиши файлы в **`generated-prompts/`** (в т.ч. **`00-session-router.md`**), **`agent-kit-workspace.mdc`**; удали устаревший **`agent-kit-session-router.mdc`** в **`.cursor/rules/`**, если он ещё есть; файл **`agent-kit-stack-{STACK_ID}.mdc`** обнови для нового `STACK_ID` (старые файлы других стеков в `.cursor/rules/` не удаляй без явной просьбы пользователя).
