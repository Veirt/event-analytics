migrate:
    migrate -source ./migrations -database $POSTGRES_URL up
build:
    go build -o event-analytics cmd/server/main.go
load-test:
    k6 run k6.js
