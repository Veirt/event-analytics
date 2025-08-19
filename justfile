migrate:
    migrate -source ./migrations -database $POSTGRES_URL up
