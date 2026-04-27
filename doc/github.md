# GitHub: репозиторий, Actions, релизы

## Первый раз: создать репозиторий и отправить код

1. На GitHub: **New repository** — имя (например `ralph`), без README/license, если уже есть локальный проект.
2. Локально (подставьте свой URL):

```bash
git add -A
git commit -m "Initial commit"
git remote add origin https://github.com/USER/ralph.git
git branch -M main
git push -u origin main
```

3. В репозитории: **Settings → Actions → General** — при необходимости включите **Allow all actions** (или разрешите для `softprops/action-gh-release` и стандартных `actions/*`).

После push в `main` запускается workflow **[Build](../.github/workflows/build.yml)** (тесты и артефакты по платформам). Запуск вручную: вкладка **Actions → Build → Run workflow**.

## Релиз с бинарниками (Releases)

Теги должны начинаться с **`v`** (например `v0.1.0`), чтобы сработал **[Release](../.github/workflows/release.yml)**.

```bash
git tag v0.1.0
git push origin v0.1.0
```

Workflow прогонит тесты, соберёт те же цели, что и `make dist`, и создаст **GitHub Release** с вложенными файлами `ralph-linux-amd64`, `ralph-darwin-arm64`, `ralph-windows-amd64.exe` и т.д., плюс автозаметки из коммитов.

## Dependabot

Файл **[`.github/dependabot.yml`](../.github/dependabot.yml)** заводит еженедельные PR по обновлению Go-зависимостей и ежемесячные — для GitHub Actions. После первого push Dependabot появится в **Settings → Code security and analysis** (при необходимости включите **Dependabot alerts** / **Dependabot security updates**).

## Что проверить в настройках репозитория

| Раздел | Зачем |
|--------|--------|
| **Settings → General** | Описание, сайт, темы (Topics): `go`, `cli`, `cursor`, … |
| **Settings → Rules → Rulesets** (или branch protection) | Запрет прямого push в `main`, обязательный PR + успешный **Build** |
| **Settings → Actions** | Права `GITHUB_TOKEN` для релизов уже выданы в `release.yml` через `permissions: contents: write` |

Корневой [README.md](../README.md) ссылается на страницу Releases для пользователей CLI.
