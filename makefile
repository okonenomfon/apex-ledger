# Database Connection URL
DB_URL=postgresql://apex_user:apex_password@localhost:5432/apex_ledger?sslmode=disable

.PHONY: network postgres createdb dropdb migrateup migratedown test server

# Infrastructure Helpers
network:
	docker network create bank-network || true

postgres:
	docker-compose up -d

# Database Management
createdb:
	docker exec -it apex_db createdb --username=apex_user --owner=apex_user apex_ledger

dropdb:
	docker exec -it apex_db dropdb apex_ledger

# Migrations
# Use 'make migrateup' to apply migrations
# Use 'make migratedown' to rollback migrations
migrateup:
	migrate -path migrations -database "$(DB_URL)" -verbose up

migratedown:
	migrate -path migrations -database "$(DB_URL)" -verbose down

# Testing & Running
test:
	go test -v -cover ./...

server:
	go run cmd/api/main.go