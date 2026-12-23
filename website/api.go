package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

const triplesQuery = `SELECT ?s ?p ?o WHERE { ?s ?p ?o } LIMIT 10`

const navigationQuery = `SELECT id, name, table_name FROM table_navigation ORDER BY id LIMIT 10`

type navigationRow struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	TableName string `json:"table_name"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string, err error) {
	log.Printf("%s: %v", message, err)
	writeJSON(w, status, map[string]string{"error": message})
}

func (s *server) queryQLever(w http.ResponseWriter, r *http.Request, query string) (*http.Response, bool) {
	form := url.Values{"query": {query}}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, s.qleverURL, strings.NewReader(form.Encode()))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "invalid qlever request", err)
		return nil, false
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/sparql-results+json")

	resp, err := s.client.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, "qlever is not reachable", err)
		return nil, false
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		log.Printf("qlever response: %s", body)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "qlever returned " + resp.Status})
		return nil, false
	}
	return resp, true
}

func (s *server) triples(w http.ResponseWriter, r *http.Request) {
	resp, ok := s.queryQLever(w, r, triplesQuery)
	if !ok {
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/sparql-results+json")
	if _, err := io.Copy(w, resp.Body); err != nil {
		log.Printf("copy qlever response: %v", err)
	}
}

func (s *server) navigation(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), navigationQuery)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "sqlite query failed", err)
		return
	}
	defer rows.Close()

	result := make([]navigationRow, 0, 10)
	for rows.Next() {
		var row navigationRow
		if err := rows.Scan(&row.ID, &row.Name, &row.TableName); err != nil {
			writeError(w, http.StatusInternalServerError, "sqlite read failed", err)
			return
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "sqlite read failed", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
