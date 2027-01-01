# Руководство для AI-агентов

## Обзор проекта

**letslearn / Pi Mentor** — русскоязычный учебный чат по DevOps, Linux, Nginx, Go и сетям. Приложение последовательно проводит ученика через объяснение темы, экзамен и работу над ошибками. Ответы генерирует внешняя CLI-программа `pi` с системными промптами из `roles/`.

Репозиторий содержит два отдельно собираемых приложения:

- **Backend:** Go 1.25, модуль `letslearn`, только стандартная библиотека (`net/http`, `log/slog`, `os/exec` и др.). Внешних Go-зависимостей и `go.sum` нет.
- **Frontend:** React 19, TypeScript 6, Vite 8, обычный CSS. Пакетный менеджер — npm с `package-lock.json` lockfileVersion 3.
- **Инфраструктура:** два Docker-образа, Docker Compose и GitHub Actions для развёртывания по SSH.
- **LLM:** пакет `@earendil-works/pi-coding-agent`, устанавливаемый в backend-образе и предоставляющий команду `pi`.

Базы данных, роутера на frontend, менеджера состояния и CSS-фреймворка в проекте нет.

## Структура и поток выполнения

### Backend

- `cmd/api/main.go` — composition root: создаёт `PiClient`, `TutorService`, HTTP handler и router. Сервер слушает `:8086`; настроены ReadTimeout 5 с, WriteTimeout 5 мин, IdleTimeout 60 с и graceful shutdown с таймаутом 5 с.
- `internal/transport/router.go` — маршруты `GET /{$}` и `POST /api/ask` на стандартном `http.ServeMux`.
- `internal/transport/handler.go` — декодирование JSON, вызов сервиса и кодирование ответа. `GET /` отдаёт `./web/index.html`; production-frontend обслуживается отдельным nginx-контейнером.
- `internal/transport/dto/ask.go` — JSON-модели запроса и ответа.
- `internal/service/ask.go` — основная бизнес-логика и конечный автомат ролей `teacher`/`examiner`.
- `internal/client/pi.go` — запуск `pi` через `exec.CommandContext`.
- `roles/teacher.md` и `roles/examiner.md` — русскоязычные системные промпты и контракт служебных меток.

Зависимости направлены от `cmd` к `transport`, затем к `service` и `client`. Для изоляции бизнес-логики используются интерфейсы `service.LLMRunner` и `transport.TutorService`.

### Работа TutorService

1. Начальная роль — `teacher`. Сброс с `reset: true` очищает состояние и возвращает приветствие без вызова LLM.
2. `PiClient.Run` формирует команду:
   ```text
   pi -p --no-tools --system-prompt roles/<role>.md --session-id <id> <prompt>
   ```
   Каждый этап диалога получает уникальный `sessionID` формата `letslearn-<hex>`; повторное использование ID продолжает ту же Pi-сессию. Для процесса принудительно задаётся `HOME=/root`; остальное окружение наследуется. При успешном запуске в ответ приложения попадает только `stdout`; `stderr` с предупреждениями CLI отделяется от текста модели.
3. Ответы Учителя накапливаются в `lessonTranscript`; вопросы и ответы пользователя в этот текст не копируются.
4. Метка `[HANDOFF_EXAM: ...]` запускает Экзаменатора с новым `sessionID` и полным накопленным текстом урока. Роль и текущий ID переключаются на `examiner` только после успешного получения первого вопроса; при ошибке сохраняются прежние роль и сессия, а ошибка возвращается клиенту.
5. `[EXAM_FAILED: ...]` запускает Учителя с новым `sessionID`; текст метки используется в запросе на повторное объяснение. Роль и сессия переключаются только после успешного ответа, который добавляется в транскрипт.
6. `[EXAM_PASSED]` возвращает роль `teacher`, очищает текущий `sessionID` и транскрипт; следующий ответ Учителя начинает новую Pi-сессию.

Формат меток — контракт между `roles/*.md` и регулярными выражениями/проверками в `internal/service/ask.go`. При изменении одной стороны обязательно обновите другую и проверьте все переходы.

`TutorService` один на весь процесс. Мьютекс последовательно выполняет все запросы `Ask`, а роль, `sessionID` и транскрипт являются общими для всех HTTP-клиентов. Идентификаторов пользователей и отдельных пользовательских сессий нет.

