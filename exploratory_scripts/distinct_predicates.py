#!/usr/bin/env python3
"""Write all distinct predicates in an Apache Jena Fuseki dataset to a CSV file."""
import argparse
import csv

from SPARQLWrapper import JSON, SPARQLWrapper

QUERY = "SELECT DISTINCT ?p WHERE { { ?s ?p ?o } UNION { GRAPH ?g { ?s ?p ?o } } }"


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--endpoint", default="http://localhost:3030/taxonomy/query",
                    help="SPARQL query endpoint (default: %(default)s)")
    args = ap.parse_args()

    sparql = SPARQLWrapper(args.endpoint)
    sparql.setQuery(QUERY)
    sparql.setReturnFormat(JSON)

    results = sparql.query().convert()
    predicates = [row["p"]["value"] for row in results["results"]["bindings"]]

    with open("taxonomy_distinct_predicates.csv", "w", newline="") as f:
        writer = csv.writer(f)
        writer.writerow(["predicate"])
        writer.writerows([p] for p in predicates)


if __name__ == "__main__":
    main()
