#!/usr/bin/env python3
"""Draw the subclass hierarchy of a type into a self-contained, interactive HTML file.

Uses only the taxonomy (rdfs:subClassOf) and the class labels (rdfs:label, English).
The tree is rendered lazily in the browser (click a node to expand), so even classes
with >100k descendants like schema:Person open instantly. Classes with several
parents appear under each of their parents.

Usage: python draw_hierarchy.py Person
       python draw_hierarchy.py Sportsperson --out sports.html
       python draw_hierarchy.py http://schema.org/Place
"""
import argparse
import json

from SPARQLWrapper import JSON, POST, SPARQLWrapper

SUB = "http://www.w3.org/2000/01/rdf-schema#subClassOf"
LABEL = "http://www.w3.org/2000/01/rdf-schema#label"
NAMESPACES = ["http://schema.org/", "http://yago-knowledge.org/resource/"]


def run(sparql, query):
    sparql.setQuery(query)
    return sparql.query().convert()["results"]["bindings"]


def resolve(sparql, name):
    """Turn 'Person' into http://schema.org/Person (or the yago: equivalent)."""
    if name.startswith("http"):
        return name.strip("<>")
    candidates = [ns + name for ns in NAMESPACES]
    for iri in candidates:
        if run(sparql, f"SELECT ?x WHERE {{ {{ ?x <{SUB}> <{iri}> }} UNION {{ <{iri}> <{SUB}> ?x }} }} LIMIT 1"):
            return iri
    raise SystemExit(f"Class '{name}' not found in the taxonomy (tried {', '.join(candidates)})")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("type", help="class name (e.g. Person) or full IRI")
    ap.add_argument("--endpoint", default="http://localhost:9004", help="QLever endpoint (default: %(default)s)")
    ap.add_argument("--out", help="output HTML (default: <type>_hierarchy.html)")
    args = ap.parse_args()

    sparql = SPARQLWrapper(args.endpoint)
    sparql.setReturnFormat(JSON)
    sparql.setMethod(POST)

    root = resolve(sparql, args.type)
    print(f"Root: {root}")

    # all (child, parent) edges inside the subtree below root, plus English labels
    rows = run(sparql, f"""
        SELECT ?c ?p ?l WHERE {{
          ?c <{SUB}>+ <{root}> .
          ?c <{SUB}> ?p .
          OPTIONAL {{ ?c <{LABEL}> ?l . FILTER(LANG(?l) = "en") }}
        }}""")
    root_label = run(sparql, f'SELECT ?l WHERE {{ <{root}> <{LABEL}> ?l . FILTER(LANG(?l) = "en") }} LIMIT 1')

    ids = {root: 0}
    names = [root_label[0]["l"]["value"] if root_label else root.rsplit("/", 1)[-1]]
    iris = [root]
    labels = {}
    for r in rows:
        if "l" in r:
            labels.setdefault(r["c"]["value"], r["l"]["value"])
    members = {r["c"]["value"] for r in rows} | {root}

    def node(iri):
        if iri not in ids:
            ids[iri] = len(iris)
            iris.append(iri)
            names.append(labels.get(iri, iri.rsplit("/", 1)[-1]))
        return ids[iri]

    children = {}
    for r in rows:
        c, p = r["c"]["value"], r["p"]["value"]
        if p in members:  # ignore parents outside the subtree
            children.setdefault(node(p), set()).add(node(c))
    tree = {str(p): sorted(cs, key=lambda i: names[i].lower()) for p, cs in children.items()}

    data = json.dumps({"names": names, "iris": iris, "children": tree}, ensure_ascii=False).replace("</", "<\\/")
    out = args.out or f"{args.type.rstrip('/').rsplit('/', 1)[-1]}_hierarchy.html"
    with open(out, "w", encoding="utf-8") as f:
        f.write(HTML.replace("__DATA__", data).replace("__TITLE__", names[0]))
    print(f"{len(iris) - 1} subclasses, {sum(len(v) for v in tree.values())} edges -> {out}")


HTML = """<!doctype html>
<html><head><meta charset="utf-8"><title>Hierarchy: __TITLE__</title>
<style>
body{font:14px/1.5 system-ui,sans-serif;margin:20px;color:#222}
ul{list-style:none;margin:0;padding-left:22px;border-left:1px dotted #bbb}
#root{padding-left:0;border:0}
li>span{cursor:default;padding:1px 4px;border-radius:3px}
.has>span{cursor:pointer}
.has>span:before{content:"\\25B8  ";color:#888}
.open>span:before{content:"\\25BE  "}
.n{color:#888;font-size:12px}
a{color:#999;font-size:11px;text-decoration:none;margin-left:6px}
#bar{margin-bottom:12px}
input{padding:4px 8px;width:260px}
mark{background:#ffe58a}
</style></head><body>
<h2>Subclasses of <em>__TITLE__</em></h2>
<div id="bar"><input id="q" placeholder="search class name (Enter)"> <span class="n" id="info"></span></div>
<ul id="root"></ul>
<script>
const D = __DATA__;
const ch = i => D.children[i] || [];
function make(i, path){
  const li = document.createElement("li"), s = document.createElement("span");
  const kids = ch(i);
  s.textContent = D.names[i];
  if (kids.length){ li.className = "has"; const n = document.createElement("span"); n.className = "n"; n.textContent = " (" + kids.length + ")"; s.appendChild(n); }
  const a = document.createElement("a"); a.href = D.iris[i]; a.target = "_blank"; a.textContent = "iri";
  li.append(s, a); li.dataset.id = i;
  s.onclick = () => toggle(li, path);
  return li;
}
function toggle(li, path, force){
  const i = +li.dataset.id, kids = ch(i);
  if (!kids.length) return;
  let ul = li.querySelector(":scope>ul");
  if (ul && force !== true){ ul.remove(); li.classList.remove("open"); return; }
  if (ul) return;
  ul = document.createElement("ul");
  const p2 = path.concat(i);
  for (const k of kids) if (!p2.includes(k)) ul.appendChild(make(k, p2));  // guard against cycles
  li.appendChild(ul); li.classList.add("open");
}
const rootUl = document.getElementById("root");
const r = make(0, []); rootUl.appendChild(r); toggle(r, []);

// search: find first matching class, open its path from the root
const parents = {};
for (const [p, ks] of Object.entries(D.children)) for (const k of ks) (parents[k] = parents[k] || []).push(+p);
function pathTo(t){ // BFS upwards to root, returns path root..t
  const prev = {[t]: null}, q = [t];
  while (q.length){ const x = q.shift(); if (x === 0){ const p = []; for (let y = x; y !== null; y = prev[y]) p.unshift(y); return p.reverse(); }
    for (const p of parents[x] || []) if (!(p in prev)){ prev[p] = x; q.push(p); } }
}
document.getElementById("q").addEventListener("keydown", e => {
  if (e.key !== "Enter") return;
  const t = e.target.value.trim().toLowerCase(), info = document.getElementById("info");
  const hits = D.names.map((n, i) => [n.toLowerCase(), i]).filter(x => x[0].includes(t) && t).map(x => x[1]);
  info.textContent = hits.length + " match(es); showing first";
  if (!hits.length) return;
  const path = pathTo(hits[0]); let li = r;
  for (const id of path.slice(1)){
    toggle(li, [], true);
    li = [...li.querySelector(":scope>ul").children].find(c => +c.dataset.id === id);
    if (!li) return;
  }
  const s = li.querySelector("span"); s.innerHTML = "<mark>" + s.innerHTML + "</mark>"; li.scrollIntoView({block: "center"});
});
</script></body></html>
"""

if __name__ == "__main__":
    main()
