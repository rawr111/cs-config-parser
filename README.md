# CS Config Parser

Парсер сайта с поддержкой конфигурации через Viper, переменные окружения и JSON файлы.

## Возможности

- Парсинг сайтов по расписанию (cron-режим)
- Конфигурация через JSON файл и переменные окружения
- Настраиваемые CSS селекторы
- Логирование с различными уровнями
- Graceful shutdown
- Retry механизм для HTTP запросов

## Установка

1. Клонируйте репозиторий
2. Установите зависимости:
   ```bash
   go mod tidy
   ```

## Конфигурация

### JSON конфигурация

Создайте файл `config.json` в корне проекта:

```json
{
  "parser": {
    "url": "https://example.com",
    "interval": "1h",
    "selectors": {
      "title": ".product-title",
      "price": ".price"
    }
  }
}
```

### Переменные окружения

Скопируйте `env.example` в `.env` и настройте:

```bash
cp env.example .env
```

Основные переменные:
- `PARSER_URL` - URL сайта для парсинга
- `PARSER_INTERVAL` - интервал парсинга (например, "1h", "30m")
- `PARSER_SELECTORS_TITLE` - CSS селектор для заголовка
- `PARSER_SELECTORS_PRICE` - CSS селектор для цены

## Запуск

```bash
# Запуск с JSON конфигурацией
go run cmd/main.go

# Запуск с переменными окружения
PARSER_URL=https://example.com PARSER_INTERVAL=30m go run cmd/main.go
```

## Структура проекта

```
.
├── cmd/
│   └── main.go              # Точка входа
├── internal/
│   ├── config/
│   │   └── config.go        # Конфигурация и Viper
│   ├── parser/
│   │   └── parser.go        # Логика парсера
│   └── logger/
│       └── logger.go        # Настройка логирования
├── config.json              # JSON конфигурация
├── env.example              # Пример переменных окружения
└── go.mod                   # Go модули
```

## Настройка cron

Для запуска через cron добавьте в crontab:

```bash
# Парсинг каждый час
0 * * * * /path/to/cs-config-parser

# Парсинг каждые 30 минут
*/30 * * * * /path/to/cs-config-parser
```

## Разработка

Для добавления новых селекторов или полей парсинга:

1. Обновите структуру `ParsedData` в `internal/parser/parser.go`
2. Добавьте соответствующие селекторы в `config.json`
3. Реализуйте логику парсинга в методе `Parse()`
