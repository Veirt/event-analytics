#!/usr/bin/env sh
set -eu

: "${REPL_USER:?}"; : "${REPL_PASS:?}"; : "${PRIMARY_HOST:?}"; : "${PRIMARY_PORT:?}"; : "${REPL_SLOT:?}"



export PGPASSWORD="$REPL_PASS"
PGDATA="/var/lib/postgresql/data"

echo "$REPL_USER $REPL_PASS $PRIMARY_HOST $PRIMARY_PORT $REPL_SLOT"

# if already cloned, start
if [ -s "$PGDATA/PG_VERSION" ]; then
  exec docker-entrypoint.sh postgres
fi

echo "[replica] Taking base backup from primary..."
until pg_isready -h "$PRIMARY_HOST" -p "$PRIMARY_PORT" -U "$REPL_USER" >/dev/null 2>&1; do sleep 1; done
rm -rf "$PGDATA"/*
pg_basebackup -h "$PRIMARY_HOST" -p "$PRIMARY_PORT" -U "$REPL_USER" -D "$PGDATA" \
  -R -X stream -C -S "$REPL_SLOT" -Fp -P -v

exec docker-entrypoint.sh postgres -c "config_file=/etc/postgresql/postgresql.conf"
