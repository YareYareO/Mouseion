import argparse
import io
import json
import sqlite3
import urllib.error
import urllib.parse
import urllib.request
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PREFIXES = {
    "rdf": "http://www.w3.org/1999/02/22-rdf-syntax-ns#",
    "rdfs": "http://www.w3.org/2000/01/rdf-schema#",
    "schema": "http://schema.org/",
    "yago": "http://yago-knowledge.org/resource/",
}
RDF_TYPE = PREFIXES["rdf"] + "type"
CONNECTION_COUNT = PREFIXES["yago"] + "connectionCount"
FLAGS = ["is_person", "is_event", "is_creative_work", "is_organization", "is_place"]
TYPE_BATCH = 20000


def request(endpoint, token, text, accept):
    fields = {"query": text, "timeout": "3600s", "access-token": token}
    data = urllib.parse.urlencode(fields).encode()
    try:
        return urllib.request.urlopen(
            urllib.request.Request(endpoint, data, {"Accept": accept}), timeout=3600
        )
    except urllib.error.HTTPError as error:
        raise SystemExit(f"QLever error: {error.read().decode(errors='replace')[:1000]}")


def query(endpoint, token, text):
    with request(endpoint, token, text, "application/sparql-results+json") as response:
        return json.load(response)["results"]["bindings"]


def stream(endpoint, token, variables, pattern, group=""):
    total = int(query(endpoint, token, f"SELECT (COUNT(DISTINCT ?e) AS ?total) WHERE {{ {pattern} }}")[0]["total"]["value"])
    text = f"SELECT {variables} WHERE {{ {pattern} }} {group}"
    read = 0
    with request(endpoint, token, text, "text/tab-separated-values") as response:
        lines = io.TextIOWrapper(response, encoding="utf-8", newline="\n")
        next(lines)
        for line in lines:
            read += 1
            row = line.rstrip("\n").split("\t")
            if row[0].startswith("<"):
                yield [row[0][1:-1]] + row[1:]
    if read != total:
        raise SystemExit(f"incomplete export: {read} of {total} rows")


def number(term):
    return int(term.split("^^")[0].strip('"'))


def read_predicates(path):
    predicates = []
    for line in path.read_text(encoding="utf-8").splitlines():
        entry = line.strip()
        if not entry:
            continue
        prefix, _, name = entry.partition(":")
        if prefix not in PREFIXES or not name or any(c.isspace() or c in "<>{}" for c in name):
            raise SystemExit(f"{path}: cannot read line {entry!r}")
        predicates.append(PREFIXES[prefix] + name)
    if not predicates:
        raise SystemExit(f"{path}: no predicates")
    return list(dict.fromkeys(predicates))


def values(variable, iris):
    return f"VALUES {variable} {{ " + " ".join(f"<{iri}>" for iri in iris) + " }"


def direction_patterns(predicates):
    links = values("?p", predicates)
    return {
        "outgoing": f"{links} ?e ?p ?other . FILTER(?other != ?e)",
        "incoming": f"{links} ?other ?p ?e . FILTER(?other != ?e)",
    }


def collect_entities(db, work, endpoint, token):
    for flag in FLAGS:
        types = [row[0] for row in db.execute(f'SELECT value FROM "type" WHERE {flag} = 1 AND value IS NOT NULL')]
        print(f"reading entities: {flag}, {len(types)} types", flush=True)
        for start in range(0, len(types), TYPE_BATCH):
            batch = types[start:start + TYPE_BATCH]
            pattern = f"{values('?t', batch)} ?e <{RDF_TYPE}> ?t ."
            rows = stream(endpoint, token, "DISTINCT ?e", pattern)
            work.executemany("INSERT OR IGNORE INTO entity (iri) VALUES (?)", ((row[0],) for row in rows))
            print(f"  {min(start + TYPE_BATCH, len(types))} types done", flush=True)
        work.commit()


def add_counts(work, endpoint, token, predicates):
    for direction, pattern in direction_patterns(predicates).items():
        print(f"counting {direction} links", flush=True)
        rows = stream(endpoint, token, "?e (COUNT(DISTINCT ?other) AS ?n)", pattern, "GROUP BY ?e")
        work.executemany(
            "UPDATE entity SET total = total + ? WHERE iri = ?",
            ((number(row[1]), row[0]) for row in rows),
        )
        work.commit()


def preview(endpoint, token, predicates, names):
    for name in names:
        total = 0
        parts = []
        for direction, pattern in direction_patterns(predicates).items():
            bound = f"VALUES ?e {{ <{PREFIXES['yago']}{name}> }} {pattern}"
            rows = query(endpoint, token, f"SELECT (COUNT(DISTINCT ?other) AS ?n) WHERE {{ {bound} }}")
            found = int(rows[0]["n"]["value"])
            total += found
            parts.append(f"{direction} {found}")
        print(f"{name}: {total} ({', '.join(parts)})")


def write_zip(work, out):
    written = 0
    partial = out.with_suffix(".tmp")
    with zipfile.ZipFile(partial, "w", zipfile.ZIP_DEFLATED) as archive:
        with archive.open("connection-count.ttl", "w", force_zip64=True) as raw:
            with io.TextIOWrapper(raw, encoding="utf-8", newline="\n") as handle:
                for iri, total in work.execute("SELECT iri, total FROM entity"):
                    handle.write(f"<{iri}> <{CONNECTION_COUNT}> {total} .\n")
                    written += 1
    partial.replace(out)
    print(f"wrote {written} triples to {out}")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--endpoint", default="http://localhost:9004")
    parser.add_argument("--db", default=ROOT / "assistant_db" / "assistant.db", type=Path)
    parser.add_argument("--out", default=ROOT / "ontology_db" / "yago-4.6-connection-count.zip", type=Path)
    parser.add_argument("--predicates", default=ROOT / "recreate_db_scripts" / "connection_count_predicates.txt", type=Path)
    parser.add_argument("--preview", nargs="+", metavar="NAME")
    parser.add_argument("--access-token", default="yago-4.6")
    args = parser.parse_args()

    db = sqlite3.connect(f"file:{args.db.resolve()}?mode=ro", uri=True)
    predicates = read_predicates(args.predicates)
    print(f"{len(predicates)} predicates", flush=True)
    if args.preview:
        preview(args.endpoint, args.access_token, predicates, args.preview)
        return

    work_path = ROOT / "tmp" / "connection_count.db"
    work_path.parent.mkdir(exist_ok=True)
    work_path.unlink(missing_ok=True)
    work = sqlite3.connect(work_path)
    work.execute("PRAGMA journal_mode = OFF")
    work.execute("PRAGMA synchronous = OFF")
    work.execute("PRAGMA cache_size = -2000000")
    work.execute("CREATE TABLE entity (iri TEXT PRIMARY KEY, total INTEGER NOT NULL DEFAULT 0) WITHOUT ROWID")
    try:
        collect_entities(db, work, args.endpoint, args.access_token)
        add_counts(work, args.endpoint, args.access_token, predicates)
        write_zip(work, args.out)
    finally:
        work.close()
        work_path.unlink(missing_ok=True)


if __name__ == "__main__":
    main()
