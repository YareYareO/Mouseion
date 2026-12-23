from pathlib import Path
import os
import tempfile

path = Path("yago-facts.ttl")
replacement = "@prefix wikibase: <a1/> .\n@prefix yago: <a2/> .\n@prefix rdf: <a3/> .\n@prefix xsd: <a4/> .\n@prefix ontolex: <a5/> .\n@prefix dct: <a6/> .\n@prefix rdfs: <a7/> .\n@prefix owl: <a8/> .\n@prefix skos: <a9/> .\n@prefix schema: <b1/> .\n@prefix cc: <b2/> .\n@prefix geo: <b3/> .\n@prefix prov: <b4/> .\n@prefix wd: <b5/> .\n@prefix data: <b6/> .\n@prefix sh: <b7/> .\n@prefix s: <b8/> .\n@prefix ref: <b9/> .\n@prefix v: <c1/> .\n@prefix wdt: <c2/> .\n@prefix wpq: <c3/> .\n@prefix wdtn: <c4/> .\n@prefix p: <c5/> .\n@prefix ps: <c6/> .\n@prefix psv: <c7/> .\n@prefix psn: <c8/> .\n@prefix pq: <c9/> .\n@prefix pqv: <d1/> .\n@prefix pqn: <d2/> .\n@prefix pr: <d3/> .\n@prefix prv: <d4/> .\n@prefix prn: <d5/> .\n@prefix wdno: <d6/> .\n@prefix ys: <d7/> .\n"

# Create the temporary file in the same directory so os.replace can swap it in.
with tempfile.NamedTemporaryFile(
    mode="w",
    encoding="utf-8",
    dir=path.parent,
    delete=False,
) as temp:
    temp_path = Path(temp.name)

    with path.open("r", encoding="utf-8") as source:
        for _ in range(44):
            if not source.readline():  # Stop if the file has fewer than 44 lines
                break

        temp.write(replacement)
        for line in source:
            temp.write(line)

os.replace(temp_path, path)

with open("yago-facts.ttl", "r", encoding="utf-8") as file:
    for line_number, line in enumerate(file):
        if line_number == 50:
            break
        print(line, end="")
