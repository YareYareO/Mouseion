import argparse
import io
import itertools
import json
import urllib.parse
import urllib.request
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
YAGO = "http://yago-knowledge.org/resource/"
SCHEMA = "http://schema.org/"
RDF_TYPE = "http://www.w3.org/1999/02/22-rdf-syntax-ns#type"
SUBCLASS = "http://www.w3.org/2000/01/rdf-schema#subClassOf"
LOCATION = SCHEMA + "location"
IS_INSIDE = YAGO + "is_inside"
PLACE_PREDICATES = [SCHEMA + "birthPlace", SCHEMA + "deathPlace", YAGO + "burialPlace"]
BATCH_SIZE = 2000

BROAD_PLACES = {
    YAGO + name
    for name in (
        "Afro-Asia", "Afro-Eurasia", "American_Continent", "Americas", "Eurasia",
        "Eurasia_generic_instance", "Ostfeste", "New_World", "Old_World",
        "Northern_Hemisphere", "Southern_Hemisphere", "Eastern_Hemisphere", "Western_Hemisphere",
        "Earth", "Earth-Moon_system", "Solar_System", "Milky_Way", "Local_Group",
        "Universe", "Outer_space", "World_Ocean", "International_waters",
    )
}


def query(endpoint, text):
    data = urllib.parse.urlencode({"query": text, "timeout": "30s"}).encode()
    request = urllib.request.Request(endpoint, data, {"Accept": "application/sparql-results+json"})
    with urllib.request.urlopen(request, timeout=60) as response:
        return json.load(response)["results"]["bindings"]


def stream(endpoint, token, text):
    fields = {"query": text, "timeout": "3600s", "access-token": token}
    data = urllib.parse.urlencode(fields).encode()
    request = urllib.request.Request(endpoint, data, {"Accept": "text/tab-separated-values"})
    with urllib.request.urlopen(request, timeout=3600) as response:
        lines = io.TextIOWrapper(response, encoding="utf-8", newline="\n")
        next(lines)
        for line in lines:
            yield [term[1:-1] if term.startswith("<") else None for term in line.rstrip("\n").split("\t")]


def count(endpoint, text):
    return int(query(endpoint, text)[0]["n"]["value"])


def subclasses(endpoint, root):
    rows = query(endpoint, f"SELECT DISTINCT ?c WHERE {{ ?c <{SUBCLASS}>* <{root}> }}")
    return {row["c"]["value"] for row in rows}


def instances(endpoint, root):
    rows = query(endpoint, f"SELECT DISTINCT ?e WHERE {{ ?c <{SUBCLASS}>* <{root}> . ?e <{RDF_TYPE}> ?c }}")
    return {row["e"]["value"] for row in rows}


class Graph:
    def __init__(self, endpoint):
        self.endpoint = endpoint
        self.places = subclasses(endpoint, SCHEMA + "Place")
        self.organizations = subclasses(endpoint, SCHEMA + "Organization")
        self.areas = subclasses(endpoint, SCHEMA + "AdministrativeArea")
        self.unions = set()
        for name in ("Supranational_union", "Currency_union", "Economic_union"):
            self.unions |= subclasses(endpoint, YAGO + name)
        self.sovereign = subclasses(endpoint, YAGO + "Sovereign_state")
        self.associations = set()
        for name in ("Regional_organization", "International_organization", "Association_Of_Local_Governments"):
            self.associations |= subclasses(endpoint, YAGO + name)
        self.continents = instances(endpoint, SCHEMA + "Continent") - BROAD_PLACES
        self.broad = BROAD_PLACES | (instances(endpoint, YAGO + "Supercontinent") - self.continents)
        self.parents = {}
        self.types = {}
        self.closures = {}

    def fetch(self, store, predicate, nodes):
        missing = [node for node in nodes if node not in store]
        for start in range(0, len(missing), BATCH_SIZE):
            batch = missing[start:start + BATCH_SIZE]
            for node in batch:
                store[node] = []
            values = " ".join(f"<{node}>" for node in batch)
            rows = query(self.endpoint, f"SELECT ?s ?o WHERE {{ VALUES ?s {{ {values} }} ?s <{predicate}> ?o }}")
            for row in rows:
                if row["o"]["type"] == "uri":
                    store[row["s"]["value"]].append(row["o"]["value"])

    def has_type(self, node, classes):
        return any(kind in classes for kind in self.types[node])

    def is_union(self, node):
        return self.has_type(node, self.unions)

    def is_region(self, node):
        return not self.has_type(node, self.areas) and not self.has_type(node, self.sovereign)

    def can_step(self, node, parent, start):
        if parent in self.continents:
            return True
        if node == start:
            return True
        if self.is_union(node) or self.is_region(node):
            return False
        if self.has_type(node, self.sovereign):
            return self.is_union(parent) or self.is_region(parent)
        return True

    def is_allowed(self, node):
        name = node.removeprefix(YAGO)
        if node in self.broad or name.startswith("List_of_") or name.endswith("_generic_instance"):
            return False
        if node in self.continents or self.is_union(node) or self.has_type(node, self.sovereign):
            return True
        kinds = self.types[node]
        if any(kind in self.associations for kind in kinds):
            return False
        if any(kind in self.organizations for kind in kinds) and not any(kind in self.areas for kind in kinds):
            return False
        return any(kind in self.places for kind in kinds)

    def load(self, starts):
        frontier = set(starts)
        while frontier:
            self.fetch(self.parents, LOCATION, frontier)
            targets = {parent for node in frontier for parent in self.parents[node]}
            self.fetch(self.types, RDF_TYPE, targets | frontier)
            frontier = {
                node for node in targets
                if node not in self.parents and node not in self.continents and self.is_allowed(node)
            }
            print(f"  {len(self.parents)} places read", flush=True)

    def closure(self, first):
        if first not in self.closures:
            found = set()
            stack = [first]
            while stack:
                node = stack.pop()
                if node in self.continents:
                    continue
                for parent in self.parents.get(node, []):
                    if parent in found or not self.is_allowed(parent):
                        continue
                    if not self.can_step(node, parent, None):
                        continue
                    found.add(parent)
                    stack.append(parent)
            self.closures[first] = frozenset(found)
        return self.closures[first]

    def ancestors(self, start, direct):
        found = set()
        for parent in direct:
            if self.is_allowed(parent):
                found.add(parent)
                found |= self.closure(parent)
        found.discard(start)
        return found


