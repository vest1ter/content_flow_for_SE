# ContentFlow AI

[![Проверки gateway](https://github.com/vest1ter/content_flow_for_SE/actions/workflows/checks.yml/badge.svg?branch=lab-5)](https://github.com/vest1ter/content_flow_for_SE/actions/workflows/checks.yml)

## Материалы лабораторной 5

**Вариант 1А · CR-1 · FR-8 / US-9 · Автор: Мякишев Владислав (`vest1ter`)**

| Материал | Ссылка |
|---|---|
| Запрос на изменение | [CR-1 / issue #15](https://github.com/vest1ter/content_flow_for_SE/issues/15) |
| Влияние, два решения и критерии приёмки | [02-validation.md](docs/02-validation.md) |
| Схема компонентов и реальные файлы | [03-architecture.md](docs/03-architecture.md) |
| Проверки и ожидаемые результаты | [04-testing.md](docs/04-testing.md) |
| Автоматические проверки PR | [GitHub Actions](https://github.com/vest1ter/content_flow_for_SE/actions) |

Изменение: пустое описание поста получает HTTP 400 с понятным сообщением до обращения к сервисам. Профиль чужого бизнеса не выдаётся для генерации. Изменения проходят через pull request в `main`.

Сервис генерации маркетингового контента для малого бизнеса с помощью LLM. Пользователь один раз описывает свой бизнес (сфера, регион, стиль общения), а сервис:

- пишет пост под цель (продажи, вовлечённость, узнаваемость) и тон;
- составляет контент-план на N дней;
- находит самые просматриваемые посты Telegram-канала и пишет новый пост по их мотивам.

Архитектура: React → API Gateway (Go, REST) → gRPC-сервисы на Python (auth, business, content) + PostgreSQL, Redis, RabbitMQ, MinIO. Подробности — в [docs/00-project.md](docs/00-project.md).

## Документация

| Документ | Содержание |
|---|---|
| [docs/00-project.md](docs/00-project.md) | Паспорт, структура, карта функций, журнал запуска, план на семестр |
| [docs/01-requirements.md](docs/01-requirements.md) | Требования FR/NFR, пользовательские сценарии, модели системы ([диаграммы](docs/diagrams/)) |
| [docs/legacy/](docs/legacy/) | Исходная документация команды: REST и gRPC API, сеть Docker |
| [docs/pm/](docs/pm/) | Презентация продукта и фич-лист |
| [CHANGELOG.md](CHANGELOG.md) | История изменений |

## Статус требований

Обновляется в каждой лабораторной работе. Подробности и признаки выполнения — в [docs/01-requirements.md](docs/01-requirements.md).

| ID | Требование | Приоритет | Состояние |
|---|---|---|---|
| FR-1 | Регистрация по email с подтверждением кодом | Обязательно | проверено API, ЛР6 |
| FR-2 | Вход по email и паролю, продление сессии | Обязательно | частично: вход по имени пользователя ещё разрешён |
| FR-3 | Восстановление пароля по коду из письма | Обязательно | проверено API, ЛР6 |
| FR-4 | Создание, редактирование, удаление бизнеса (не больше 2) | Обязательно | проверено API, ЛР6 |
| FR-5 | Переключение активного бизнеса | Обязательно | проверено API, ЛР6 |
| FR-6 | Популярные посты Telegram-канала за период | Обязательно | проверено API, ЛР6 |
| FR-7 | Генерация поста по выбранным популярным постам | Обязательно | проверено API, ЛР6 |
| FR-8 | Генерация поста для бизнеса по описанию, цели и тону | Обязательно | проверено API, ЛР6 |
| FR-9 | Генерация, редактирование и сохранение контент-плана | Обязательно | проверено API, ЛР6 |
| FR-10 | История постов и контент-планов | Желательно | доработать |
| NFR-1 | Chrome/Firefox, ширина от 1280 px; Docker Compose на Linux/Windows/macOS | — | проверить |
| NFR-2 | Генерация поста ≤ 30 с, операции без LLM ≤ 1 с | — | проверить |
| NFR-3 | bcrypt, сроки жизни токенов, 401 без токена, секреты не в логах | — | нарушено (секреты в логах) |
| NFR-4 | Ключи только в `.env`, вне репозитория | — | выполняется |
| NFR-5 | Запуск ≤ 5 команд без внешних ключей, smoke-тест проходит | — | выполняется |

## Запуск

### Предварительные требования

| Инструмент | Версия, на которой проверено |
|---|---|
| Docker Engine | 27.2 |
| Docker Compose | v2.29 |
| Git | 2.39 |
| Python (только для проверки) | 3.10+ (проверено на 3.13) |

Свободные порты по умолчанию: 3000, 8080, 5432–5434, 5672, 15672, 6379, 9000, 9001. gRPC-сервисы доступны только внутри сети Compose. Если порт занят, поменяйте его в `.env` до запуска (например, `API_GATEWAY_PORT=8081`: фронтенд и `smoke_test.py` подхватят новый порт). Около 5 ГБ места под образы.

Версии зафиксированы: Python-сервисы — `poetry.lock` (Python 3.13 в образах), API Gateway — `go.sum` (Go 1.25 в образе сборки, `go 1.24.5` в `go.mod`), фронтенд — `package-lock.json` (Node 22 в образе сборки), образы инфраструктуры — точные теги в `docker-compose.yaml`.

### Установка и запуск

```bash
git clone https://github.com/vest1ter/content_flow_for_SE.git contentflow && cd contentflow
cp .env.example .env
docker compose run --build --rm -T tests
docker compose up --build app
```

Первая сборка занимает 5–15 минут (скачивание образов и зависимостей). После запуска:

- интерфейс — http://localhost:3000
- REST API — http://localhost:8080/api/v1
- RabbitMQ — http://localhost:15672, MinIO — http://localhost:9001

Остановка: `docker compose down` (с удалением данных: `docker compose down -v`).

### Демо-режим и внешние сервисы

По умолчанию `.env.example` включает демо-режим, чтобы проект запускался без ключей:

| Переменная | Демо | Реальный режим |
|---|---|---|
| `APP_CONFIG__ML__MOCK` | `true`: тексты генерирует заглушка `MockLLMClient` | `false` + ключ `APP_CONFIG__ML__OPENROUTER_API_KEY` с https://openrouter.ai/keys |
| `APP_CONFIG__TELEGRAM__MOCK` | `true`: анализ канала возвращает тестовые посты | `false` + `API_ID`/`API_HASH` с https://my.telegram.org (нужна авторизованная сессия, см. issues) |
| `RABBITMQ_CONFIG__SMTP__MODE` | `console`: код подтверждения пишется в лог | `smtp` + данные SMTP (для Gmail — пароль приложения) |

В PowerShell вместо `cp` можно выполнить `Copy-Item .env.example .env`. Команда `tests` печатает результаты Go и JavaScript и завершается сама; код 0 означает успех. `app` запускает интерфейс и все необходимые сервисы, остаётся работать до Ctrl+C. Для фонового запуска: `docker compose up -d --build app`. Подготовка данных, полная проверка FR-1–FR-9 и остановка описаны в [docs/05-deployment.md](docs/05-deployment.md).

Код подтверждения email в демо-режиме:

```bash
docker compose logs rabbit_worker | grep verification_code
```

### Проверка работоспособности

`python scripts/smoke_test.py` проходит основной сценарий через REST API:

1. регистрирует пользователя и подтверждает email кодом из лога `rabbit_worker`;
2. создаёт бизнес;
3. генерирует пост для бизнеса;
4. проверяет, что запрос без токена получает 401.

Ожидаемый вывод заканчивается строкой `Проверка пройдена.` Вручную то же самое: открыть http://localhost:3000 → «Регистрация» → ввести код из лога → «Добавить бизнес» → «Создать пост».

### Протокол проверки запуска

| Дата | ОС | Кто проверял | Способ | Результат |
|---|---|---|---|---|
| 2026-11-02 | Windows 10 Pro 22H2 (build 19045), Docker Desktop 27.2.0, Compose v2.29.2, Python 3.13.5 | Павел Григорьев | `cp .env.example .env` (порт gateway изменён на 8081 — 8080 занят), `docker compose up -d --build`, `python scripts/smoke_test.py` | Все 13 контейнеров запущены, smoke-тест пройден; UI открывается на http://localhost:3000 |
| 2026-11-03 | Windows 11 Pro 25H2 (build 26200), Docker Desktop (Engine 29.8.0), Compose v5.5.1, Python 3.14.3 | Владислав Мякишев | Чистый `git clone`, `git checkout lab-1`, `cp .env.example .env`, `docker compose up -d --build`, `python scripts/smoke_test.py` | Smoke-тест пройден |

При следующей проверке (другая машина или чистая ВМ) добавить строку в таблицу.

## Работа с репозиторием

- Каждая лабораторная работа — ветка `lab-N`, слияние в `main` только через pull request, на итоговый коммит ставится тег `lab-N`.
- Идентификаторы: FR-n, NFR-n, US-n (требования и сценарии), CR-n (запросы на изменение), T-n (тесты). Указываются в коммитах, issues и PR.
- Метки issues: `review`, `bug`, `change-request`, `question`. Настройка меток, защиты `main` и стартовых issues: `REPO=owner/name bash scripts/github_setup.sh`.

### Синхронизация с исходным репозиторием

Проект начат от https://github.com/vest1ter/content_flow_for_SE (ветка `master`). Чтобы забрать изменения оттуда:

```bash
git remote add upstream https://github.com/vest1ter/content_flow_for_SE.git   # один раз
git fetch upstream
git checkout -b sync-upstream main
git merge upstream/master        # код в upstream лежит в корне, у нас — в src/: конфликты переноса решаются вручную
```

Изменения вливаются в `main` через pull request, как и любые другие.

## Проверки ЛР5 и ЛР6

[CR-1 и анализ влияния](docs/02-validation.md) · [Архитектура](docs/03-architecture.md) · [Протокол и таблица FR](docs/04-testing.md) · [Выпуск и демонстрация](docs/05-deployment.md).

Локальная проверка 2026-12-10: 19 случаев Go и 4 проверки JavaScript; 49 проверок API в демо-режиме. Ручные проверки редактора и буфера обмена, реальные внешние API и результаты удалённого CI фиксируются отдельно.

## Проверки контракта активного бизнеса

Из корня репозитория с Go 1.25 выполните команды ниже. Тесты вызывают HTTP-маршрут через `httptest` и используют заглушку business-service. Последняя команда проверяет сборку gateway и помещает результат в кеш Go.

```sh
cd src/api-gateway
go mod download
go test -v ./...
go build ./...
```

[Контракт US-6 / FR-5](docs/interface-contract.md) · [Workflow для PR в main](.github/workflows/checks.yml)

## Лицензия

[MIT](LICENSE)
