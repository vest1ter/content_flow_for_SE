# Получение активного бизнеса

В сценарии US-6 пользователь выбирает бизнес, а интерфейс узнаёт, для какого профиля открывать форму генерации. Чтение текущего выбора относится к FR-5. Вызов выполняет метод фронтенда `getActiveBusiness`. [Сценарий US-6](01-requirements.md#us-6-переключение-между-бизнесами-fr-5) · [Клиент](../src/frontend/src/api/businessService.js) · [Маршрут](../src/api-gateway/internal/controller/http.go) · [Обработчик handleGetActiveBusiness](../src/api-gateway/internal/controller/handlers.go)

## Запрос

`GET /api/v1/business/active`. Параметров пути, строки запроса и тела нет. Обязателен строковый заголовок `Authorization: Bearer <access_token>`. Используйте действующий access-токен вошедшего пользователя. Для успешного примера у него должен быть выбран активный бизнес. URL ниже предполагает порт gateway 8080 из шаблона окружения.

## Пример 1. Активный профиль

В PowerShell переменная окружения `ACCESS_TOKEN` содержит токен пользователя из ответа входа. Для пользователя с активной «Кофейней Acme» вызов выглядит так.

```powershell
curl.exe -i -H "Authorization: Bearer $env:ACCESS_TOKEN" http://localhost:8080/api/v1/business/active
```

Ожидается HTTP 200 и JSON с объектом `business`. Ниже пример данных. Идентификаторы и время зависят от записи. Строковые поля включают идентификаторы, описание, свойства профиля и логотип. Поле `is_active` логическое, поля времени целочисленные. Имена `decriprion` и `update_at` соответствуют текущим JSON-тегам. [Модель ответа](../src/api-gateway/internal/domain/response.go)

```json
{"business":{"id":"cde59fb4-8340-4f4a-b8f9-a45868c7be49","user_id":"be393eef-0805-4cb1-9f45-f32a752a87bb","name":"Кофейня Acme","industry":"Кофейня","audience_reach":"","region":"Москва","decriprion":"Кофе с собой","logo_url":"","logo_base64":"","communication_style":"friendly","is_active":true,"created_at":1793606400,"update_at":1793606400}}
```

## Пример 2. Пропущен заголовок

```powershell
curl.exe -i http://localhost:8080/api/v1/business/active
```

Ожидается HTTP 401 и JSON `{"error":"missing Authorization header"}`. Gateway отвечает до обращения к business-service. Отдельный случай — пользователь вошёл, но активного профиля нет. Business-service возвращает gRPC `NOT_FOUND`, который текущий gateway преобразует в HTTP 500. [Сервис](../src/business_service/server.py) · [Обработчик](../src/api-gateway/internal/controller/handlers.go)
