import argparse
import io
import re
import sqlite3
import urllib.parse
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PREFIXES = """PREFIX rdfs: <http://www.w3.org/2000/01/rdf-schema#>
PREFIX schema: <http://schema.org/>
PREFIX yago: <http://yago-knowledge.org/resource/>
"""
TYPE_ROOTS = {"is_person": "schema:Person", "is_event": "schema:Event", "is_creative_work": "schema:CreativeWork", "is_place": "schema:Place", "is_organization": "schema:Organization"}
PLACE_FIELDS = ["birthPlace", "deathPlace", "burialPlace", "location", "locationCreated"]
PLACE_EDGE = "?c schema:location ?p . ?c yago:is_inside ?p . FILTER(?c != ?p)"
LABEL_BATCH = 5000


def stream(endpoint, token, text):
    fields = {"query": PREFIXES + text, "timeout": "3600s", "access-token": token}
    data = urllib.parse.urlencode(fields).encode()
    request = urllib.request.Request(endpoint, data, {"Accept": "text/tab-separated-values"})
    with urllib.request.urlopen(request, timeout=3600) as response:
        lines = io.TextIOWrapper(response, encoding="utf-8", newline="\n")
        next(lines)
        for line in lines:
            yield line.rstrip("\n").split("\t")


def edges(endpoint, token, pattern):
    total = int(re.search(r"\d+", next(stream(endpoint, token, f"SELECT (COUNT(*) AS ?n) WHERE {{ {pattern} }}"))[0]).group())
    parents = {}
    read = 0
    for child, parent in stream(endpoint, token, f"SELECT ?c ?p WHERE {{ {pattern} }}"):
        read += 1
        if child.startswith("<") and parent.startswith("<") and child != parent:
            parents.setdefault(child[1:-1], set()).add(parent[1:-1])
    if read != total:
        raise SystemExit(f"incomplete export: {read} of {total} links")
    return parents


def upward(parents, starts):
    kept = set()
    seen = set(starts)
    stack = list(seen)
    while stack:
        child = stack.pop()
        for parent in parents.get(child, ()):
            kept.add((child, parent))
            if parent not in seen:
                seen.add(parent)
                stack.append(parent)
    return kept


def labels(endpoint, token, iris):
    found = {}
    iris = sorted(iris)
    for start in range(0, len(iris), LABEL_BATCH):
        values = " ".join(f"<{iri}>" for iri in iris[start:start + LABEL_BATCH])
        text = f'SELECT ?e (MIN(?l) AS ?label) WHERE {{ VALUES ?e {{ {values} }} ?e rdfs:label ?l . FILTER(LANG(?l) = "en") }} GROUP BY ?e'
        for iri, label in stream(endpoint, token, text):
            found[iri[1:-1]] = label[1:label.rindex('"')].replace('\\"', '"').replace("\\\\", "\\")
    return found


def link_table(db, table, kept, ids):
    db.execute(f'DROP TABLE IF EXISTS "{table}"')
    db.execute(f'CREATE TABLE "{table}" (child_id INTEGER NOT NULL, parent_id INTEGER NOT NULL, PRIMARY KEY (child_id, parent_id)) WITHOUT ROWID')
    db.executemany(f'INSERT OR IGNORE INTO "{table}" VALUES (?, ?)', ((ids[c], ids[p]) for c, p in kept))
    db.execute(f'CREATE INDEX "idx_{table}_parent" ON "{table}" (parent_id)')


def types(db, endpoint, token):
    db.execute('DELETE FROM "type" WHERE amount = 0')
    ids = dict(db.execute('SELECT value, id FROM "type"'))
    kept, flags = set(), {}
    for flag, root in TYPE_ROOTS.items():
        parents = edges(endpoint, token, f"?c rdfs:subClassOf ?p . ?c rdfs:subClassOf+ {root} . ?p rdfs:subClassOf* {root} .")
        used = [row[0] for row in db.execute(f'SELECT value FROM "type" WHERE {flag} = 1')]
        found = upward(parents, used)
        kept |= found
        for pair in found:
            for iri in pair:
                flags.setdefault(iri, set()).add(flag)
    missing = set(flags) - set(ids)
    names = labels(endpoint, token, missing)
    for iri in sorted(missing):
        columns = sorted(flags[iri])
        cursor = db.execute(
            f'INSERT INTO "type" (value, label, amount, {", ".join(columns)}) VALUES (?, ?, 0, {", ".join("1" for _ in columns)})',
            (iri, names.get(iri)),
        )
        ids[iri] = cursor.lastrowid
    link_table(db, "type_parent", kept, ids)
    print(f"type_parent: {len(kept)} links, {len(missing)} parent types added", flush=True)


def places(db, endpoint, token):
    used = set()
    for field in PLACE_FIELDS:
        used.update(row[0] for row in db.execute(f'SELECT value FROM "{field}"'))
        db.execute(f'CREATE INDEX IF NOT EXISTS "idx_{field}_value" ON "{field}" (value)')
    kept = upward(edges(endpoint, token, PLACE_EDGE), used)
    if not kept:
        raise SystemExit("no place links found: is yago:is_inside in the index?")
    nodes = {iri for pair in kept for iri in pair}
    names = labels(endpoint, token, nodes)
    db.execute('DROP TABLE IF EXISTS "place"')
    db.execute('CREATE TABLE "place" (id INTEGER PRIMARY KEY, value TEXT NOT NULL, label TEXT)')
    ids = {iri: number for number, iri in enumerate(sorted(nodes), 1)}
    db.executemany('INSERT INTO "place" VALUES (?, ?, ?)', ((number, iri, names.get(iri)) for iri, number in ids.items()))
    db.execute('CREATE INDEX "idx_place_label" ON "place" (label COLLATE NOCASE)')
    link_table(db, "place_parent", kept, ids)
    print(f"place_parent: {len(kept)} links, {len(nodes)} places", flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--db", default=ROOT / "assistant_db" / "assistant.db", type=Path)
    parser.add_argument("--endpoint", default="http://localhost:9004")
    parser.add_argument("--access-token", default="yago-4.6")
    args = parser.parse_args()

    db = sqlite3.connect(args.db)
    try:
        with db:
            db.execute("BEGIN")
            types(db, args.endpoint, args.access_token)
            places(db, args.endpoint, args.access_token)
    finally:
        db.close()


if __name__ == "__main__":
    main()
