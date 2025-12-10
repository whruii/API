# Task Tracker API

## Описание

RESTful API для управления задачами и списком дел с полным набором CRUD-операций, уведомлениями и фильтрацией.

Основные возможности:

*  Управление задачами (создание, просмотр, обновление, удаление)
*  Многопользовательская система с аутентификацией
*  Отслеживание статуса выполнения задач
*  Уведомления о просроченных и предстоящих задачах
*  Категоризация задач по типу и приоритету
*  Получение статистики по задачам

---

## Эндпоинты

### Аутентификация (`/api/v1/auth`)

Действие | Метод | URL | Описание  
---|---|---|---  
Регистрация | `POST` | `/api/v1/auth/register` | Создать нового пользователя  
Вход | `POST` | `/api/v1/auth/login` | Авторизация пользователя  

### Задачи (`/api/v1/tasks`)

Действие | Метод | URL | Описание  
---|---|---|---  
Получить все задачи | `GET` | `/api/v1/tasks?username=<имя>` | Список всех задач пользователя  
Создать задачу | `POST` | `/api/v1/tasks?username=<имя>` | Добавить новую задачу  
Обновить статус | `PUT` | `/api/v1/tasks/:id/status?username=<имя>` | Изменить статус задачи  

### Уведомления (`/api/v1/notifications`)

Действие | Метод | URL | Описание  
---|---|---|---  
Получить уведомления | `GET` | `/api/v1/notifications?username=<имя>` | Просроченные/предстоящие задачи  

---

## Примеры использования

### Регистрация пользователя
```bash
curl -X POST http://localhost:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "ivan",
    "password": "secret123"
  }'
```

### Вход в систему
```bash
curl -X POST http://localhost:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "ivan",
    "password": "secret123"
  }'
```

### Создание задачи
```bash
curl -X POST "http://localhost:3000/api/v1/tasks/?username=ivan" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Купить продукты",
    "category": "покупки",
    "priority": "высокий",
    "deadline": "2024-12-15T00:00:00Z"
  }'
```

### Получение всех задач
```bash
curl "http://localhost:3000/api/v1/tasks/?username=ivan"
```

### Обновление статуса задачи
```bash
curl -X PUT "http://localhost:3000/api/v1/tasks/1/status?username=ivan" \
  -H "Content-Type: application/json" \
  -d '{"status": "выполняется"}'
```

### Получение уведомлений
```bash
curl "http://localhost:3000/api/v1/notifications?username=ivan"
```

---


## Модели данных

### Пользователь (User)
```json
{
  "username": "string",
  "password": "string",
  "tasks": [],
  "next_id": "number"
}
```

### Задача (Task)
```json
{
  "id": "number",
  "title": "string",
  "category": "string",
  "status": "string",
  "created_at": "datetime",
  "deadline": "datetime",
  "priority": "string"
}
```

### Категории задач
- `работа` - Рабочие задачи
- `покупки` - Покупки и шопинг
- `дела по дому` - Домашние обязанности
- `встречи` - Встречи и мероприятия

### Приоритеты
- `низкий` - Низкий приоритет
- `средний` - Средний приоритет  
- `высокий` - Высокий приоритет

### Статусы выполнения
- `в ожидании` - Задача ожидает выполнения
- `выполняется` - Задача в процессе выполнения
- `завершена` - Задача завершена

---

## Установка и запуск

1. **Клонирование репозитория**
```bash
git clone <repository-url>
cd task-tracker-api
```

2. **Установка зависимостей**
```bash
go mod download
```

3. **Запуск сервера**
```bash
go run cmd/server/main.go
```

4. **Проверка работы**
```bash
curl http://localhost:3000/api/v1/tasks/?username=test
```

Сервер будет доступен по адресу: `http://localhost:3000`

---

## Конфигурация

Порт сервера по умолчанию: `3000`

Для изменения порта отредактируйте строку в `cmd/server/main.go`:
```go
port := ":3000" 
```

---

## Хранение данных

Данные пользователей хранятся в файле `users.json` в формате JSON. Файл создается автоматически при первом запуске и обновляется при каждом изменении данных.

---

## Зависимости

- [Fiber](https://github.com/gofiber/fiber) - Веб-фреймворк для Go
- Стандартная библиотека Go

---

## Лицензия

MIT