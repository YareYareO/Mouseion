package main

import (
	"net/http"
	"strconv"
)

const rangeLimit = 20

type rankedField struct {
	filter    string
	minAmount int
	rows      int
}

var rankedFields = map[string]rankedField{
	"type":         {filter: " AND is_person = 1", minAmount: 210, rows: 1993},
	"fieldOfWork":  {minAmount: 100, rows: 977},
	"interestedIn": {minAmount: 2, rows: 870},
	"influencedBy": {minAmount: 4, rows: 979},
	"beliefSystem": {minAmount: 1, rows: 904},
}

var eventRankedFields = map[string]rankedField{
	"type":        {filter: " AND is_event = 1", minAmount: 100, rows: 406},
	"follows":     {minAmount: 3, rows: 778},
	"partOf":      {minAmount: 62, rows: 994},
	"participant": {minAmount: 69, rows: 974},
	"winner":      {minAmount: 34, rows: 947},
}

func rangeOffset(rows, from int) int {
	return max(0, rows-rows*from/100-rangeLimit)
}

func (s *server) labelRange(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("field")
	ranked, ok := kindOf(r).ranked[name]
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown field"})
		return
	}
	from, err := strconv.Atoi(r.URL.Query().Get("from"))
	if err != nil || from < 0 || from > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "from must be a percentage"})
		return
	}

	query := `SELECT label FROM "` + name + `" WHERE amount > ? AND label IS NOT NULL` + ranked.filter +
		` GROUP BY label ORDER BY SUM(amount) DESC, label LIMIT ? OFFSET ?`
	rows, err := s.db.QueryContext(r.Context(), query, ranked.minAmount, rangeLimit, rangeOffset(ranked.rows, from))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "sqlite query failed", err)
		return
	}
	defer rows.Close()

	labels := make([]string, 0, rangeLimit)
	for rows.Next() {
		var label string
		if err := rows.Scan(&label); err != nil {
			writeError(w, http.StatusInternalServerError, "sqlite read failed", err)
			return
		}
		labels = append(labels, label)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "sqlite read failed", err)
		return
	}
	writeJSON(w, http.StatusOK, labels)
}
