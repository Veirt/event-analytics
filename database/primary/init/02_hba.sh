#!/usr/bin/env sh
set -eu

PGDATA="/var/lib/postgresql/data"
PG_HBA="$PGDATA/pg_hba.conf"

echo "host replication replicator 0.0.0.0/0 md5" >> "$PG_HBA"
echo "host all all 0.0.0.0/0 md5" >> "$PG_HBA"