def read_places(endpoint, token):
    patterns = [f"?c <{SUBCLASS}>* <{SCHEMA}Place> . ?s <{RDF_TYPE}> ?c"]
    patterns += [f"?x <{predicate}> ?s" for predicate in PLACE_PREDICATES]
    places = set()
    for pattern in patterns:
        total = count(endpoint, f"SELECT (COUNT(DISTINCT ?s) AS ?n) WHERE {{ {pattern} }}")
        print(f"reading {total} places", flush=True)
        read = 0
        for row in stream(endpoint, token, f"SELECT DISTINCT ?s WHERE {{ {pattern} }}"):
            read += 1
            if row[0]:
                places.add(row[0])
        if read != total:
            raise SystemExit(f"incomplete export: {read} of {total} places")
    return places


def place_ancestors(graph, endpoint, token):
    places = read_places(endpoint, token)
    edges = f"?s <{LOCATION}> ?o"
    total = count(endpoint, f"SELECT (COUNT(*) AS ?n) WHERE {{ {edges} }}")
    print(f"reading {total} location links", flush=True)
    rows = stream(endpoint, token, f"SELECT ?s ?o WHERE {{ {edges} }} INTERNAL SORT BY ?s")
    seen = done = 0
    for start, group in itertools.groupby(rows, key=lambda row: row[0]):
        direct = [row[1] for row in group]
        seen += len(direct)
        if start not in places:
            continue
        places.remove(start)
        done += 1
        if done % 1000000 == 0:
            print(f"  {done} places written", flush=True)
        yield start, graph.ancestors(start, [node for node in direct if node]) | {start}
    if seen != total:
        raise SystemExit(f"incomplete export: {seen} of {total} location links")
    print(f"writing {len(places)} places without a location", flush=True)
    for start in places:
        yield start, {start}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--endpoint", default="http://localhost:9004")
    parser.add_argument("--out", default=ROOT / "ontology_db" / "yago-4.6-is-inside.zip", type=Path)
    parser.add_argument("--preview", nargs="+", metavar="NAME")
    parser.add_argument("--access-token", default="yago-4.6")
    args = parser.parse_args()

    graph = Graph(args.endpoint)
    if args.preview:
        starts = {YAGO + name for name in args.preview}
        graph.load(starts)
        for start in sorted(starts):
            found = graph.ancestors(start, graph.parents[start]) | {start}
            print(start.removeprefix(YAGO), "->", ", ".join(sorted(node.removeprefix(YAGO) for node in found)))
        return

    rows = query(args.endpoint, f"SELECT DISTINCT ?o WHERE {{ ?s <{LOCATION}> ?o }}")
    graph.load({row["o"]["value"] for row in rows if row["o"]["type"] == "uri"})

    written = 0
    partial = args.out.with_suffix(".tmp")
    with zipfile.ZipFile(partial, "w", zipfile.ZIP_DEFLATED) as archive:
        with archive.open("is-inside.ttl", "w", force_zip64=True) as raw:
            with io.TextIOWrapper(raw, encoding="utf-8", newline="\n") as handle:
                for start, found in place_ancestors(graph, args.endpoint, args.access_token):
                    for parent in sorted(found):
                        handle.write(f"<{start}> <{IS_INSIDE}> <{parent}> .\n")
                        written += 1
    partial.replace(args.out)
    print(f"wrote {written} triples to {args.out}")


if __name__ == "__main__":
    main()
