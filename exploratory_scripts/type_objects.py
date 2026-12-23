#!/usr/bin/env python3
"""Write every unique object of "type" predicates plus its occurrence count to a CSV.

"Type" predicates are all predicates whose IRI ends with "type" (case-insensitive),
which includes http://www.w3.org/1999/02/22-rdf-syntax-ns#type. Output is sorted
by occurrence count (descending), ties alphabetically by object. The result is streamed to disk, so it never sits in memory.
"""
import argparse

import requests

PRED_QUERY = "SELECT DISTINCT ?p WHERE { ?s ?p ?o }"


def post(endpoint, query):
    r = requests.post(endpoint, data={"query": query}, headers={"Accept": "text/csv"}, stream=True, timeout=None)
    r.raise_for_status()
    r.encoding = "utf-8"
    return r


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--endpoint", default="http://localhost:9004", help="QLever endpoint (default: %(default)s)")
    ap.add_argument("--out", default="type_objects.csv", help="output CSV (default: %(default)s)")
    args = ap.parse_args()

    preds = [line.strip().strip('"') for line in post(args.endpoint, PRED_QUERY).iter_lines(decode_unicode=True)][1:]
    type_preds = [p for p in preds if p.lower().endswith("type")]
    print(f"{len(type_preds)} type predicates:")
    for p in type_preds:
        print(" ", p)

    values = " ".join(f"<{p}>" for p in type_preds)
    query = (
        f"SELECT ?object (COUNT(*) AS ?count) WHERE {{ VALUES ?p {{ {values} }} ?s ?p ?object }} "
        "GROUP BY ?object ORDER BY DESC(?count) STR(?object)"
    )

    with open(args.out, "w", encoding="utf-8", newline="") as f:
        lines = post(args.endpoint, query).iter_lines(decode_unicode=True)
        for line in lines:  # QLever's CSV header is already "object,count"
            f.write(line + "\n")
    print(f"Saved to {args.out}")


if __name__ == "__main__":
    main()
