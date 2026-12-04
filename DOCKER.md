# Запуск проекта в Docker

1. Создайте `.env` на основе `.env.example` и укажите в `TODOLIST_TOKEN` токен Telegram-бота:

   ```sh
   cp .env.example .env
   ```

2. Соберите образ и запустите бота, PostgreSQL и Redis:

   ```sh
   docker compose up --build -d
   ```

3. Посмотрите логи бота:

   ```sh
   docker compose logs -f bot
   ```

Остановить контейнеры можно командой `docker compose down`. Данные PostgreSQL сохраняются в Docker volume `postgres_data` и переживают остановку контейнеров. Команда `docker compose down -v` удалит volume вместе с данными.

PostgreSQL при первом создании volume выполняет SQL-файлы из `app/migrations` по порядку. Если volume уже был и в базе ещё нет таблицы `tasks`, удалите volume командой `docker compose down -v`, затем повторите запуск. Это удалит сохранённые данные PostgreSQL.

Compose использует учётные данные PostgreSQL для локальной разработки: пользователь `todolist`, пароль `todolist_dev`, база `todolist`. Не используйте этот пароль для публичного сервера.
