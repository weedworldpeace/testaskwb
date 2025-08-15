Задание L0: Сервис order_service, читающий из брокера kafka и сохраняющий сообщения в кеш redis и бд postgres, а также отвечающий по порту на запросы о заказах по uid. Также в проекте присутствует минифронт front для удобного интерфейса и producer для отправки сообщений в kafka.

Для запуска:
- git clone https://github.com/weedworldpeace/testask
- go mod tidy (для запуска producer, который не в контейнере)
- make create
- make start
- make migr (конфиг dsn совпадает c docker-compose.yml)
- make stop

Зависимости:
- makefile (можно без него, в нем все указано)
- docker 
- docker compose
- go-migrate (миграции make migr)

Общее:
- Все конфиги контейнеров находятся в docker-compose.yml
- Все контейнеры открыты портами наружу для тестов
- Kafka(consumer) работает в режиме at least once
- Redis кеширует данные, также вытесняет по lru

Использование:
- Фронтенд по localhost:80/
- Висит эндпоинт по localhost:8080/order/?order_uid=#
- К kafka доступ по localhost:9092 с топиком: "topic"