### Frontend

- `web/src/main.tsx` — монтирование React в StrictMode.
- `web/src/App.tsx` — владелец состояния сообщений, текущей роли и загрузки; обработчики отправки и сброса.
- `web/src/components/` — `Header`, `MessageList` и `ChatInput`; компоненты получают данные и callbacks через props.
- `web/src/api/tutorApi.ts` — единственная обёртка над `fetch`, всегда обращается к same-origin `/api/ask`.
- `web/src/types/chat.ts` — типы `Role`, `Message`, `AskRequest`, `AskResponse`. Значения `Role` должны совпадать со строками ролей в Go.
- `web/src/utils/index.ts` — генератор ключей сообщений `createId`.
- `web/src/App.css` и `web/src/index.css` — глобальные стили и CSS-классы компонентов.
- `web/vite.config.ts` — React-плагин и dev-proxy `/api` на `http://localhost:8086`.

Сообщения хранятся только в состоянии React и теряются при перезагрузке страницы.

## HTTP API

### `POST /api/ask`

Запрос:

```json
{
  "prompt": "Расскажи про nginx reverse proxy",
  "reset": false
}
```

Оба поля опциональны на уровне JSON-декодирования. Для новой темы frontend отправляет `{ "reset": true }` без `prompt`.

Успешный ответ:

```json
{
  "reply": "Текст ответа",
  "role": "teacher"
}
```

`role` принимает значения `teacher` или `examiner`. Некорректный JSON получает HTTP 400 без JSON-описания ошибки. Ошибка `pi` возвращается с HTTP 200 и полем `error`; `role` при этом сохраняется, `reply` может отсутствовать. Frontend учитывает именно это поведение.

## Локальная разработка

Используйте Go с поддержкой версии из `go.mod` (Go 1.25 или новее) и Node.js 22, соответствующий Docker-образам.

Для backend необходимы:

- команда `pi` в `PATH`;
- рабочая конфигурация Pi в `/root/.pi`, поскольку `HOME` жёстко задан в `cmd/api/main.go`;
- запуск из корня репозитория: пути `roles` и `./web/index.html` относительные.

Запуск backend:

```bash
make run
# эквивалентно: go run ./cmd/api
```

В `Makefile` фактически реализована только цель `run`, несмотря на остальные имена в `.PHONY`.

Запуск frontend в другом терминале:

```bash
cd web
npm ci
npm run dev
```

Vite использует свой стандартный адрес разработки (обычно `http://localhost:5173`) и проксирует `/api` на backend порта 8086.

## Сборка, проверка и тестирование

Проверки Go из корня:

```bash
gofmt -l cmd internal
go vet ./cmd/... ./internal/...
go test ./cmd/... ./internal/...
go build ./cmd/... ./internal/...
```

`gofmt -l` должен завершаться без списка файлов. Явные пакеты `./cmd/...` и `./internal/...` ограничивают проверку кодом приложения; `go test ./...` также обнаруживает Go-пакет внутри `web/node_modules`.

Проверки frontend:

```bash
cd web
npm ci                 # установка по lockfile на чистом окружении
npm run build          # tsc -b && vite build
npm run lint           # eslint .
```

Сборка создаёт игнорируемый Git-каталог `web/dist`. Для локального просмотра production-сборки предусмотрен `npm run preview`.

В репозитории сейчас нет `*_test.go`, frontend-тестов, test runner или npm-скрипта `test`. Поэтому `go test` подтверждает компиляцию пакетов, но не наличие поведенческих тестов. При добавлении Go-тестов размещайте их рядом с проверяемым пакетом и используйте существующие интерфейсы для подмены LLM/сервиса. GitHub Actions не запускает сборку, lint или тесты — выполняйте их локально до push.

Для ручной проверки основного сценария нужно пройти всю цепочку: новая тема → объяснение → переход к экзамену → три вопроса → успех или работа над ошибками. Запросы с обычным `prompt` вызывают реальный `pi` и используют его конфигурацию/историю.

## Соглашения по коду

