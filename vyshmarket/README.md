# ВышМаркет

## Запуск

Для запуска нужны Docker и Docker Compose. Выполните команду в корне проекта.

```sh
docker compose up --build -d --wait
```

Для запуска с логами в терминале достаточно `docker compose up`. Снаружи доступен только Nginx по адресу `http://localhost:8080`. Если порт занят, задайте другой, например `GATEWAY_PORT=8081 docker compose up --build -d --wait`, и поменяйте `baseUrl` в Postman.

При старте PostgreSQL создаёт базы `orders` и `payments` с отдельными владельцами. [Инициализация](deployments/init.sql) и [SQL-схемы](migrations) применяются автоматически при первом запуске с пустым томом. `docker compose down` останавливает стенд и сохраняет данные. **`docker compose down -v` удаляет данные PostgreSQL и RabbitMQ проекта**. Используйте эту команду только для полного сброса учебного стенда.

## Демонстрация в Postman

Импортируйте [коллекцию ВышМаркета](postman/VyshMarket.postman_collection.json) и выберите **Run collection**. Настраивать окружение не нужно. Каждый прогон генерирует новые идентификаторы пользователей и запоминает ID заказов.

1. Создается счет. Повторное создание возвращает `409`.
2. Пользователь пополняет баланс на 50 000 копеек и заказывает снежинку за 12 000. Заказ переходит из `NEW` в `FINISHED`, остаток равен 38 000.
3. Заказ на 50 000 отменяется из-за нехватки денег. В списке видны оба заказа со своими итоговыми статусами.
4. Второй пользователь получает `404` при чтении чужого заказа. Его собственный заказ отменяется из-за отсутствия счёта.
5. Коллекция проверяет, что на первом счёте осталось 38 000 копеек.

Runner сам опрашивает статус с паузой 250 мс, максимум 50 повторов. При ручном запуске запросов повторите чтение статуса, если видите `NEW`. Для запуска той же коллекции в терминале используйте Newman.

```sh
newman run postman/VyshMarket.postman_collection.json
```

## HTTP API

Передавайте `X-User-ID` во всех шести запросах. По условию идентификатор передает доверенная инфраструктура, а на стенде его указывает клиент. Заголовок не подтверждает личность пользователя. Доступ к заказам ограничен значением `user_id`. Суммы и баланс выражены в целых копейках, `amount` должен быть положительным. Для тела запроса используйте `Content-Type: application/json`.

| Метод и путь | Тело запроса | Успешный ответ |
|---|---|---|
| `POST /accounts` | Пустое | `201`, `user_id` и нулевой `balance` |
| `POST /accounts/top-up` | `{"amount":50000}` | `200`, `user_id` и новый `balance` |
| `GET /accounts/balance` | — | `200`, `user_id` и текущий `balance` |
| `POST /orders` | `{"amount":12000,"description":"Снежинка"}` | `201`, `id`, `user_id`, `amount`, `description` и `status` |
| `GET /orders` | — | `200`, массив своих заказов от новых к старым |
| `GET /orders/{id}/status` | — | `200`, `id` и `status` |

Код `400` означает ошибку входных данных, `404` — отсутствие доступного счета или заказа, `409` — повторное открытие счета. Пример ответа при ошибке суммы — `{"error":"amount must be positive"}`. Пользователь без счета может создать заказ. Отказ в оплате поступит асинхронно.

### Быстрый пример с curl

Пример использует Bash и `jq`. Он опрашивает статус до 60 раз с паузой в четверть секунды. Если заказ остался в `NEW`, проверьте `docker compose logs orders payments rabbitmq`.

```bash
base=http://localhost:8080
user="demo-$(date +%s)-$RANDOM"
api() {
  curl -fsS -H "X-User-ID: $user" -H "Content-Type: application/json" "$@"
}

api -X POST "$base/accounts"
api -d '{"amount":50000}' "$base/accounts/top-up"
order=$(api -d '{"amount":12000,"description":"Снежинка"}' "$base/orders")
echo "$order"
id=$(jq -r .id <<< "$order")
for attempt in {1..60}; do
  status=$(api "$base/orders/$id/status" | jq -r .status)
  if [ "$status" != NEW ]; then break; fi
  sleep 0.25
done
echo "$status"
api "$base/orders"
api "$base/accounts/balance"
```

## Границы сервисов и DDD

В одном Go-модуле две точки входа. У каждого сервиса свои доменные типы, сценарии и адаптеры. Они обмениваются сообщениями через RabbitMQ. Синхронных HTTP-вызовов между ними нет. Nginx [маршрутизирует](deployments/nginx.conf) `/orders` в Orders и `/accounts` в Payments.

