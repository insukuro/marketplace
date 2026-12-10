# Marketplace на Go

## 1. Тема

Сервис заказов и складской учёт. Что происходит от HTTP-запроса до списания остатка и как повторное событие обрабатывается без повторного списания.

## 2. C4 · Контекст

```mermaid
flowchart LR
    Client["Клиент магазина"] -->|Создаёт и читает заказы по HTTP| Marketplace["Marketplace"]
    Admin["Сотрудник склада"] -->|Просматривает товары по HTTP| Marketplace
```

## 3. C4 · Контейнеры

```mermaid
flowchart LR
    Client["Клиент магазина"]
    Admin["Сотрудник склада"]
    subgraph Marketplace
        Order["Order Service · Go · HTTP 8080"]
        Inventory["Inventory Service · Go · HTTP 8081 и gRPC 50051"]
        Kafka["Kafka · order.created"]
        Orders[("PostgreSQL · orders")]
        Stock[("PostgreSQL · inventory")]
    end
    Client --> Order
    Admin --> Inventory
    Order -->|gRPC CheckStock| Inventory
    Order -->|SQL| Orders
    Order -->|Публикует| Kafka
    Kafka -->|Доставляет| Inventory
    Inventory -->|SQL| Stock
```

## 4. C4 · Компоненты

Order Service. HTTP-обработчик валидирует запрос. OrderService вызывает адаптер gRPC, репозиторий заказов и Kafka Producer.

Inventory Service. HTTP-обработчик читает каталог, gRPC-обработчик проверяет текущий остаток, Kafka Consumer обрабатывает события. Все три компонента работают с репозиторием товаров.

## 5. Взаимодействие при создании заказа

```mermaid
sequenceDiagram
    actor C as Клиент
    participant O as Order Service
    participant I as Inventory Service
    participant OD as PostgreSQL orders
    participant K as Kafka
    participant ID as PostgreSQL inventory
    C->>O: POST /orders
    O->>I: CheckStock
    I->>ID: SELECT текущего остатка и цены
    I-->>O: Доступность и цена
    alt Товара недостаточно
        O-->>C: HTTP 409
    else Товар доступен
        O->>OD: INSERT orders со статусом pending
        O->>K: Публикация order.created
        O-->>C: HTTP 201 после подтверждения публикации
        K->>I: Доставка order.created
        I->>ID: Запись order_id и условное списание в одной транзакции
        I->>K: Фиксация offset после обработки
    end
```

Проверка остатка и списание разделены во времени. При конкуренции условный UPDATE не даёт остатку уйти в минус. Если к моменту обработки остатка уже недостаточно, Inventory фиксирует отказ в журнале, а заказ остаётся в статусе `pending`. Ошибка публикации после записи заказа тоже может оставить `pending`.

## 6. Устройство БД

```mermaid
erDiagram
    ORDERS {
        bigint id PK
        bigint user_id
        bigint item_id
        int qty
        bigint total
        text status
        timestamptz created_at
    }
    ITEMS {
        bigint id PK
        text name
        int qty
        bigint price
    }
    PROCESSED_ORDERS {
        bigint order_id PK
        boolean applied
    }
    ITEMS ||..o{ ORDERS : "логическая связь item_id"
    ORDERS ||..o| PROCESSED_ORDERS : "логическая связь order_id"
```

База `orders` хранит таблицу заказов и индекс по `user_id`. База `inventory` хранит товары и идентификаторы обработанных заказов и результат списания. Связи на схеме проходят между разными базами, поэтому внешних ключей для них нет.

## 7. Демонстрация и проверка

1. Запустить `make up`.
2. Выполнить `python3 scripts/smoke.py` на демонстрационном стенде. Сценарий добавляет тестовый товар и заказы.
3. Показать ответы HTTP, остаток после параллельных заказов и результат повторной доставки.
4. Показать покрытие и запуск с детектором гонок из `make verify`. Для этого режима нужны Docker Compose, Python 3 и Go с CGO. Порты 8080, 8081 и 50051 должны быть свободны, поскольку сервисы запускаются локально.
