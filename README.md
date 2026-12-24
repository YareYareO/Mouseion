# wikifacts

Explores YAGO 4.6 data and provides a website to search people and events without writing SPARQL.

- **QLever** (`localhost:9004`) holds the graph and answers all searches.
- **SQLite** (`assistant_db/assistant.db`) supports the web forms with suggestions and type lists.

## Folders

| Path | Content | In Git |
|---|---|---|
| [`website/`](website/) | Go web app | yes |
| [`recreate_db_scripts/`](recreate_db_scripts/) | Rebuild both databases | yes |
| [`exploratory_scripts/`](exploratory_scripts/) | Data analysis helpers | yes, without `*.csv` |
| [`context_markdowns/`](context_markdowns/) | Notes, predicate list, class hierarchies | no |
| [`samples/`](samples/) | Small excerpts of the YAGO files and schema | yes |
| `ontology_db/` | QLever data and index | `Qleverfile` only |
| `assistant_db/` | SQLite database | no |
| `tmp/` | Temporary files | no |

## Recreate the data

Needs `qlever` 0.7.0, `sqlite3`, `python3`, `curl` and `unzip`, and at least 30 GB of free disk space. The `Qleverfile` allows QLever up to 30 GB of RAM for queries; lower `MEMORY_FOR_QUERIES` on a smaller machine. Stop the website first. **This drops and recreates the SQLite tables**, and downloads data and Python packages if missing.

```bash
bash recreate_db_scripts/reproduce.sh
```

It downloads and indexes YAGO, starts QLever, builds SQLite, adds the two sets of triples below and re-indexes once.

- Indexing is skipped if an index exists. `--reindex` forces it.
- A set of triples is skipped if its zip file is in `ontology_db/`. Delete the zip to recreate it.
- If the final re-index fails, run again with `--reindex`.

| Added triples | Script | Zip in `ontology_db/` |
|---|---|---|
| `yago:is_inside`: every place a place lies in, including itself | `add_is_inside.py` | `yago-4.6-is-inside.zip` |
| `yago:connectionCount`: how connected an entity is | `add_connection_count.py` | `yago-4.6-connection-count.zip` |

After re-indexing by hand, always restart the server (`qlever stop && qlever start`). A server left running fails with `ZSTD error`.

| Other files in `recreate_db_scripts/` | Purpose |
|---|---|
| `reproduce.sh` | Runs the rebuild |
| `create_value_db.py` | Builds SQLite; `--types-only` only updates the `type` flags |
| `create_indexes.sql` | SQLite autocomplete indexes |
| `connection_count_predicates.txt` | Predicates counted by `connectionCount`, one per line |

### Connection count

For each person, event, creative work, organization and place: the number of different entities it points to plus the number of different entities pointing to it, using the predicates in `connection_count_predicates.txt`. Self-links are not counted. Unconnected entities get `0`.

`add_connection_count.py --preview NAME` shows the count for an entity without writing anything. After editing the list, delete the zip, run the script and re-index.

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
| `/people`, `/events` | Person and event search |
| `/entity?iri=…` | All triples of one entity, as subject and as object |
| `/person-hierarchy`, `/event-hierarchy` | Types used more than 100 times, grouped into categories |
| `/person-hierarchy-full`, `/event-hierarchy-full` | All types |

| API | Returns |
|---|---|
| `/api/people?birthPlace=Germany&sort=importance` | Up to 20 people with their English comments |
| `/api/events?location=Germany&startDate_from=1900` | Up to 20 events with their English comments |
| `/api/suggest?field=birthPlace&q=Ger` | Up to 10 suggestions, most frequent first |
| `/api/random?field=birthPlace` | A random value |
| `/api/range?field=type&from=90` | 20 values from a point between rarest (0) and most common (100) |
| `/api/triples`, `/api/navigation` | Ten sample rows from QLever and SQLite |

`suggest`, `random` and `range` use the Person fields; add `kind=events` for the Event fields.

| File in `website/` | Content |
|---|---|
| `main.go` | Server and routes |
| `kinds.go` | What differs between person and event pages |
| `form.go` | Fields of the two search forms and their grouping |
| `people.go` | Query builder for both searches |
| `suggest.go`, `random.go`, `range.go` | Autocomplete, randomize and slider options, including their limits |
| `entity.go` | Single entity page |
| `hierarchy.go`, `categories.go` | Hierarchy pages and their categories |
| `prefixes.go` | Prefixes and the prefix of each predicate |
| `api.go` | QLever request helper and sample endpoints |
| `templates/`, `static/` | HTML and jQuery; both search pages use `search.html` |

### How a search works

- All filled fields must match. Values are English labels and capitals matter, e.g. `Male (gender)`.
- `familyName`, `givenName` and `sportNumber` are matched as plain text.
- `birthDate`, `deathDate`, `floruit`, `startDate` and `endDate` take a year range. BC years are negative.
- Person searches are limited to `schema:Person`, event searches to `schema:Event`, each with subclasses. A chosen `type` includes its subclasses.
- `birthPlace`, `deathPlace`, `burialPlace` and `location` also match places inside the given one.
- Sorting by importance uses `connectionCount`. The other option keeps QLever's order.
- Autocomplete needs two characters and matches the start of a value.
- Suggestions for event fields are not limited to values used by events.

The hierarchy pages are built once when the website starts. Restart it after changing the data. Their sections are collapsed, and not every browser opens them when searching with Ctrl+F.

The slider row counts in `range.go` are fixed. Update them when the database or a limit changes.

### Tests

With QLever running:

```bash
cd website && go test -v
```

The 50 cases in `testdata/people_cases.json` compare the person search with hand-written SPARQL. `tmp/update_people_cases.py` recalculates the expected results for the same inputs, and `tmp/gen_people_cases.py` creates new cases. Run both from the project root. Where more than 20 people match, the test only checks that 20 are returned and that all of them match. Sorting by importance and the event search have no tests.

## Data

**QLever:** YAGO 4.6 facts, beyond-Wikipedia facts, taxonomy and schema, plus the added triples above. Configured in `ontology_db/Qleverfile`.

**SQLite:**

- One table per predicate: `value`, `label`, `amount` (how often it occurs).
- `table_navigation`: `name`, `prefix`, `kind` (`entity`, `text`, `year`), `table_name`.
- The `type` table also has `is_person`, `is_event`, `is_creative_work`, `is_organization`, `is_place`.

## Exploratory scripts

Run them from inside `exploratory_scripts/`, using `wikienv/bin/python`.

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
| [`context_markdowns/How2Query.md`](context_markdowns/How2Query.md) | Querying QLever with curl and Python |
| [`context_markdowns/chosen_predicates.md`](context_markdowns/chosen_predicates.md) | Selected predicates by entity type |
| [`context_markdowns/frontend_plan.md`](context_markdowns/frontend_plan.md) | Ideas for the frontend |