- Основной язык пользовательских строк, системных промптов и проектной документации — русский. Сохраняйте его при изменении UI и ролей.
- Go-код форматируется `gofmt`; используются стандартные пакеты и небольшие интерфейсы на границах слоёв. Новые HTTP-модели размещайте в `internal/transport/dto`, бизнес-правила — в `service`, запуск внешних процессов — в `client`.
- TypeScript использует ES modules, двухпробельные отступы, одинарные кавычки и точки с запятой в `src`. Типы импортируются через `import type` в соответствии с `verbatimModuleSyntax`.
- Соблюдайте включённые `noUnusedLocals`, `noUnusedParameters`, `noFallthroughCasesInSwitch` и `erasableSyntaxOnly`. ESLint применяет recommended-наборы JS, TypeScript, React Hooks и React Refresh; type-aware linting не настроен.
- Компоненты объявляются функциями, props описываются локальными интерфейсами. Общее состояние чата находится в `App`; не дублируйте его в дочерних компонентах.
- Стили — обычные глобальные CSS-классы в существующих файлах. Ответы выводятся как текст с `white-space: pre-wrap`, Markdown-рендерера нет.
- Синхронно обновляйте Go DTO и `web/src/types/chat.ts` при изменении API.

## Docker и production

### Образы

Корневой `Dockerfile` собирает статический Linux-бинарник `pi-web-server` с `CGO_ENABLED=0`, затем копирует его в `node:22-slim`, глобально ставит Pi и добавляет `web/` и `roles/`. Backend слушает порт 8086.

`web/Dockerfile` выполняет `npm ci` и `npm run build` в `node:22-alpine`, затем копирует `dist` в `nginx:alpine`. `web/nginx.conf` включает SPA fallback на `index.html` и годовое immutable-кэширование `/assets/`.

Запуск через Compose:

```bash
docker compose config
docker compose up -d --build
```

Сервисы и порты на хосте:

- `pi-backend`: `127.0.0.1:8086 -> 8086`, лимит 512 MiB;
- `pi-frontend`: `127.0.0.1:3000 -> 80`, лимит 128 MiB, запускается после backend.

`/root/.pi` хоста монтируется в `/root/.pi` backend-контейнера, поэтому конфигурация и история Pi сохраняются вне образа.

Frontend использует относительный `/api/ask`, но production `web/nginx.conf` не проксирует `/api`. Внешний reverse proxy на хосте должен маршрутизировать API к backend; его конфигурация в репозиторий не входит. Dev-proxy Vite действует только во время `npm run dev`.

### GitHub Actions

`.github/workflows/deploy.yml` запускается при push в `main`:

1. `dorny/paths-filter` разделяет изменения backend (`cmd`, `internal`, `roles`, Go/Docker-файлы), frontend (`web`) и Compose.
2. При наличии relevant-изменений `appleboy/ssh-action` подключается к VPS с секретами `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`.
3. На сервере выполняется переход в `/opt/pi-web`, `git fetch origin main`, `git reset --hard origin/main`, выборочный `docker-compose up -d --build` и `docker image prune -f`.

Workflow напрямую использует standalone `docker-compose`. Backend-only сборка вызывает сервис `pi-backend`, frontend-сборка — `pi-frontend`; при изменении имён в Compose их нужно синхронно менять в workflow.

## Безопасность и ограничения

- В HTTP API нет аутентификации, авторизации и изоляции пользователей. Общее состояние сервиса означает, что клиенты могут влиять на один и тот же урок; учитывайте это перед публикацией сервиса и при изменении модели сессий.
- `/root/.pi` может содержать учётные данные провайдеров и историю диалогов. Не добавляйте этот каталог в репозиторий, образы, логи или ответы API.
- При ошибке `PiClient` возвращает stdout и stderr для диагностики, а handler включает текст ошибки в JSON. При изменении обработки ошибок не раскрывайте секреты и внутреннюю конфигурацию клиенту.
- Порты Compose опубликованы только на loopback. Сохраняйте ограничения внешнего доступа при изменении сетевой конфигурации.
- `--no-tools` отключает инструменты Pi; сохраняйте этот флаг, если меняете вызов CLI, чтобы промпт не получил возможности агента с доступом к системе.
- Состояние `TutorService` находится в памяти и сбрасывается при перезапуске процесса. Файлы Pi в смонтированном `/root/.pi` при этом сохраняются.
