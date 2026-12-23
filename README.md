# wikifacts

Explores YAGO 4.6 data and provides a website to search it without writing SPARQL.

- **QLever** (`localhost:9004`) holds the graph and answers all searches.
- **SQLite** (`assistant_db/yago4_6_values.db`) only suggests values in the web forms.

## Folders

| Path | Content | In Git |
|---|---|---|
| [`website/`](website/) | Go web app | yes |
| [`recreate_db_scripts/`](recreate_db_scripts/) | Rebuild both databases | yes |
| [`exploratory_scripts/`](exploratory_scripts/) | Data analysis helpers | yes |
| [`context_markdowns/`](context_markdowns/) | Notes, predicate list, class hierarchies | yes |
| [`samples/`](samples/) | Small excerpts of the YAGO files and schema | yes |
| `ontology_db/` | QLever data and index | `Qleverfile` only |
| `assistant_db/` | SQLite database | no |
| `tmp/` | Temporary files | no |

## Run the website

Needs Go 1.22 or newer and a C compiler.

```bash
cd ontology_db && qlever start
cd ../website && go run .
```

Open http://localhost:8080. Run from inside `website/`, or set the paths with `-db`, `-qlever` and `-addr`.

Templates and static files are built into the program, so restart it after changing them.

## Website

| URL | Purpose |
|---|---|
| `/` | Home page with two API test buttons |
| `/people` | Person search with autocomplete and randomize buttons |
| `/api/people?birthPlace=Germany` | Up to 100 matching people |
| `/api/suggest?field=birthPlace&q=Ger` | Up to 10 suggestions from SQLite |
| `/api/random?field=birthPlace` | A random value from SQLite |
| `/api/triples`, `/api/navigation` | Ten sample rows from QLever and SQLite |

| File | Content |
|---|---|
| `main.go` | Server and routes |
| `people.go` | Person fields and query builder |
| `suggest.go`, `random.go` | Autocomplete and randomize |
| `api.go` | QLever request helper and sample endpoints |
| `prefixes.go` | Prefixes and the prefix of each predicate |
| `templates/`, `static/` | HTML and jQuery |

How a search works:

- All filled fields must match. Values are English labels and capitals matter, e.g. `Male (gender)`.
- `familyName`, `givenName` and `sportNumber` are matched as plain text.
- `birthDate`, `deathDate` and `floruit` take a year range. BC years are negative.
- Results are limited to `schema:Person` and its subclasses. A chosen `type` includes its subclasses.
- `birthPlace`, `deathPlace` and `burialPlace` also match places inside the given one (`yago:is_inside`).

### Tests

With QLever running:

```bash
cd website && go test -v
```

The 50 cases in `testdata/people_cases.json` compare the API with hand-written SPARQL. `tmp/update_people_cases.py` recalculates the expected results for the same inputs, and `tmp/gen_people_cases.py` creates new cases. Run both from the project root.

## Data

**QLever:** YAGO 4.6 facts, beyond-Wikipedia facts, taxonomy and schema, plus `yago:is_inside`. Configured in `ontology_db/Qleverfile`.

**SQLite:**

- One table per predicate: `value`, `label`, `amount` (how often it occurs).
- `table_navigation`: `name`, `prefix`, `kind` (`entity`, `text`, `year`), `table_name`.
- The `type` table also has `is_person`, `is_event`, `is_creative_work`, `is_organization`, `is_place`.

## Rebuild the data

Needs `qlever` 0.7.0, `sqlite3`, `python3`, `curl` and `unzip`, up to 30 GB RAM for queries and at least 20 GB of disk space. Stop the website first. **This drops and recreates the SQLite tables**, and downloads data and Python packages if missing.

```bash
bash recreate_db_scripts/reproduce.sh
python3 recreate_db_scripts/add_is_inside.py
bash recreate_db_scripts/reproduce.sh --reindex
```

1. The first command downloads YAGO, indexes it, starts QLever and builds SQLite. It skips indexing if an index exists.
2. The second writes `ontology_db/yago-4.6-is-inside.zip`. `--preview Cologne` only prints the result for a place.
3. The third re-indexes so the `is_inside` triples take effect.

After re-indexing by hand, always restart the server (`qlever stop && qlever start`). A server left running fails with `ZSTD error`.

| File in `recreate_db_scripts/` | Purpose |
|---|---|
| `reproduce.sh` | Runs the rebuild |
| `create_value_db.py` | Builds SQLite; `--types-only` only updates the `type` flags |
| `add_is_inside.py` | Creates the "is inside" triples for all places, including each place itself |
| `create_indexes.sql` | SQLite autocomplete indexes |

## Exploratory scripts

Details are in [`exploratory_scripts/README.md`](exploratory_scripts/README.md). Run them from inside that folder, using `wikienv/bin/python`.

| Script | Purpose |
|---|---|
| `label_predicates.py`, `export_chosen_predicates.py` | Choose predicates and export the list |
| `predicate_examples.py`, `pred_subject_types.py` | Examples and subject types per predicate |
| `type_objects.py`, `distinct_predicates.py` | List type values and predicates |
| `draw_hierarchy.py` | Interactive HTML tree of a class |
| `add_value_numerical.py` | Optional integer year column in SQLite |
| `edit_head.py` | Shortens the prefixes in `yago-facts.ttl` |

## Documents

| Document | Content |
|---|---|
| [`CLAUDE.md`](CLAUDE.md) | Rules for Claude Code (not in Git) |
| [`DB_knowledge.md`](DB_knowledge.md) | Findings about the graph, hierarchy and query speed |
| [`project_directions.md`](project_directions.md) | Project directions |
| [`context_markdowns/How2Query.md`](context_markdowns/How2Query.md) | Querying QLever with curl and Python |
| [`context_markdowns/chosen_predicates.md`](context_markdowns/chosen_predicates.md) | Selected predicates by entity type |
| [`context_markdowns/frontend_plan.md`](context_markdowns/frontend_plan.md) | Ideas for the frontend |

`DB_knowledge.md`, `project_directions.md` and the exploratory README are partly outdated, for example in folder names. This file reflects the current layout.
