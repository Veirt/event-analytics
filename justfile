migrate:
    migrate -source ./migrations -database $POSTGRES_URL up
build:
    go build -o event-analytics cmd/server/main.go
run:
    just build && ./event-analytics

migrate-down:
    migrate -path ./migrations -database $DATABASE_URL down
migrate-up:
    migrate -path ./migrations -database $DATABASE_URL up
