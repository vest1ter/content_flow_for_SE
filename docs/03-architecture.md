# Архитектура ContentFlow AI

## Генерация поста и изменение CR-1

```mermaid
flowchart LR
  U[Пользователь] --> UI[React GeneratePostPage]
  UI --> GW[API Gateway handleGenerateBusinessPost]
  API[Прямой HTTP клиент] --> GW
  GW -->|GetBusiness| B[business-service]
  B --> DBB[(PostgreSQL business)]
  GW -->|После проверки профиля GenerateBusinessPost| C[content-service]
  C --> L[MockLLMClient или OpenRouter]
  C --> DBC[(PostgreSQL content)]
  C -->|Ответ или gRPC ошибка| GW
  GW -->|JSON и HTTP статус| UI
```

CR-1: gateway отклоняет пустое описание с HTTP 400 до любого RPC; business-service проверяет владельца перед возвратом профиля. Оба RPC вызывает gateway.

Исходник: [cr-1-generation.mmd](diagrams/cr-1-generation.mmd).

| Компонент | Реальный файл и функция | Влияние CR-1 |
|---|---|---|
| Форма | `src/frontend/src/pages/Posts/GeneratePostPage.jsx` | Отправляет описание, цель и тон; существующая форма |
| HTTP-маршрут | `src/api-gateway/internal/controller/http.go`, `configureRoutes` | POST `/api/v1/content/generate_post/:id` |
| Gateway | `src/api-gateway/internal/controller/handlers.go`, `handleGenerateBusinessPost` | Нормализация описания, ранний отказ, перевод статусов |
| Профиль бизнеса | `src/business_service/server.py`, `GetBusiness` | Предоставляет данные бизнеса; недопустимый бизнес прерывает генерацию |
| Генерация | `src/content_service/server.py`, `GenerateBusinessPost` | Существующая проверка, вызов ML и сохранение |
| ML | `src/content_service/ML/ml_core/pipelines/content_generation.py`, `generate_single_post` | Генерирует текст; в демо-режиме без внешнего API |
| Хранение | `src/content_service/database/database_functions.py`, `add_generated_post_to_db` | Не вызывается, если HTTP-запрос отвергнут до RPC |

Автотесты gateway заменяют business/content-клиентов контролируемыми
заглушками. Они проверяют HTTP-ответ и число вызовов зависимостей, но сами
по себе не доказывают работу PostgreSQL, ML, React или реальной проверки
владельца в business-service. Эти границы проверяются при выпуске ЛР6.
