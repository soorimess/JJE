#!/usr/bin/env bash
set -euo pipefail

# ──────────────────────────────────────────────────────────────
# migrate.sh — Apply SQL migrations to PostgreSQL
#
# Usage:
#   ./migrate.sh -h HOST -p PORT -U USER -d DB [-W PASS]
#   ./migrate.sh -h HOST -p PORT -U USER -d DB -m 009
#   ./migrate.sh -h HOST -p PORT -U USER -d DB   (applies all pending)
#
# Environment variables (override flags):
#   PGHOST, PGPORT, PGUSER, PGPASSWORD, PGDATABASE
#
# Examples:
#   # Apply all pending migrations
#   ./scripts/migrate.sh -h localhost -p 5436 -U jje -d jje_platform -W jje_secret
#
#   # Apply only migration 009
#   ./scripts/migrate.sh -h localhost -p 5436 -U jje -d jje_platform -W jje_secret -m 009
#
#   # Apply migrations 007 through 009
#   ./scripts/migrate.sh -h localhost -p 5436 -U jje -d jje_platform -W jje_secret -m 007:009
# ──────────────────────────────────────────────────────────────

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MIGRATIONS_DIR="${SCRIPT_DIR}/migrations"

usage() {
  cat <<EOF
Usage: $(basename "$0") [OPTIONS]

Options:
  -h HOST           PostgreSQL host           (default: \$PGHOST or localhost)
  -p PORT           PostgreSQL port           (default: \$PGPORT or 5432)
  -U USER           PostgreSQL user           (default: \$PGUSER or postgres)
  -d DB             PostgreSQL database       (default: \$PGDATABASE or jje)
  -W PASS           PostgreSQL password       (default: \$PGPASSWORD)
  -m MIGRATION      Migration number or range to apply:
                      -m 009        apply only migration 009
                      -m 007:009    apply migrations 007 through 009
                    If omitted, all pending migrations are applied.
  -s                Skip confirmation prompt
  --status          Show migration status and exit
  --help            Show this help

When -m is given, the specified migration(s) are applied regardless of
whether they were previously applied (idempotent SQL recommended).
Without -m, only unapplied migrations run.
EOF
  exit 0
}

PG_HOST="${PGHOST:-localhost}"
PG_PORT="${PGPORT:-5432}"
PG_USER="${PGUSER:-postgres}"
PG_DB="${PGDATABASE:-jje}"
PG_PASS="${PGPASSWORD:-}"
SKIP_CONFIRM=false
MIGRATION_ARG=""
SHOW_STATUS=false

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h) PG_HOST="$2"; shift 2 ;;
    -p) PG_PORT="$2"; shift 2 ;;
    -U) PG_USER="$2"; shift 2 ;;
    -d) PG_DB="$2";   shift 2 ;;
    -W) PG_PASS="$2"; shift 2 ;;
    -m) MIGRATION_ARG="$2"; shift 2 ;;
    -s) SKIP_CONFIRM=true; shift ;;
    --status) SHOW_STATUS=true; shift ;;
    --help) usage ;;
    *) echo "Unknown option: $1"; usage ;;
  esac
done

export PGPASSWORD="${PG_PASS}"

PSQL_CMD="psql -h ${PG_HOST} -p ${PG_PORT} -U ${PG_USER} -d ${PG_DB} -v ON_ERROR_STOP=1"

# ── Verify connection ────────────────────────────────────────
echo "Connecting to ${PG_USER}@${PG_HOST}:${PG_PORT}/${PG_DB} ..."
if ! ${PSQL_CMD} -c "SELECT 1" &>/dev/null; then
  echo "ERROR: Cannot connect to PostgreSQL. Check credentials and ensure the server is running."
  exit 1
fi
echo "Connection OK."

