package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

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
