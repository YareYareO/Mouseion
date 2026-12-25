package main

import (
	"net/http"
	"slices"
)

const relatedLimit = 3

type related struct {
	Parents  []string `json:"parents"`
	Children []string `json:"children"`
}

func isRelatedField(name string) bool {
	return name == "type" || isPlaceField(name)
}

func relatedQuery(kind pageKind, name, from, to string) string {
	table, links, filter := "place", "place_parent", ""
	amount := `TOTAL((SELECT SUM(amount) FROM "` + name + `" WHERE value = o.value))`
	if name == "type" {
		table, links, filter = "type", "type_parent", kind.typeFilter(name)
		amount = "SUM(o.amount)"
	}
	return `SELECT o.label FROM "` + table + `" o WHERE o.id IN (` +
		`SELECT l.` + to + ` FROM "` + table + `" i JOIN "` + links + `" l ON l.` + from + ` = i.id` +
		` WHERE i.label COLLATE NOCASE = ?1 AND i.label = ?1)` +
		` AND o.label IS NOT NULL AND o.label != ?1` + filter +
		` GROUP BY o.label ORDER BY ` + amount + ` DESC, o.label LIMIT ?2`
}

func (s *server) relatedLabels(r *http.Request, query, value string) ([]string, error) {
	rows, err := s.db.QueryContext(r.Context(), query, value, relatedLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	labels := make([]string, 0, relatedLimit)
	for rows.Next() {
		var label string
		if err := rows.Scan(&label); err != nil {
			return nil, err
		}
		labels = append(labels, label)
	}
	return labels, rows.Err()
}

func (s *server) related(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("field")
	kind := kindOf(r)
	known := slices.ContainsFunc(kind.fields, func(f field) bool { return f.Name == name })
	if !known || !isRelatedField(name) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown field"})
		return
	}
	value := r.URL.Query().Get("value")

	var result related
	var err error
	result.Parents, err = s.relatedLabels(r, relatedQuery(kind, name, "child_id", "parent_id"), value)
	if err == nil {
		result.Children, err = s.relatedLabels(r, relatedQuery(kind, name, "parent_id", "child_id"), value)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "sqlite query failed", err)
		return
	}
	if name == "type" && value == kind.rootName {
		result.Parents = []string{}
	}
	writeJSON(w, http.StatusOK, result)
}
