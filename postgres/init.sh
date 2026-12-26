#!/bin/sh
# Initializes the shared database on the first start of the container, when its data directory is empty:
# the migrations of every service, in order. Mounted in /docker-entrypoint-initdb.d by docker-compose.yml.
set -eu

for migration in /migrations/ads/*.sql /migrations/users/*.sql; do
  echo "init: $migration"
  psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" --file "$migration"
done