# ── Create tracking table ────────────────────────────────────
${PSQL_CMD} -q <<'SQL'
CREATE TABLE IF NOT EXISTS schema_migrations (
    version     VARCHAR(255) PRIMARY KEY,
    applied_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
SQL

# ── Gather applied versions ──────────────────────────────────
APPLIED=$(${PSQL_CMD} -t -A -c "SELECT version FROM schema_migrations ORDER BY version")

is_applied() {
  local version="$1"
  echo "${APPLIED}" | grep -qxF "${version}"
}

# ── Status mode ──────────────────────────────────────────────
if [[ "$SHOW_STATUS" == true ]]; then
  echo ""
  echo "Migration status:"
  echo "─────────────────────────────────────────"
  for f in "${MIGRATIONS_DIR}"/*.sql; do
    [[ ! -f "$f" ]] && continue
    filename="$(basename "$f")"
    version="${filename%.sql}"
    if is_applied "${version}"; then
      echo "  [applied]  ${filename}"
    else
      echo "  [pending]  ${filename}"
    fi
  done
  echo ""
  exit 0
fi

# ── Resolve target migration files ───────────────────────────
find_migration_file() {
  local num="$1"
  for f in "${MIGRATIONS_DIR}"/${num}*.sql "${MIGRATIONS_DIR}"/${num}_*.sql; do
    if [[ -f "$f" ]]; then
      echo "$f"
      return 0
    fi
  done
  return 1
}

TARGETS=()

if [[ -n "${MIGRATION_ARG}" ]]; then
  if [[ "${MIGRATION_ARG}" == *":"* ]]; then
    # Range mode: 007:009
    FROM="${MIGRATION_ARG%%:*}"
    TO="${MIGRATION_ARG##*:}"
    for f in "${MIGRATIONS_DIR}"/*.sql; do
      [[ ! -f "$f" ]] && continue
      filename="$(basename "$f")"
      prefix="${filename%%_*}"
      if [[ "$prefix" -ge "$FROM" && "$prefix" -le "$TO" ]] 2>/dev/null; then
        TARGETS+=("$f")
      fi
    done
    if [[ ${#TARGETS[@]} -eq 0 ]]; then
      echo "ERROR: No migration files found in range ${FROM} to ${TO}."
      exit 1
    fi
  else
    # Single migration mode
    found=$(find_migration_file "${MIGRATION_ARG}") || true
    if [[ -z "$found" ]]; then
      echo "ERROR: No migration file matching '${MIGRATION_ARG}' found in ${MIGRATIONS_DIR}/"
      echo ""
      echo "Available migrations:"
      for f in "${MIGRATIONS_DIR}"/*.sql; do
        [[ -f "$f" ]] && echo "  $(basename "$f")"
      done
      exit 1
    fi
    TARGETS+=("$found")
  fi
else
  # Default: all pending migrations
  for f in "${MIGRATIONS_DIR}"/*.sql; do
    [[ ! -f "$f" ]] && continue
    filename="$(basename "$f")"
    version="${filename%.sql}"
    if ! is_applied "${version}"; then
      TARGETS+=("$f")
    fi
  done

  if [[ ${#TARGETS[@]} -eq 0 ]]; then
    echo ""
    echo "Database is up to date. No pending migrations."
    exit 0
  fi
fi

# ── Show what will run ───────────────────────────────────────
echo ""
echo "Migrations to apply (${#TARGETS[@]}):"
for f in "${TARGETS[@]}"; do
  filename="$(basename "$f")"
  version="${filename%.sql}"
  if is_applied "${version}"; then
    echo "  -> ${filename}  (re-applying)"
  else
    echo "  -> ${filename}"
  fi
done
echo ""

if [[ "$SKIP_CONFIRM" != true ]]; then
  read -rp "Apply these migrations? [y/N] " answer
  case "$answer" in
    y|Y|yes|YES) ;;
    *) echo "Aborted."; exit 0 ;;
  esac
fi

# ── Apply each migration in a transaction ────────────────────
APPLIED_COUNT=0
for f in "${TARGETS[@]}"; do
  filename="$(basename "$f")"
  version="${filename%.sql}"
  echo -n "Applying ${filename} ... "

  if ${PSQL_CMD} -q --single-transaction <<SQL
\i ${f}
INSERT INTO schema_migrations (version) VALUES ('${version}') ON CONFLICT (version) DO UPDATE SET applied_at = now();
SQL
  then
    echo "OK"
    APPLIED_COUNT=$((APPLIED_COUNT + 1))
  else
    echo "FAILED"
    echo ""
    echo "ERROR: Migration ${filename} failed. Stopping."
    echo "       ${APPLIED_COUNT} migration(s) applied before failure."
    exit 1
  fi
done

echo ""
echo "Done. ${APPLIED_COUNT} migration(s) applied successfully."
last_file="${TARGETS[${#TARGETS[@]}-1]}"
echo "Database is now at version: $(basename "${last_file}" .sql)"
