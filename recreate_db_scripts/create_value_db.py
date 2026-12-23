import argparse
import csv
import io
import itertools
import os
import sqlite3

import requests

ENDPOINT = "http://localhost:9004"
BATCH_SIZE = 50000
DB_PATH = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "assistant_db", "yago4_6_values.db")

PREFIXES = {
    "rdf": "http://www.w3.org/1999/02/22-rdf-syntax-ns#",
    "rdfs": "http://www.w3.org/2000/01/rdf-schema#",
    "schema": "http://schema.org/",
    "yago": "http://yago-knowledge.org/resource/",
}

TYPE_ROOTS = {
    "is_person": "http://schema.org/Person",
    "is_event": "http://schema.org/Event",
    "is_creative_work": "http://schema.org/CreativeWork",
    "is_organization": "http://schema.org/Organization",
    "is_place": "http://schema.org/Place",
}

YEAR_PREDICATES = {"birthDate", "deathDate", "floruit", "startDate", "endDate"}

CHOSEN_PREDICATES = [
    "http://schema.org/alumniOf",
    "http://schema.org/birthDate",
    "http://schema.org/birthPlace",
    "http://schema.org/deathDate",
    "http://schema.org/deathPlace",
    "http://schema.org/familyName",
    "http://schema.org/gender",
    "http://schema.org/givenName",
    "http://schema.org/knowsLanguage",
    "http://schema.org/memberOf",
    "http://schema.org/nationality",
    "http://schema.org/spouse",
    "http://schema.org/worksFor",
    "http://yago-knowledge.org/resource/academicDegree",
    "http://yago-knowledge.org/resource/appearsIn",
    "http://yago-knowledge.org/resource/beliefSystem",
    "http://yago-knowledge.org/resource/burialPlace",
    "http://yago-knowledge.org/resource/candidateIn",
    "http://yago-knowledge.org/resource/deathCause",
    "http://yago-knowledge.org/resource/doctoralAdvisor",
    "http://yago-knowledge.org/resource/eyeColor",
    "http://yago-knowledge.org/resource/fieldOfWork",
    "http://yago-knowledge.org/resource/floruit",
    "http://yago-knowledge.org/resource/hairColor",
    "http://yago-knowledge.org/resource/hasFather",
    "http://yago-knowledge.org/resource/hasMother",
    "http://yago-knowledge.org/resource/influencedBy",
    "http://yago-knowledge.org/resource/interestedIn",
    "http://yago-knowledge.org/resource/nativeLanguage",
    "http://yago-knowledge.org/resource/notableWork",
    "http://yago-knowledge.org/resource/partner",
    "http://yago-knowledge.org/resource/playsIn",
    "http://yago-knowledge.org/resource/representedBy",
    "http://yago-knowledge.org/resource/studentOf",
    "http://schema.org/instrument",
    "http://yago-knowledge.org/resource/sportNumber",
    "http://schema.org/contentLocation",
    "http://schema.org/director",
    "http://schema.org/editor",
    "http://schema.org/gtin",
    "http://schema.org/illustrator",
    "http://schema.org/inLanguage",
    #"http://schema.org/isbn",
    "http://schema.org/lyricist",
    "http://schema.org/musicBy",
    "http://schema.org/numberOfEpisodes",
    "http://schema.org/numberOfPages",
    "http://schema.org/numberOfSeasons",
    "http://schema.org/performer",
    "http://schema.org/productionCompany",
    "http://schema.org/publisher",
    "http://yago-knowledge.org/resource/artDirector",
    "http://yago-knowledge.org/resource/creator",
    "http://yago-knowledge.org/resource/directorOfPhotography",
    #"http://yago-knowledge.org/resource/iswcCode",
    "http://yago-knowledge.org/resource/publishedOn",
    "http://schema.org/about",
    "http://schema.org/color",
    "http://schema.org/duration",
    "http://schema.org/geo",
    "http://schema.org/location",
    "http://schema.org/maximumAttendeeCapacity",
    "http://yago-knowledge.org/resource/capital",
    "http://yago-knowledge.org/resource/elevation",
    "http://yago-knowledge.org/resource/flowsInto",
    "http://yago-knowledge.org/resource/highestPoint",
    "http://yago-knowledge.org/resource/leader",
    "http://yago-knowledge.org/resource/length",
    "http://yago-knowledge.org/resource/lifeExpectancy",
    "http://yago-knowledge.org/resource/lowestPoint",
    "http://yago-knowledge.org/resource/neighbor",
    "http://yago-knowledge.org/resource/officialLanguage",
    "http://yago-knowledge.org/resource/ownedBy",
    "http://yago-knowledge.org/resource/populationNumber",
    "http://yago-knowledge.org/resource/terminus",
    "http://yago-knowledge.org/resource/twinnedWith",
    #"http://schema.org/logo",
    "http://yago-knowledge.org/resource/studentsCount",
    "http://schema.org/duns",
    "http://schema.org/organizer",
    "http://schema.org/sponsor",
    "http://yago-knowledge.org/resource/deathNumber",
    "http://yago-knowledge.org/resource/participant",
    "http://yago-knowledge.org/resource/winner",
    "http://schema.org/award",
    "http://schema.org/endDate",
    "http://schema.org/height",
    "http://schema.org/locationCreated",
    "http://schema.org/manufacturer",
    "http://schema.org/material",
    "http://schema.org/startDate",
    #"http://schema.org/url",
    "http://schema.org/width",
    "http://www.w3.org/1999/02/22-rdf-syntax-ns#type",
    #"http://www.w3.org/2000/01/rdf-schema#comment",
    #"http://www.w3.org/2000/01/rdf-schema#label",
    "http://yago-knowledge.org/resource/follows",
    "http://yago-knowledge.org/resource/interacts",
    "http://yago-knowledge.org/resource/mass",
    "http://yago-knowledge.org/resource/namedAfter",
    "http://yago-knowledge.org/resource/partOf",
    #"http://schema.org/slogan",
    #"http://yago-knowledge.org/resource/siteLinks",
]


