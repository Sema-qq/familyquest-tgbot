# FamilyQuest Telegram Bot

Временный Telegram-клиент для FamilyQuest API.

## Запуск

Переменные окружения:

```text
TELEGRAM_BOT_TOKEN=<token from BotFather>
FAMILYQUEST_API_URL=http://localhost:8080
FAMILYQUEST_HTTP_TIMEOUT=10s
```

Запуск:

```bash
TELEGRAM_BOT_TOKEN=<token> \
FAMILYQUEST_API_URL=http://localhost:8080 \
go run ./cmd
```

Бот использует long polling. Пользовательские JWT и состояние диалогов хранятся только в памяти и очищаются при перезапуске.

Для запуска из GoLand переменные задаются в Environment variables конфигурации запуска пакета `cmd`. Файл `.env` исключён из Git.
