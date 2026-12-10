# ContentFlow AI

[![CI](https://github.com/vest1ter/content_flow_for_SE/actions/workflows/checks.yml/badge.svg?branch=lab-6)](https://github.com/vest1ter/content_flow_for_SE/actions/workflows/checks.yml)
[![License MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Сервис генерации маркетингового контента для малого бизнеса: посты для выбранного бизнеса, контент-планы и публикации по мотивам популярных постов Telegram. Демонстрационный режим работает без внешних API-ключей.

**ЛР5 и ЛР6 · Мякишев Владислав Дмитриевич · GitHub: `vest1ter`**

## Материалы для защиты

| Работа | Результат | Задачи и обсуждение |
|---|---|---|
| ЛР1 — запуск | [Паспорт проекта](docs/00-project.md) | [PR #11](https://github.com/vest1ter/content_flow_for_SE/pull/11) |
| ЛР2 — требования | [FR, NFR и пользовательские сценарии](docs/01-requirements.md) | [PR #12](https://github.com/vest1ter/content_flow_for_SE/pull/12) |
| ЛР3 — контракт | [Контракт FR-5 / US-6](docs/interface-contract.md) | [PR #13](https://github.com/vest1ter/content_flow_for_SE/pull/13) |
| ЛР4 — CI | [Workflow](.github/workflows/checks.yml) | [PR #14](https://github.com/vest1ter/content_flow_for_SE/pull/14) |
| **ЛР5 — архитектура и реализация** | [Разбор CR-1](docs/02-validation.md) · [Схема](docs/03-architecture.md) · [Проверки](docs/04-testing.md) | [Issue #15](https://github.com/vest1ter/content_flow_for_SE/issues/15) · [PR #16](https://github.com/vest1ter/content_flow_for_SE/pull/16) |
| **ЛР6 — выпуск** | [Матрица FR](docs/04-testing.md) · [Развёртывание](docs/05-deployment.md) | [Issue #17](https://github.com/vest1ter/content_flow_for_SE/issues/17) · [PR ЛР6](https://github.com/vest1ter/content_flow_for_SE/pulls?q=is%3Apr+head%3Alab-6) |

[Порядок показа материалов на GitHub](docs/06-github-demo.md) · [GitHub Actions](https://github.com/vest1ter/content_flow_for_SE/actions) · [История изменений](CHANGELOG.md)

## ЛР5 — CR-1

**Вариант 1А, FR-8 / US-9.** Уточнено правило обязательного описания поста. Пустое поле и строка из пробелов получают HTTP 400 `Описание поста обязательно` до вызова сервисов; профиль чужого бизнеса не выдаётся для генерации. В разборе сравниваются два решения, схема связывает компоненты с реальными файлами, критерии сопоставлены с HTTP-тестами.

## ЛР6 — контейнерные проверки и выпуск

Один `docker-compose.yaml` описывает два режима: `tests` выполняет автоматические проверки и завершается, `app` запускает приложение со всеми зависимостями. В Actions используется та же команда Compose. Дополнительная проверка `go build ./...` из ЛР4 сохранена.

Текущий набор: **22 случая Go и 4 проверки JavaScript**. Для локального кандидата `1d3208c` отдельно зафиксированы **23 автотеста из чистой копии и 49 проверок API** в mock-режиме. После аудита добавлены три случая FR-2, запрещающие вход по имени пользователя. Актуальный результат последнего коммита доступен в Checks соответствующего PR; подробный вывод сохраняется артефактом Actions.

## Статус функциональных требований

Подробные входные данные, ожидаемые результаты и границы доказательства — в [матрице проверок](docs/04-testing.md). Отметка API не означает ручную проверку всех экранов.

| ID | Возможность | Подтверждение |
|---|---|---|
| FR-1 | Регистрация и подтверждение email | API-прогон; JavaScript-регрессия перехода к подтверждению |
| FR-2 | Вход по email и обновление сессии | API email/refresh; T-20–T-22 запрещают nickname; JavaScript проверяет повтор запроса |
| FR-3 | Восстановление пароля | API: код, смена пароля, отказ старого и вход с новым |
| FR-4 | До двух бизнесов, изменение и удаление | API: CRUD, отказ третьего с 409, повторное чтение данных |
| FR-5 | Активный бизнес | API set/get; восстановление выбора в браузере требует ручного прогона |
| FR-6 | Популярные посты Telegram | Mock API: до пяти публикаций, сортировка просмотров |
| FR-7 | Новый пост по выбранным публикациям | Mock API: генерация непустого результата |
| FR-8 | Пост для бизнеса | API; T-3–T-12: успех, ошибки, отсутствие вызовов при пустом вводе |
| FR-9 | Контент-план и сохранение правок | API: даты, число идей, редактирование/удаление/добавление, повторный GET |
| FR-10 | История на разных устройствах | Желательное требование, в обязательный объём не включено |

## Запуск

На компьютере проверяющего достаточно Git и Docker с Compose v2. Docker Desktop должен использовать Linux containers. Порты по умолчанию: UI `3000`, REST API `8080`, инфраструктура — согласно `.env.example`. При конфликте измените `*_PORT` в `.env` перед сборкой.

```sh
git clone https://github.com/vest1ter/content_flow_for_SE.git contentflow && cd contentflow
cp .env.example .env
docker compose run --build --rm -T tests
docker compose up --build app
```

В PowerShell для копирования: `Copy-Item .env.example .env`. После слияния выпуска преподаватель может выбрать итоговую версию через `git switch --detach <SHA>` или тег `lab-6`, когда он опубликован.

- Интерфейс: http://localhost:3000.
- REST API: http://localhost:8080/api/v1; запрос к `/business` без токена возвращает 401.
- `tests`: печатает число случаев Go и результаты JavaScript; код 0 означает успех, ненулевой — ошибку.
- Остановка: `docker compose down`.

Подготовка демо-данных, повторяемая проверка API, получение кода подтверждения и проверка итогового SHA описаны в [05-deployment.md](docs/05-deployment.md).

## Архитектура и ограничения

React → API Gateway (Go/Echo, REST) → Python gRPC-сервисы auth, business и content. Хранение: PostgreSQL, Redis, MinIO; доставка писем: RabbitMQ и worker. [Схема компонентов](docs/03-architecture.md) · [Исходные API-материалы](docs/legacy/).

Демо-прогон не проверяет реальные OpenRouter, Telegram и SMTP, все комбинации ОС/браузеров и буфер обмена. Известная проблема логирования секретов отслеживается в [issue #2](https://github.com/vest1ter/content_flow_for_SE/issues/2). Статус окончательного выпуска, ревью и тегов отражён в [issue #17](https://github.com/vest1ter/content_flow_for_SE/issues/17).

## Команда и лицензия

Мякишев Владислав Дмитриевич (`vest1ter`) — backend, интеграция, ЛР5/ЛР6. Григорьев Павел Алексеевич — ML; результаты ЛР1–ЛР4 сохранены в истории PR. Подробное распределение ролей — в [паспорте](docs/00-project.md).

[MIT](LICENSE)
