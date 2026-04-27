# Как добавить поддержку нового стека

Каталог **`profiles/`** в kit **удалён**: универсальный текст для **`stack-profile.md`** лежит в **`default-stack-profile.md`** в корне kit и копируется в рабочую зону при **init** / **ralph**.

Чтобы добавить подсказки под конкретный стек разработки:

1. Скопируйте **`cursor-rules-by-stack/generic.mdc`** в **`cursor-rules-by-stack/<id>.mdc`**, где `<id>` — латиница в нижнем регистре (например `rust`, `nestjs`).
2. Заполните блоки: layout репозитория, **команды** линта/тестов/сборки, границы одной задачи.
3. В **`agent-prompt-kit.config.json`** у пакета укажите **`stack_id`**: `<id>` — init подтянет **`agent-kit-stack-<id>.mdc`** в `.cursor/rules/`.
4. При желании добавьте ключ в **`config/stacks.json`** для документации (опционально).

Промпты по-прежнему ссылаются на **`{{STACK_PROFILE_PATH}}`** (`{agent_work_dir}/stack-profile.md`) — содержимое **одинаковое** для всех стеков; различие даёт только **`agent-kit-stack-<stack_id>.mdc`**.
