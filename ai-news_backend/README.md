# ai-news-backend

Backend для проекта [ai-news](https://github.com/aochiza/ai-news) — REST API для регистрации пользователей, хранения новостей, лайков и комментариев.

## Стек

- **Go 1.23** + **Gin** — HTTP-фреймворк
- **PostgreSQL 16** — база данных
- **JWT** — авторизация (`golang-jwt/jwt`)
- **bcrypt** — хэширование паролей
- **Docker Compose** — запуск PostgreSQL локально

## Быстрый старт

### 1. Запустить PostgreSQL

```bash
docker-compose up -d
```

### 2. Настроить переменные окружения

Скопировать `.env` и поправить при необходимости


### 3. Запустить сервер

```bash
go run ./cmd/api
```

Сервер поднимется на `http://localhost:8080`.

---

## API

### Авторизация

| Метод | Путь | Описание |
|-------|------|----------|
| `POST` | `/api/auth/register` | Регистрация |
| `POST` | `/api/auth/login` | Вход, возвращает JWT |
| `GET` | `/api/me` | Текущий пользователь (🔒) |

**Регистрация:**
```json
POST /api/auth/register
{
  "username": "john",
  "email": "john@example.com",
  "password": "secret123",
  "interests": ["tech", "science"]
}
```

**Вход:**
```json
POST /api/auth/login
{
  "email": "john@example.com",
  "password": "secret123"
}
```
Ответ: `{ "token": "<JWT>", "user": { ... } }`

Токен передаётся в заголовке: `Authorization: Bearer <token>`

---

### Новости (Posts)

| Метод | Путь | Auth | Описание |
|-------|------|------|----------|
| `GET` | `/api/posts` | — | Лента новостей |
| `GET` | `/api/posts/trending` | — | Трендовые |
| `GET` | `/api/posts/:id` | — | Одна новость |
| `POST` | `/api/posts/save` | — | Сохранить новость (для AI-генератора) |
| `POST` | `/api/posts/:id/like` | 🔒 | Лайк / снять лайк |
| `GET` | `/api/posts/liked/me` | 🔒 | Лайкнутые текущим пользователем |
| `GET` | `/api/posts/recommended` | 🔒 | Персональные рекомендации |

Параметры `GET /api/posts`:

| Параметр | Значения | По умолчанию |
|----------|----------|--------------|
| `page` | число | `1` |
| `limit` | 1–100 | `20` |
| `sort` | `popular` / `recent` | `popular` |

---

### Комментарии

| Метод | Путь | Auth | Описание |
|-------|------|------|----------|
| `GET` | `/api/posts/:id/comments` | — | Список комментариев |
| `POST` | `/api/posts/:id/comments` | 🔒 | Создать комментарий |
| `PUT` | `/api/comments/:id` | 🔒 | Редактировать |
| `DELETE` | `/api/comments/:id` | 🔒 | Удалить |

---

### Профиль

| Метод | Путь | Auth | Описание |
|-------|------|------|----------|
| `GET` | `/api/user/profile` | 🔒 | Получить профиль |
| `PUT` | `/api/user/profile` | 🔒 | Обновить профиль / интересы |
| `POST` | `/api/user/change-password` | 🔒 | Сменить пароль |

---

## Структура проекта

```
ai-news-backend/
├── cmd/
│   └── api/
│       └── main.go          # Точка входа, роутер
├── internal/
│   ├── config/              # Загрузка конфига из .env
│   ├── database/            # Подключение к PostgreSQL
│   ├── handlers/            # HTTP-обработчики
│   │   ├── auth.go          # Регистрация, логин
│   │   ├── post.go          # Новости, лайки, рекомендации
│   │   ├── comment.go       # Комментарии
│   │   └── user.go          # Профиль
│   ├── middleware/
│   │   └── auth.go          # JWT-middleware
│   ├── models/              # Структуры данных
│   │   ├── user.go
│   │   └── post.go
│   └── utils/               # JWT: генерация и валидация
├── migrations/              # SQL-схема БД (автозагрузка через Docker)
├── docker-compose.yml       # PostgreSQL
├── go.mod
└── .env
```

## База данных

PostgreSQL поднимается через Docker Compose. Миграции из папки `migrations/` применяются автоматически при первом запуске контейнера.

Для ручного подключения к БД:

```bash
docker exec -it ai_news_postgres psql -U postgres -d ai_news_db
```

## Связанные репозитории

- **Frontend**: [aochiza/ai-news](https://github.com/aochiza/ai-news) — React + TypeScript + Vite
