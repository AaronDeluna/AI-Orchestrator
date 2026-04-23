# AI Kanban Backend MVP

Production-like MVP backend на Go для продукта `AI Kanban for GitHub repositories`.

Пользователь создаёт проект и задачу, переводит задачу в `READY_FOR_AI`, а backend:

1. Валидирует задачу и проект.
2. Создаёт `agent_run`.
3. Переводит задачу в `AI_WORKING`.
4. Запускает `workflow_dispatch` в управляющем GitHub Actions runner-репозитории.
5. Принимает callback от runner workflow и обновляет `agent_run` и `task`.

Frontend в этот MVP не входит. Сам AI-агент в Go-сервисе не запускается.

## Что умеет сервис

- `JWT`-авторизация для пользователей сервиса.
- `dev-login` для local/dev режима.
- Ручное добавление GitHub App installation на MVP.
- Просмотр доступных GitHub repositories через installation token.
- CRUD операций над проектами и задачами.
- Валидация переходов статусов задач.
- Оркестрация запуска AI-агента через GitHub Actions `workflow_dispatch`.
- Callback endpoint для результатов `PR_CREATED` и `FAILED`.
- Хранение пользователей, проектов, задач, agent runs, ссылок на PR и ошибок.
- Structured logging через `slog`.

## Структура проекта

```text
cmd/api/main.go
internal/config
internal/logger
internal/model
internal/storage
internal/auth
internal/github
internal/projects
internal/tasks
internal/agentruns
internal/orchestrator
internal/prompt
internal/http
migrations
```

## Локальный запуск

1. Скопировать переменные окружения:

```bash
cp .env.example .env
```

2. Заполнить минимум:

```env
RUNNER_GITHUB_OWNER=your-org
JWT_SECRET=change-me
AGENT_CALLBACK_SECRET=change-me
```

3. Поднять Postgres и API:

```bash
docker-compose up --build
```

4. Локально без Docker:

```bash
go run ./cmd/api
```

## Миграции

В репозитории есть goose-compatible миграция: [migrations/00001_init.sql](/Users/ivanmilovanov/Desktop/AI%20Orchestrator/migrations/00001_init.sql).

Установка goose:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Применение миграций:

```bash
goose -dir migrations postgres "postgres://postgres:postgres@localhost:5432/ai_kanban?sslmode=disable" up
```

## Проверка health

```bash
curl http://localhost:8080/health
```

Ответ:

```json
{
  "status": "ok"
}
```

## Dev Login

`/auth/dev-login` доступен только в `local` или `dev`.

```bash
curl -X POST http://localhost:8080/auth/dev-login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "name": "Test User"
  }'
```

Ответ содержит `access_token`. Для всех остальных endpoint, кроме `/health` и `/auth/dev-login`, нужен:

```text
Authorization: Bearer <token>
```

## Добавление GitHub installation вручную

```bash
curl -X POST http://localhost:8080/github/installations \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "installation_id": 123456,
    "account_login": "github-user-or-org",
    "account_type": "User"
  }'
```

## Просмотр доступных репозиториев GitHub

```bash
curl http://localhost:8080/github/repositories \
  -H "Authorization: Bearer <token>"
```

Сервис использует GitHub App installation token. Для runner dispatch действует правило:

- если задан `RUNNER_GITHUB_TOKEN`, он используется для `workflow_dispatch`;
- иначе backend пытается использовать GitHub App installation token.

## Создание проекта

```bash
curl -X POST http://localhost:8080/projects \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Marketplace Backend",
    "github_installation_id": "INSTALLATION_UUID",
    "github_owner": "username",
    "github_repo": "marketplace-backend",
    "repository_url": "https://github.com/username/marketplace-backend",
    "default_branch": "main",
    "default_agent_type": "claude-code"
  }'
```

Проверки:

- `github_owner` обязателен.
- `github_repo` обязателен.
- `repository_url` должен указывать на `github.com`.
- `default_branch` обязателен.
- `default_agent_type` обязателен.
- если задан `ALLOWED_GITHUB_OWNERS`, owner должен входить в allowlist.

## Получение проектов

