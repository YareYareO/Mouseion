import argparse
import io
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SCRIPTS = ROOT / "recreate_db_scripts"
RESOURCE = "http://yago-knowledge.org/resource/"
RDF_TYPE = "http://www.w3.org/1999/02/22-rdf-syntax-ns#type"
SETS = {
    "event": ("top_events.txt", "event_type_iris.txt"),
    "person": ("only_person_additions.txt", "person_type_iris.txt"),
    "place": ("only_place_additions.txt", "place_type_iris.txt"),
    "work": ("only_work_additions.txt", "work_type_iris.txt"),
}


def read_rows(path):
    with path.open(encoding="utf-8", newline="\n") as handle:
        for line in handle:
            if line.strip():
                yield line.rstrip("\n").split("\t")


def triples(entities, types_path, counter):
    types = dict(read_rows(types_path))
    for row in read_rows(entities):
        if len(row) < 2:
            raise SystemExit(f"{entities}: cannot read line {row!r}")
        name, label = row[0], row[-1]
        if label == "-":
            continue
        if label not in types:
            raise SystemExit(f"{types_path}: no IRI for type {label!r}")
        iri = name if name.startswith("http://") else RESOURCE + name
        if any(c.isspace() or c in '<>"{}|^`\\' for c in iri):
            raise SystemExit(f"{entities}: invalid entity {name!r}")
        counter[0] += 1
        yield f"<{iri}> <{RDF_TYPE}> <{types[label]}> .\n"


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("set", choices=SETS)
    parser.add_argument("--out", type=Path)
    args = parser.parse_args()

    entities, types_path = (SCRIPTS / name for name in SETS[args.set])
    out = args.out or ROOT / "ontology_db" / f"yago-4.6-{args.set}-types.zip"
    counter = [0]
    partial = out.with_suffix(".tmp")
    with zipfile.ZipFile(partial, "w", zipfile.ZIP_DEFLATED) as archive:
        with archive.open(f"{args.set}-types.ttl", "w", force_zip64=True) as raw:
            with io.TextIOWrapper(raw, encoding="utf-8", newline="\n") as handle:
                handle.writelines(triples(entities, types_path, counter))
    partial.replace(out)
    print(f"wrote {counter[0]} triples to {out}")


if __name__ == "__main__":
    main()
