#!/usr/bin/env python3
"""Print ten example triples (subject, predicate, object) for a predicate.

Usage: python predicate_examples.py "http://schema.org/birthPlace"
Import:  from predicate_examples import get_examples; text = get_examples(iri)
"""
import argparse

from SPARQLWrapper import JSON, POST, SPARQLWrapper

ENDPOINT = "http://localhost:9004"


def fmt(term):
    v = term["value"]
    if term["type"] == "uri":
        return f"<{v}>"
    if len(v) > 200:
        v = v[:200] + "…"
    lang = term.get("xml:lang")
    suffix = f"@{lang}" if lang else (f"^^<{term['datatype']}>" if "datatype" in term else "")
    return f'"{v}"{suffix}'


def get_examples(predicate, n=10, endpoint=ENDPOINT):
    """Return n example triples for the predicate as a newline-separated string."""
    predicate = predicate.strip().strip("<>")
    sparql = SPARQLWrapper(endpoint)
    sparql.setReturnFormat(JSON)
    sparql.setMethod(POST)
    sparql.setQuery(f"SELECT ?s ?o WHERE {{ ?s <{predicate}> ?o }} LIMIT {int(n)}")
    rows = sparql.query().convert()["results"]["bindings"]
    return "\n".join(f"{fmt(r['s'])} <{predicate}> {fmt(r['o'])}" for r in rows)


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("predicate", help="full predicate IRI, with or without <>")
    ap.add_argument("--endpoint", default=ENDPOINT, help="QLever endpoint (default: %(default)s)")
    args = ap.parse_args()
    print(get_examples(args.predicate, endpoint=args.endpoint))


if __name__ == "__main__":
    main()
