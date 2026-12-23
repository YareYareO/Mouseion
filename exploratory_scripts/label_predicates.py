#!/usr/bin/env python3
"""Interactively label predicates of a QLever dataset: no(0), maybe(1), yes(2).

For each distinct predicate, 5 example (subject, predicate, object) triples are shown.
Decisions are appended to a CSV (columns: predicate, decision) after every answer, so the
script is resumable: already-labelled predicates are skipped on restart.
"""
import argparse
import csv
import os

from SPARQLWrapper import JSON, POST, SPARQLWrapper

PRED_QUERY = "SELECT DISTINCT ?p WHERE { ?s ?p ?o }"
EXAMPLE_QUERY = "SELECT ?s ?o WHERE {{ ?s <{p}> ?o }} LIMIT 10"


def run(sparql, query):
    sparql.setQuery(query)
    return sparql.query().convert()["results"]["bindings"]


def fmt(term):
    v = term["value"]
    if term["type"] == "uri":
        return f"<{v}>"
    if len(v) > 200:
        v = v[:200] + "…"
    extra = term.get("xml:lang")
    extra = f"@{extra}" if extra else (f"^^<{term['datatype']}>" if "datatype" in term else "")
    return f'"{v}"{extra}'


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--endpoint", default="http://localhost:9004", help="QLever endpoint (default: %(default)s)")
    ap.add_argument("--out", default="predicate_decisions.csv", help="output CSV (default: %(default)s)")
    args = ap.parse_args()

    sparql = SPARQLWrapper(args.endpoint)
    sparql.setReturnFormat(JSON)
    sparql.setMethod(POST)

    done = set()
    if os.path.exists(args.out):
        with open(args.out, newline="") as f:
            done = {row["predicate"] for row in csv.DictReader(f)}

    print("Fetching distinct predicates...")
    predicates = [r["p"]["value"] for r in run(sparql, PRED_QUERY)]
    todo = [p for p in predicates if p not in done]
    print(f"{len(predicates)} predicates, {len(done)} already labelled, {len(todo)} to go.\n")

    new_file = not os.path.exists(args.out) or os.path.getsize(args.out) == 0
    with open(args.out, "a", newline="") as f:
        writer = csv.writer(f)
        if new_file:
            writer.writerow(["predicate", "decision"])
            f.flush()

        for i, p in enumerate(todo, 1):
            print("=" * 80)
            print(f"[{i}/{len(todo)}] {p}")
            for r in run(sparql, EXAMPLE_QUERY.format(p=p)):
                print(f"  {fmt(r['s'])}\n    {fmt(r['o'])}")
            while True:
                ans = input("keep? no(0) / maybe(1) / yes(2) / quit(q): ").strip().lower()
                if ans in ("0", "1", "2"):
                    writer.writerow([p, ans])
                    f.flush()
                    break
                if ans == "q":
                    print(f"Saved to {args.out}")
                    return
    print(f"All done. Saved to {args.out}")


if __name__ == "__main__":
    main()