def local_name(predicate):
    return predicate.replace("#", "/").rsplit("/", 1)[-1]


def prefix_name(predicate):
    return next(prefix for prefix, iri in PREFIXES.items() if predicate.startswith(iri))


def value_kind(cur, name):
    if name in YEAR_PREDICATES:
        return "year"
    share = cur.execute(f"SELECT avg(value LIKE 'http%') FROM \"{name}\"").fetchone()[0]
    return "entity" if share and share > 0.5 else "text"


def subclasses(endpoint, root):
    query = f"SELECT DISTINCT ?type WHERE {{ ?type <{PREFIXES['rdfs']}subClassOf>* <{root}> }}"
    response = requests.post(
        endpoint,
        data={"query": query, "timeout": "30s"},
        headers={"Accept": "text/csv"},
        timeout=None,
    )
    response.raise_for_status()
    response.encoding = "utf-8"
    reader = csv.reader(io.StringIO(response.text, newline=""))
    next(reader)
    return [(row[0],) for row in reader]


def mark_types(cur, endpoint):
    columns = [row[1] for row in cur.execute('PRAGMA table_info("type")')]
    for column, root in TYPE_ROOTS.items():
        if column not in columns:
            cur.execute(f'ALTER TABLE "type" ADD COLUMN {column} INTEGER NOT NULL DEFAULT 0')
        cur.execute("CREATE TEMP TABLE subclass (value TEXT PRIMARY KEY)")
        cur.executemany("INSERT OR IGNORE INTO subclass VALUES (?)", subclasses(endpoint, root))
        cur.execute(f'UPDATE "type" SET {column} = value IN (SELECT value FROM subclass)')
        cur.execute("DROP TABLE subclass")
        marked = cur.execute(f'SELECT count(*) FROM "type" WHERE {column} = 1').fetchone()[0]
        print(f"  {column}: {marked} types")


def value_rows(endpoint, predicate):
    query = (
        "SELECT ?value (MIN(?l) AS ?label) ?count WHERE { "
        f"{{ SELECT ?value (COUNT(*) AS ?count) WHERE {{ ?s <{predicate}> ?value }} GROUP BY ?value }} "
        f'OPTIONAL {{ ?value <{PREFIXES["rdfs"]}label> ?l FILTER(LANG(?l) = "en") }} '
        "} GROUP BY ?value ?count ORDER BY DESC(?count)"
    )
    response = requests.post(
        endpoint,
        data={"query": query, "timeout": "30s"},
        headers={"Accept": "text/csv"},
        stream=True,
        timeout=None,
    )
    response.raise_for_status()
    response.raw.decode_content = True
    reader = csv.reader(io.TextIOWrapper(response.raw, encoding="utf-8", newline=""))
    next(reader)
    for value, label, count in reader:
        yield value, label or None, int(count)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--db", default=DB_PATH)
    ap.add_argument("--endpoint", default=ENDPOINT)
    ap.add_argument("--types-only", action="store_true")
    args = ap.parse_args()

    con = sqlite3.connect(args.db)
    cur = con.cursor()
    if args.types_only:
        mark_types(cur, args.endpoint)
        con.commit()
        con.close()
        return
    cur.execute('DROP TABLE IF EXISTS "table_navigation"')
    cur.execute(
        'CREATE TABLE "table_navigation" ('
        "id INTEGER PRIMARY KEY, name TEXT NOT NULL, prefix TEXT NOT NULL, "
        "kind TEXT NOT NULL, table_name TEXT NOT NULL)"
    )

    for predicate in CHOSEN_PREDICATES:
        name = local_name(predicate)
        print(f"{name} ...", flush=True)
        cur.execute(f'DROP TABLE IF EXISTS "{name}"')
        cur.execute(
            f'CREATE TABLE "{name}" ('
            'id INTEGER PRIMARY KEY, value TEXT, label TEXT, "amount" INTEGER NOT NULL)'
        )
        rows = value_rows(args.endpoint, predicate)
        total = 0
        while True:
            batch = list(itertools.islice(rows, BATCH_SIZE))
            if not batch:
                break
            cur.executemany(f'INSERT INTO "{name}" (value, label, "amount") VALUES (?, ?, ?)', batch)
            total += len(batch)
        kind = value_kind(cur, name)
        if kind != "year":
            column = "value" if kind == "text" else "label"
            cur.execute(f'CREATE INDEX "idx_{name}_{column}" ON "{name}" ({column} COLLATE NOCASE)')
        cur.execute(
            'INSERT INTO "table_navigation" (name, prefix, kind, table_name) VALUES (?, ?, ?, ?)',
            (name, prefix_name(predicate), kind, name),
        )
        con.commit()
        print(f"  {total} values")

    mark_types(cur, args.endpoint)
    con.commit()
    con.close()


if __name__ == "__main__":
    main()
