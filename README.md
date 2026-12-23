# ReMath Delivery

Учебный проект на Go для отправки студентам напоминаний по электронной почте. Письма попадают в тестовый почтовый ящик Mailpit.

## Как работает проект

1. Reminder сохраняет напоминание в PostgreSQL (`reminder_db`).
2. Когда наступает время отправки, Reminder публикует ID напоминания в топике Kafka `reminder.dispatch_requested`.
3. Delivery получает сообщение и вызывает метод `CheckDispatch` сервиса Reminder по gRPC.
4. Reminder проверяет статус напоминания и настройки студента. Настройки хранятся в PostgreSQL и кэшируются в Redis на 10 минут. При изменении настроек запись в кэше удаляется.
5. Если отправка разрешена, Delivery отправляет письмо через SMTP в Mailpit. Результат сохраняется в PostgreSQL (`delivery_db`).

## Запуск

Для запуска нужен Docker с Docker Compose. В корне проекта выполните

```sh
docker compose up -d --build
docker compose ps -a
```

Дождитесь статуса `healthy` у `reminder` и `delivery`. Контейнер `kafka-init` создаёт топик и завершается со статусом `Exited (0)`.

При первом запуске PostgreSQL создаёт обе базы данных. Учётные данные в конфигурации предназначены только для локального запуска.

| Интерфейс | Адрес |
| --- | --- |
| Swagger UI | http://localhost:8080 |
| Kafka UI | http://localhost:8083 |
| RedisInsight | http://localhost:5540 |
| Mailpit | http://localhost:8025 |

## Ручки

В Swagger UI выберите Reminder или Delivery в списке Select a definition.

| Сервис | Метод | Путь | Назначение |
| --- | --- | --- | --- |
| Reminder (8081) | POST | `/reminders` | Создать напоминание |
| Reminder (8081) | DELETE | `/reminders/{id}` | Отменить напоминание |
| Reminder (8081) | PUT | `/users/{id}/settings` | Изменить настройки уведомлений студента |
| Delivery (8082) | GET | `/reminders/{id}/delivery` | Получить результат отправки по ID напоминания |