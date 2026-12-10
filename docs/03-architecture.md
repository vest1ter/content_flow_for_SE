# Архитектура ContentFlow AI

## Генерация поста и изменение CR-1

```mermaid
flowchart LR
  U[Пользователь] --> UI[React GeneratePostPage]
  UI --> GW[HTTP gateway handleGenerateBusinessPost]
  API[Прямой HTTP клиент] --> GW
  GW --> V{CR-1 описание после TrimSpace}
  V -->|пусто| E[HTTP 400 без вызова сервисов]
  V -->|есть| B[business-service GetBusiness]
  B --> DBB[(PostgreSQL business)]
  B --> C[content-service GenerateBusinessPost]
  C --> L[MockLLMClient или OpenRouter]
  C --> DBC[(PostgreSQL content)]
  C --> R[Gateway перевод gRPC статуса в HTTP]
  R --> UI
```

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
