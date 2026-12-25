package main

import (
	"database/sql"
	"errors"
	"math/rand/v2"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const randomAttempts = 30

var leadingYear = regexp.MustCompile(`^-?\d{4}`)

var errNoValue = errors.New("no usable value found")

func (s *server) random(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("field")
	kind := kindOf(r)
	index := slices.IndexFunc(kind.fields, func(f field) bool { return f.Name == name })
	if index < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown field"})
		return
	}
	f := kind.fields[index]

	for range randomAttempts {
		if f.Range {
			from, fromOK, ok := s.randomYear(w, r, f.Name)
			if !ok {
				return
			}
			to, toOK, ok := s.randomYear(w, r, f.Name)
			if !ok {
				return
			}
			if fromOK && toOK {
				writeJSON(w, http.StatusOK, map[string]int{"from": min(from, to), "to": max(from, to)})
				return
			}
			continue
		}

		value, ok := s.randomValue(w, r, f.Name)
		if !ok {
			return
		}
		if value != "" && value == strings.TrimSpace(value) {
			writeJSON(w, http.StatusOK, map[string]string{"value": value})
			return
		}
	}
	writeError(w, http.StatusBadGateway, "no random value", errNoValue)
}

func (s *server) randomYear(w http.ResponseWriter, r *http.Request, name string) (int, bool, bool) {
	value, ok := s.randomValue(w, r, name)
	if !ok {
		return 0, false, false
	}
	year, err := strconv.Atoi(leadingYear.FindString(value))
	return year, err == nil, true
}

func (s *server) randomValue(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	column, filter := "label", " AND label IS NOT NULL"
	if isTextField(name) || isRangeField(name) {
		column, filter = "value", ""
	}
	filter += " AND amount > 0"

	var maxID int64
	if err := s.db.QueryRowContext(r.Context(), `SELECT max(id) FROM "`+name+`"`).Scan(&maxID); err != nil {
		writeError(w, http.StatusInternalServerError, "sqlite query failed", err)
		return "", false
	}
	var value sql.NullString
	err := s.db.QueryRowContext(r.Context(), `SELECT `+column+` FROM "`+name+`" WHERE id >= ?`+filter+kindOf(r).typeFilter(name)+` ORDER BY id LIMIT 1`, rand.Int64N(maxID)+1).Scan(&value)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusInternalServerError, "sqlite read failed", err)
		return "", false
	}
	return value.String, true
}
