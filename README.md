# Microservices Shop

Учебное приложение на Go 1.23: каталог товаров и заказы. Каждый сервис владеет собственной PostgreSQL 16. Order Service получает цену товара через HTTP, вычисляет итог и сохраняет заказ. Цена в копейках. Остатки товаров не учитываются.

## Запуск

Требуется Docker с Compose v2.

```bash
cp .env.example .env
docker compose up -d --build
docker compose ps
```

Порты: Product Service — 8081, Order Service — 8082. Базы доступны только внутри Docker-сети. Для паролей в данном примере используйте буквы и цифры (URL подключения не экранирует специальные символы).

## API

```bash
curl http://localhost:8081/health
curl http://localhost:8081/ready
curl http://localhost:8081/products
curl http://localhost:8081/products/1
curl -X POST http://localhost:8081/products -H 'Content-Type: application/json' -d '{"name":"Monitor","price":1500000}'
curl -X POST http://localhost:8082/orders -H 'Content-Type: application/json' -d '{"product_id":1,"quantity":2}'
curl http://localhost:8082/orders
curl http://localhost:8082/orders/1
curl http://localhost:8082/health
curl http://localhost:8082/ready
```

Первый заказ на чистой БД: `{"id":1,"product_id":1,"quantity":2,"total":900000}`.

HTTP 201 — создание, 400 — некорректные данные, 404 — объект не найден, 500 — ошибка БД, 502 — ошибка ответа зависимого сервиса, 503 — недоступность зависимости. /health проверяет HTTP-процесс, /ready — соединение с собственной БД, а не доступность другого сервиса.

## Диагностика

```bash
docker compose logs -f order-service
docker compose exec product-db psql -U shop -d products_db -c 'SELECT * FROM products;'
docker compose exec order-db psql -U shop -d orders_db -c 'SELECT * FROM orders;'
docker compose stop product-service
curl -i -X POST http://localhost:8082/orders -H 'Content-Type: application/json' -d '{"product_id":1,"quantity":2}'
docker compose start product-service
```

При остановке каталога создание заказа вернет 503, но чтение ранее созданных заказов останется доступным. Внутренний HTTP-таймаут — 3 секунды.

## Остановка

```bash
docker compose down
```

Данные сохраняются в именованных volumes. Для полного удаления данных: `docker compose down -v` (необратимо). SQL-файлы инициализации выполняются только при первом создании пустого каталога данных.

## Ограничения

Учебный проект: нет авторизации, TLS, управления остатками, миграций и пагинации. Не публикуйте его в интернет без доработки. Dockerfile скачивает зависимости при сборке. Для production используйте поддерживаемую версию Go, фиксированные образы и управление секретами.