```bash
curl http://localhost:8080/projects \
  -H "Authorization: Bearer <token>"
```

```bash
curl http://localhost:8080/projects/PROJECT_ID \
  -H "Authorization: Bearer <token>"
```

## Создание задачи

```bash
curl -X POST http://localhost:8080/projects/PROJECT_ID/tasks \
  -H "Authorization: Bearer <token}" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Add email validation to registration",
    "description": "Registration endpoint currently accepts invalid emails.",
    "target_branch": "main",
    "agent_type": "claude-code",
    "acceptance_criteria": "- invalid email returns 400\n- valid email still works\n- tests are added",
    "constraints": "- do not change database schema\n- do not change auth flow",
    "priority": "medium"
  }'
```

Правила:

- если `target_branch` пустой, берётся `project.default_branch`;
- если `agent_type` пустой, берётся `project.default_agent_type`;
- стартовый статус задачи всегда `BACKLOG`.

## Просмотр и обновление задач

```bash
curl http://localhost:8080/projects/PROJECT_ID/tasks \
  -H "Authorization: Bearer <token>"
```

```bash
curl http://localhost:8080/tasks/TASK_ID \
  -H "Authorization: Bearer <token>"
```

```bash
curl -X PATCH http://localhost:8080/tasks/TASK_ID \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Refine validation",
    "priority": "high"
  }'
```

Нельзя редактировать задачу в статусе `AI_WORKING`.

## Перевод задачи в READY_FOR_AI

```bash
curl -X PATCH http://localhost:8080/tasks/TASK_ID/status \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "READY_FOR_AI"
  }'
```

Это главный orchestration endpoint. Он выполняет:

1. Проверку перехода статуса.
2. Валидацию полноты задачи.
3. Создание `agent_run` со статусом `PENDING`.
4. Сборку `task_prompt`.
5. `workflow_dispatch` в управляющий runner repository.
6. При успехе:
   задача становится `AI_WORKING`, `agent_run` становится `DISPATCHED`.
7. При ошибке dispatch:
   задача становится `FAILED`, `agent_run` становится `FAILED`, ошибка сохраняется в `agent_runs.error_message`.

Ответ содержит и `task`, и `agent_run`.

## Какие inputs получает runner workflow

Backend dispatch отправляет в runner repository:

```json
{
  "task_id": "<uuid>",
  "agent_run_id": "<uuid>",
  "github_owner": "<target owner>",
  "github_repo": "<target repo>",
  "repository_url": "https://github.com/<owner>/<repo>",
  "target_branch": "main",
  "agent_type": "claude-code",
  "callback_url": "https://your-service.com/callbacks/github-actions/agent-run",
  "task_prompt": "..."
}
```

## Как backend запускает GitHub Actions

Endpoint GitHub API:

```text
POST /repos/{RUNNER_GITHUB_OWNER}/{RUNNER_GITHUB_REPO}/actions/workflows/{RUNNER_WORKFLOW_FILE}/dispatches
```

При этом workflow запускается не в пользовательской репе, а в едином управляющем repository, например:

```text
github.com/<your-org>/ai-kanban-runner
```

Целевая пользовательская репа передаётся в `inputs`.

## Callback от runner workflow

Runner workflow должен вызвать:

```text
POST /callbacks/github-actions/agent-run
Header: X-Agent-Callback-Secret: <AGENT_CALLBACK_SECRET>
```

Успешный callback:

```json
{
  "agent_run_id": "uuid",
  "status": "PR_CREATED",
  "branch_name": "ai/task-id",
  "pull_request_url": "https://github.com/user/repo/pull/1",
  "github_workflow_run_id": "123456",
  "github_workflow_url": "https://github.com/org/ai-kanban-runner/actions/runs/123456"
}
```

Ошибочный callback:

```json
{
  "agent_run_id": "uuid",
  "status": "FAILED",
  "error_message": "Tests failed"
}
```

Логика:

- `PR_CREATED`:
  `agent_runs.status = PR_CREATED`, задача становится `PR_CREATED`.
- `FAILED`:
  `agent_runs.status = FAILED`, сохраняется `error_message`, задача становится `FAILED`.

