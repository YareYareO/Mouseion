#!/usr/bin/env bash
# Rebuilds the data: YAGO 4.6 download -> event, person, place and creative work type triples -> QLever index -> QLever server -> SQLite database -> indexes -> is_inside triples and connection counts -> re-index -> SQLite hierarchy tables.
# Usage: bash recreate_db_scripts/reproduce.sh [--reindex]
# Needs: qlever 0.7.0 (qlever-control and qlever-bin), sqlite3, python3 with venv, curl, unzip.
# Resources: up to 30 GB RAM for queries (see ontology_db/Qleverfile) and at least 30 GB of free disk space.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
QLEVER_DIR="$ROOT/ontology_db"
VENV="$ROOT/recreate_db_scripts/wikienv"
DB="$ROOT/assistant_db/assistant.db"
ENDPOINT="http://localhost:9004"

REINDEX=0
case "${1:-}" in
    "") ;;
    --reindex) REINDEX=1 ;;
    *) echo "usage: $0 [--reindex]" >&2; exit 2 ;;
esac

step() { printf '\n== %s\n' "$1"; }
fail() { echo "error: $1" >&2; exit 1; }
server_up() { curl -fsS -m 10 "$ENDPOINT" --data-urlencode 'query=ASK { ?s ?p ?o }' >/dev/null 2>&1; }

step "checking requirements"
for tool in qlever sqlite3 python3 curl unzip sha256sum; do
    command -v "$tool" >/dev/null || fail "$tool is not installed"
done
[ -f "$QLEVER_DIR/Qleverfile" ] || fail "$QLEVER_DIR/Qleverfile is missing"
[ -f "$ROOT/recreate_db_scripts/create_indexes.sql" ] || fail "$ROOT/recreate_db_scripts/create_indexes.sql is missing"
if curl -s -m 2 -o /dev/null http://localhost:8080; then
    fail "something is running on port 8080; stop the website first"
fi

step "python environment"
[ -x "$VENV/bin/python" ] || python3 -m venv "$VENV"
"$VENV/bin/python" -c 'import requests' 2>/dev/null || "$VENV/bin/python" -m pip install 'requests==2.34.2'

ADDED=0

cd "$QLEVER_DIR"

add_types() {
    local kind
    for kind in event person place work; do
        if [ -f "yago-4.6-$kind-types.zip" ]; then
            step "yago-4.6-$kind-types.zip exists, skipping (delete it to recreate)"
            continue
        fi
        step "running add_types.py $kind"
        "$VENV/bin/python" "$ROOT/recreate_db_scripts/add_types.py" "$kind"
        ADDED=1
    done
}

if [ "$REINDEX" = 1 ] || [ ! -f yago-4.6.index.pso ]; then
    step "downloading YAGO 4.6"
    for part in facts beyond-wikipedia taxonomy schema; do
        if [ ! -f "yago-4.6-$part.zip" ]; then
            qlever get-data
            break
        fi
    done

    step "comparing checksums with the original download"
    sha256sum -c - <<'SUMS' || echo "warning: the data differs from the original download, results will differ"
f9b57f355f0b1f8bf5b968ac20f33778fce2b521c675c5a7d28f0afd4f1c14b1  yago-4.6-facts.zip
783e39eb3b2bee6ede00beec11a00d8ec632e9f2242b960f20579336f3e59180  yago-4.6-beyond-wikipedia.zip
6cc9f409ee96208dbba79d571e0471b69efc73d0f2384c3250e8b27942a95278  yago-4.6-taxonomy.zip
01a4f4fd80a04ce38375163993644e8370da3b6761b3e8cc703be97cc5a3d07a  yago-4.6-schema.zip
SUMS

    add_types
    ADDED=0

    step "building the QLever index"
    if server_up; then
        qlever stop
    fi
    if [ "$REINDEX" = 1 ]; then
        qlever index --overwrite-existing
    else
        qlever index
    fi
else
    step "QLever index exists, skipping download and indexing (use --reindex to rebuild)"
    add_types
    if [ "$ADDED" = 1 ]; then
        step "re-indexing with the added types"
        if server_up; then
            qlever stop
        fi
        qlever index --overwrite-existing
        ADDED=0
    fi
fi

step "starting the QLever server"
if server_up; then
    echo "already running on $ENDPOINT"
else
    qlever start
    server_up || fail "QLever does not answer on $ENDPOINT"
fi

cd "$ROOT"

step "creating the SQLite database"
mkdir -p assistant_db
"$VENV/bin/python" recreate_db_scripts/create_value_db.py --db "$DB" --endpoint "$ENDPOINT"

step "creating the SQLite indexes"
sqlite3 -bail "$DB" < recreate_db_scripts/create_indexes.sql

add_triples() {
    local zip="$QLEVER_DIR/$1" script="$2"
    shift 2
    if [ -f "$zip" ]; then
        step "$zip exists, skipping (delete it to recreate)"
        return
    fi
    step "running $script"
    "$VENV/bin/python" "recreate_db_scripts/$script" --endpoint "$ENDPOINT" "$@"
    ADDED=1
}

add_triples yago-4.6-is-inside.zip add_is_inside.py
add_triples yago-4.6-connection-count.zip add_connection_count.py --db "$DB"

if [ "$ADDED" = 1 ]; then
    step "re-indexing with the added triples"
    cd "$QLEVER_DIR"
    qlever stop
    qlever index --overwrite-existing
    qlever start
    server_up || fail "QLever does not answer on $ENDPOINT"
    cd "$ROOT"
fi

step "creating the SQLite hierarchy tables"
"$VENV/bin/python" recreate_db_scripts/create_hierarchy_db.py --db "$DB" --endpoint "$ENDPOINT"

step "done"
sqlite3 "$DB" "SELECT count(*) || ' predicates' FROM table_navigation; SELECT count(*) || ' indexes' FROM sqlite_master WHERE type = 'index';"
