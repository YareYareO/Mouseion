import os
import re,json
from SPARQLWrapper import SPARQLWrapper, JSON, POST
s=SPARQLWrapper("http://localhost:9004");s.setReturnFormat(JSON);s.setMethod(POST)
preds=re.findall(r"`([^`]+)`",open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "context_markdowns", "chosen_predicates.md")).read())
out={}
for p in preds:
    if p.endswith("#type"): continue
    q=f"SELECT ?t (COUNT(?s) AS ?c) WHERE {{ {{ SELECT ?s WHERE {{ ?s <{p}> ?o }} LIMIT 3000 }} ?s a ?t }} GROUP BY ?t ORDER BY DESC(?c) LIMIT 4"
    try:
        r=s.setQuery(q) or s.query().convert()["results"]["bindings"]
        out[p]=[(x["t"]["value"].split("/")[-1],int(x["c"]["value"])) for x in r]
    except Exception as e: out[p]=str(e)[:80]
    print(p.split("/")[-1],out[p],flush=True)