| Код | Ответственность и правила |
|---|---|
| [Order](internal/orders/domain/order.go) | Корень агрегата с идентичностью `OrderID`. Владелец, сумма и описание задаются при создании. Из `NEW` допускается только один переход в `FINISHED` или `CANCELLED`. |
| [Account](internal/payments/domain/account.go) | Корень агрегата. Идентификатором служит `UserID`, поскольку у пользователя максимум один счет. Пополнение проверяет переполнение `int64`, списание не допускает отрицательного баланса. |
| [Payment](internal/payments/domain/payment.go) | Задание на оплату с ключом `OrderID`. Проверяет владельца счета и возвращает один из исходов `paid`, `account_not_found` или `insufficient_funds`. |
| `OrderID`, `UserID`, `Description`, `Amount`, `Money` | Объекты-значения с закрытыми полями. Конструкторы проверяют UUID заказа, длину идентификатора пользователя до 128 символов, описание от 1 до 500 символов и положительную сумму. |
| [Orders application](internal/orders/application) и [Payments application](internal/payments/application) | Сценарии, входные команды, модели ответа и минимальные интерфейсы хранилищ. Координируют вызовы домена и транзакционные границы. |
| `adapters/http`, `adapters/messaging`, `adapters/postgres` | Преобразование HTTP и событий в команды, SQL, транзакции и восстановление агрегатов из БД. |
| [contracts](internal/contracts) и [platform](internal/platform) | Общие форматы событий, обработка JSON, публикация Outbox, подключение к RabbitMQ и запуск фоновых обработчиков. |
| [cmd](cmd) | Сборка зависимостей через конструкторы. Каждый процесс запускает HTTP-сервер, отправителя Outbox и получателя сообщений. В Payments работает также обработчик Inbox. |

Зависимости направлены от адаптеров через `application` к `domain`. Доменные методы можно тестировать без БД, HTTP-сервера и брокера. Сервисам выданы разные роли PostgreSQL, доступ к чужой базе закрыт.

## Сценарий оплаты

```mermaid
sequenceDiagram
    participant C as Клиент через Nginx
    participant O as Orders
    participant OD as База orders
    participant Q as RabbitMQ
    participant P as Payments
    participant PD as База payments
    C->>O: POST /orders
    O->>OD: Транзакция 1. Заказ NEW + Outbox
    OD-->>O: COMMIT
    O-->>C: 201, id, NEW
    O->>Q: payment.requested
    Q-->>O: Подтверждение публикации
    O->>OD: Отметить отправку
    Q->>P: Задание на оплату
    P->>PD: Транзакция 2. INSERT в Inbox по order_id
    PD-->>P: COMMIT
    P-->>Q: ACK
    P->>PD: Транзакция 3. Списание или отказ + результат Inbox + Outbox
    PD-->>P: COMMIT
    P->>Q: payment.completed
    Q-->>P: Подтверждение публикации
    P->>PD: Отметить отправку
    Q->>O: Результат оплаты
    O->>OD: Транзакция 4. Обновить только NEW
    OD-->>O: COMMIT
    O-->>Q: ACK
    C->>O: GET /orders/{id}/status
    O-->>C: FINISHED или CANCELLED
```

1. **Transactional Outbox в Orders.** [CreateWithPayment](internal/orders/adapters/postgres/store.go) сохраняет заказ и задание на оплату одной транзакцией. Событие `payment.requested` содержит `order_id`, `user_id` и `amount`. После COMMIT клиенту достаточно знать ID заказа.
2. **Transactional Inbox в Payments.** [ReceivePayment](internal/payments/adapters/postgres/inbox.go) сохраняет задание командой `INSERT ... ON CONFLICT (order_id) DO NOTHING`. После фиксации записи можно вернуть ACK. Уже принятые задания не теряются при перезапуске процесса.
3. **Списание и Transactional Outbox в Payments.** [ProcessNext](internal/payments/application/payment_service.go) выбирает необработанное задание через `FOR UPDATE SKIP LOCKED`. В той же транзакции блокирует счет, применяет доменную операцию, сохраняет результат Inbox и записывает `payment.completed` в Outbox. При ошибке любой записи транзакция откатывается целиком. В результате передаются `order_id`, `success` и при отказе `reason`.
4. **Идемпотентный результат в Orders.** Обработчик загружает заказ с блокировкой строки. `Order.ApplyPayment` меняет только `NEW`. Обработанный результат и даже более поздний противоречивый ответ оставляют финальный статус без изменений. Отдельная таблица Inbox в Orders для этого не нужна.

## Сбои и гарантии

Обе очереди RabbitMQ долговечны, сообщения публикуются с `persistent` и `mandatory`. [Публикатор](internal/platform/rabbitmq/publisher.go) проверяет publisher confirm и отсутствие возврата из-за невозможности маршрутизации. [Отправитель Outbox](internal/platform/outbox/relay.go) заполняет `published_at` только после успешной публикации. [Получатель](internal/platform/rabbitmq/consumer.go) подтверждает доставку вручную.

