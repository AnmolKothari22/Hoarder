#!/usr/bin/env bash
# Applies the SQL migrations in ./migration to a PostgreSQL database.
#
# Usage:
#   DATABASE_URL=postgres://user:pass@host:5432/dbname ./migrate.sh
#
# Each file runs in its own transaction and is recorded in schema_migrations,
# so re-running the script only applies files that have not run yet.
set -euo pipefail

: "${DATABASE_URL:?Set DATABASE_URL, e.g. postgres://user:pass@localhost:5432/mydb}"

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/migration"

# Order matters: sessions and files reference users, so users must come first.
MIGRATIONS=(
  users_001.sql
  sessions_001.sql
  files_001.sql
)

run() { psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q "$@"; }

run -c "CREATE TABLE IF NOT EXISTS schema_migrations (
  filename   TEXT PRIMARY KEY,
  applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
);"

for f in "${MIGRATIONS[@]}"; do
  path="$DIR/$f"
  if [[ ! -f "$path" ]]; then
    echo "error: missing $path" >&2
    exit 1
  fi

  if [[ -n "$(run -tA -c "SELECT 1 FROM schema_migrations WHERE filename = '$f'")" ]]; then
    echo "skip   $f"
    continue
  fi

  echo "apply  $f"
  run --single-transaction \
      -f "$path" \
      -c "INSERT INTO schema_migrations (filename) VALUES ('$f')"
done

echo "done"
