# start:
# 	POSTGRES_PORT=5433 \
# 	POSTGRES_HOST=localhost \
# 	POSTGRES_USER=root \
# 	POSTGRES_PASSWORD=12345 \
# 	POSTGRES_DB=testask \
# 	SERVER_PORT=8080 \
# 	KAFKA_HOST=localhost \
# 	KAFKA_PORT=9092 \
# 	REDIS_HOST=localhost \
# 	REDIS_PORT=6380 \
# 	go run cmd/main.go

start:
	docker compose up -d
stop:
	docker compose down
create:
	docker build -t testask:latest ./order_service
	docker build -t front:latest ./front
migr:
	migrate -database postgresql://root:12345@localhost:5433/testask?sslmode=disable -path ./order_service/migrations up
#	!!!check config in migrate command above, also need to have migrate-go tool!!!