| Ситуация | Поведение системы |
|---|---|
| RabbitMQ недоступен после создания заказа | Задание остается в Outbox. Обработчик переподключается и повторяет публикацию. |
| Отправитель упал между подтверждением брокера и записью `published_at` | Возможна повторная публикация. Уникальный `order_id` в Inbox защищает от дублей даже с новым `message_id`. |
| Получатель упал до ACK | Брокер повторит доставку. Если транзакция уже завершилась, повтор не изменит состояние. |
| Payments упал после ACK, до списания | Обработчик найдет сохраненное задание с пустым `processed_at`. |
| Запись результата в Outbox не удалась | Баланс и отметка Inbox откатываются вместе. Обработка повторится. |
| Счета нет или денег недостаточно | Отказ окончательный. После пополнения старый заказ не оплатится даже при повторной доставке. |
| Пришел некорректный JSON или сообщение без обязательных полей | Получатель журналирует ошибку и отклоняет сообщение без повтора. При временной ошибке БД возвращает его в очередь. |

**Конкурентные операции.** [Пополнение и списание](internal/payments/adapters/postgres/accounts.go) берут `SELECT ... FOR UPDATE` для одного и того же счета. Вторая транзакция получает баланс после завершения первой. Операции разных пользователей не требуют общей блокировки. В БД дополнительно действует `CHECK (balance >= 0)`.

**Граница гарантии.** Транспорт обеспечивает at-least-once. Эффект списания для одного `order_id` — effectively exactly once. Обработанные записи Inbox сохраняются, включая отказы. Повторный `POST /orders` создает другой заказ, а повторный `POST /accounts/top-up` считается новым пополнением. Стенд рассчитан на сохранность томов PostgreSQL и RabbitMQ, по одному экземпляру каждого компонента.

## Проверки

Для локальных тестов нужен Go 1.24 или новее. Тесты домена, сценариев и HTTP-обработчиков работают без Docker. Проверки внешних систем пропускаются, если переменные `TEST_*` не заданы.

```sh
go build ./...
go vet ./...
go test -race -count=1 ./...
go test -cover ./internal/orders/... ./internal/payments/...
```

| Покрытие юнит-тестами | Orders | Payments |
|---|---:|---:|
| `domain` | 100% | 100% |
| `application` | 97,6% | 97,0% |
| `adapters/http` | 100% | 100% |
| `adapters/messaging` | 100% | 100% |

Это покрытие операторов в отдельных пакетах. SQL-адаптеры проверяются на настоящем PostgreSQL. Для интеграционного прогона на запущенном стенде используйте тестовый профиль Compose.

```sh
docker compose --profile test run --build --rm tests
```

Контейнер получает адреса PostgreSQL, RabbitMQ и шлюза из Compose. Каждый тест БД создает и удаляет собственную схему. Сквозной тест работает с отдельным пользователем через API.

| Что проверяется | Ожидаемый результат |
|---|---|
| [Заказы](tests/orders_test.go) | Ошибка Outbox откатывает заказ. Чужой заказ скрыт, повторное событие не меняет финальный статус. |
| [Конкурентные платежи](tests/payments_test.go) | При 20 обработках задания на 123 из 1000 остаётся 877. При 20 пополнениях по 17 и 20 списаниях по 50 из 1000 остаётся 340. |
| [Откат и повтор](tests/payments_test.go) | Искусственный конфликт ключа Outbox отменяет списание. После устранения конфликта задание успешно выполняется один раз. |
| [Повторная доставка через RabbitMQ](tests/redelivery_test.go) | После покупки отправляются два дубликата её задания, с прежним и новым ID сообщения. Ещё одна покупка подтверждает дальнейшую обработку очереди. Остаток за две покупки по 123 равен 754 из 1000. |

### Восстановление после остановки брокера

Для демонстрации на уже запущенном стенде откройте счет и пополните его первыми тремя запросами коллекции. Затем выполните `docker compose stop rabbitmq` и создайте заказ запросом 05. Запрос статуса покажет `NEW`, а следующая команда покажет неотправленное задание.

```sh
docker compose exec postgres psql -U orders -d orders -c \
  "SELECT order_id, payload FROM outbox WHERE published_at IS NULL"
docker compose start rabbitmq
```

Дождитесь готовности брокера и прочитайте статус **того же заказа**. Он станет `FINISHED`, остаток составит 38 000 копеек. Повторно создавать заказ не требуется. Сверьте ID и результат заказа с записью в Inbox.

```sh
docker compose exec postgres psql -U payments -d payments -c \
  "SELECT order_id, amount, result, processed_at FROM inbox ORDER BY received_at DESC LIMIT 5"
```
