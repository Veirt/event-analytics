build:
    go build -o event-analytics cmd/server/main.go
run:
    just build && ./event-analytics
seed:
    go run cmd/seed/main.go -truncate true 
analyze:
    go run cmd/analyze/main.go

migrate-down:
    migrate -path ./migrations -database $DATABASE_URL down
migrate-up:
    migrate -path ./migrations -database $DATABASE_URL up

perf-setup:
    just migrate-up \
        && just seed \
        && just analyze \
        && just run

perf-ingest DURATION="5m":
    #!/usr/bin/env bash
    set -euo pipefail
    VERSION=$(git describe --tags --exact-match 2>/dev/null || git describe --tags --abbrev=0 2>/dev/null || git rev-parse --short HEAD 2>/dev/null || echo unknown)
    echo "[INGEST] version ${VERSION} duration={{DURATION}}"
    mkdir -p results/$VERSION
    export K6_VERSION_LABEL="$VERSION" TEST_DURATION="{{DURATION}}"
    exec k6 run scripts/k6/ingest.js

perf-top-pages DURATION="5m":
    #!/usr/bin/env bash
    set -euo pipefail
    VERSION=$(git describe --tags --exact-match 2>/dev/null || git describe --tags --abbrev=0 2>/dev/null || git rev-parse --short HEAD 2>/dev/null || echo unknown)
    echo "[TOP-PAGES] version ${VERSION} duration={{DURATION}}"
    mkdir -p results/$VERSION
    export K6_VERSION_LABEL="$VERSION" TEST_DURATION="{{DURATION}}"
    exec k6 run scripts/k6/top_pages.js

perf-active-users DURATION="5m":
    #!/usr/bin/env bash
    set -euo pipefail
    VERSION=$(git describe --tags --exact-match 2>/dev/null || git describe --tags --abbrev=0 2>/dev/null || git rev-parse --short HEAD 2>/dev/null || echo unknown)
    echo "[ACTIVE-USERS] version ${VERSION} duration={{DURATION}}"
    mkdir -p results/$VERSION
    export K6_VERSION_LABEL="$VERSION" TEST_DURATION="{{DURATION}}"
    exec k6 run scripts/k6/active_users.js