## Пример runner workflow

```yaml
name: AI Agent Runner

on:
  workflow_dispatch:
    inputs:
      task_id:
        required: true
        type: string
      agent_run_id:
        required: true
        type: string
      github_owner:
        required: true
        type: string
      github_repo:
        required: true
        type: string
      repository_url:
        required: true
        type: string
      target_branch:
        required: true
        type: string
      agent_type:
        required: true
        type: string
      callback_url:
        required: true
        type: string
      task_prompt:
        required: true
        type: string

jobs:
  run-agent:
    runs-on: ubuntu-latest
    steps:
      - name: Print task
        run: |
          echo "Task ID: ${{ inputs.task_id }}"
          echo "Agent Run ID: ${{ inputs.agent_run_id }}"
          echo "Repository: ${{ inputs.repository_url }}"

      - name: Placeholder
        run: |
          echo "Here the workflow should clone the target repo, run the AI agent, push branch and create PR."

      - name: Callback success placeholder
        run: |
          curl -X POST "${{ inputs.callback_url }}" \
            -H "Content-Type: application/json" \
            -H "X-Agent-Callback-Secret: ${{ secrets.AGENT_CALLBACK_SECRET }}" \
            -d '{
              "agent_run_id": "${{ inputs.agent_run_id }}",
              "status": "PR_CREATED",
              "branch_name": "ai/${{ inputs.task_id }}",
              "pull_request_url": "https://github.com/example/example/pull/1",
              "github_workflow_run_id": "${{ github.run_id }}",
              "github_workflow_url": "https://github.com/${{ github.repository }}/actions/runs/${{ github.run_id }}"
            }'
```

## Статусы

`project.status`:

- `ACTIVE`
- `ARCHIVED`

`task.status`:

- `BACKLOG`
- `READY_FOR_AI`
- `AI_WORKING`
- `PR_CREATED`
- `HUMAN_REVIEW`
- `DONE`
- `FAILED`

`agent_runs.status`:

- `PENDING`
- `DISPATCHED`
- `RUNNING`
- `PR_CREATED`
- `FAILED`
- `CANCELLED`

Разрешённые переходы задач:

- `BACKLOG -> READY_FOR_AI`
- `READY_FOR_AI -> AI_WORKING`
- `AI_WORKING -> PR_CREATED`
- `AI_WORKING -> FAILED`
- `PR_CREATED -> HUMAN_REVIEW`
- `HUMAN_REVIEW -> DONE`
- `FAILED -> READY_FOR_AI`

## Ошибки API

Единый формат ошибок:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "description is required"
  }
}
```

## Безопасность

- JWT обязателен для всех endpoint, кроме `/health` и `/auth/dev-login`.
- Токены и private keys не логируются.
- Callback secret проверяется на endpoint callback.
- Пользователь не может читать или обновлять чужие `project_id` и `task_id`.
- `repository_url` ограничен `github.com`.
- При заданном `ALLOWED_GITHUB_OWNERS` включается allowlist.
- Нельзя запускать `agent_run` для archived project.
- Нельзя запускать `agent_run` для задачи без `description`.

## Логирование

Логируются:

- `request_id`
- `status`
- переходы задач и результатов callback
- результаты workflow dispatch

Не логируются:

- JWT
- GitHub tokens
- private keys
- callback secret

## Тесты и сборка

```bash
go test ./...
go build ./cmd/api
```

## Ограничения MVP

- Нет frontend.
- Нет Jira.
- Нет Stripe.
- Нет команд и ролей.
- Нет websocket/realtime.
- Нет очереди и job broker.
- Нет Kubernetes.
- Нет встроенного AI runner внутри backend.
- Нет auto-merge PR.

## Что добавить дальше

1. GitHub OAuth login вместо `dev-login`.
2. Полноценную GitHub App webhook обработку.
3. Background queue для retries и reconciliation workflow runs.
4. Polling или webhook-синхронизацию GitHub Actions run state.
5. Soft delete, pagination, filtering и search.
6. Команды, роли и multi-tenant permissions.
7. Идемпотентность callback и dispatch операций.
8. Audit trail по изменениям задач и agent runs.
