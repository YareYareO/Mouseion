package main

import (
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	suggestMinLength = 2
	suggestLimit     = 10
)

func personFilter(name string) string {
	if name == "type" {
		return " AND is_person = 1"
	}
	return ""
}

func (s *server) suggest(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("field")
	known := slices.ContainsFunc(personFields, func(f field) bool { return f.Name == name && !f.Range })
	if !known {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown field"})
		return
	}

	suggestions := make([]string, 0, suggestLimit)
	prefix := strings.TrimLeft(r.URL.Query().Get("q"), " ")
	if utf8.RuneCountInString(prefix) < suggestMinLength {
		writeJSON(w, http.StatusOK, suggestions)
		return
	}

	column := "label"
	if isTextField(name) {
		column = "value"
	}
	query := `SELECT DISTINCT ` + column + ` FROM "` + name + `"` +
		` WHERE ` + column + ` COLLATE NOCASE >= ? AND ` + column + ` COLLATE NOCASE < ?` + personFilter(name) +
		` LIMIT ?`

	rows, err := s.db.QueryContext(r.Context(), query, prefix, prefix+string(utf8.MaxRune), suggestLimit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "sqlite query failed", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var suggestion string
		if err := rows.Scan(&suggestion); err != nil {
			writeError(w, http.StatusInternalServerError, "sqlite read failed", err)
			return
		}
		suggestions = append(suggestions, suggestion)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "sqlite read failed", err)
		return
	}
	writeJSON(w, http.StatusOK, suggestions)
}
