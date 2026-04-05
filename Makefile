migrate-up:
	migrate -path ./migrations -database 'postgres://admin:root123@0.0.0.0:5432/config_service_db?sslmode=disable' up
migrate-down:
	migrate -path ./migrations -database 'postgres://admin:root123@0.0.0.0:5432/config_service_db?sslmode=disable' down
migrate-force:
	migrate -path ./migrations -database 'postgres://admin:root123@0.0.0.0:5432/config_service_db?sslmode=disable' force 1
migrate-version:
	migrate -path ./migrations -database 'postgres://admin:root123@0.0.0.0:5432/config_service_db?sslmode=disable' version
swag:
	swag init -g cmd/main.go
build:
	docker-compose build
run:
	docker-compose up