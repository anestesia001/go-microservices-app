# Microservices Shop

Учебное приложение на Go 1.23: каталог товаров и заказы. Каждый сервис владеет собственной PostgreSQL 16. Order Service получает цену товара через HTTP, вычисляет итог и сохраняет заказ. Цена в копейках. Остатки товаров не учитываются.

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
