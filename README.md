![Чек-лист](docs/checklist.png)

# URL Shortener

Сервис коротких ссылок на Go, Fiber и PostgreSQL.

## Запуск

```bash
git clone https://github.com/On1qqq60/mentor_postgres.git
cd mentor_postgres
cp .env.example .env
docker compose up
```

После старта сервис доступен на `http://localhost:8080`.

Postgres: `localhost:5432`, пользователь `postgres`, пароль `postgres`, база `postgres`.

Basic Auth: логин `admin`, пароль `admin`.

Те же порты и креды указаны в `.env.example`, `docker-compose.yml` и `config/local.yaml`.

## Ручки

- `POST /urls` — создать короткую ссылку, нужен Basic Auth
- `GET /urls` — список ссылок, нужен Basic Auth
- `GET /urls/:id` — получить ссылку по id, нужен Basic Auth
- `PUT /urls/:id` — обновить ссылку, нужен Basic Auth
- `DELETE /urls/:id` — удалить ссылку, нужен Basic Auth
- `GET /:alias` — редирект на исходный URL

Пример создания:

```bash
curl -u admin:admin -X POST http://localhost:8080/urls \
  -H "Content-Type: application/json" \
  -d "{\"input_url\":\"https://example.com\",\"alias\":\"example\"}"
```

## Тесты

Нужен запущенный Postgres из `docker compose up`. Тесты читают креды из `.env`.

```bash
go test ./...
```
