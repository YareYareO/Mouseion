package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode"
)

const entityLimit = 10000

type term struct {
	Type  string `json:"type"`
	Value string `json:"value"`
	Lang  string `json:"xml:lang"`
}

func cleanIRI(iri string) string {
	name := strings.TrimRight(iri, "/#")
	name = name[strings.LastIndexAny(name, "/#")+1:]
	return strings.ReplaceAll(name, "_", " ")
}

func (t term) IsEntity() bool {
	return t.Type == "uri" && (strings.HasPrefix(t.Value, prefixes["yago"]) || strings.HasPrefix(t.Value, prefixes["schema"]))
}

func (t term) String() string {
	if t.Type == "uri" {
		return cleanIRI(t.Value)
	}
	if t.Lang != "" {
		return t.Value + " @" + t.Lang
	}
	return t.Value
}

type triple struct {
	S term `json:"s"`
	P term `json:"p"`
	O term `json:"o"`
}

func (t triple) WebAddress() string {
	if t.P.Value == prefixes["schema"]+"url" && validIRI(t.O.Value) {
		return t.O.Value
	}
	return ""
}

type tripleSection struct {
	Title     string
	Subject   bool
	Object    bool
	Triples   []triple
	Truncated bool
}

func validIRI(value string) bool {
	if !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
		return false
	}
	return strings.IndexFunc(value, func(c rune) bool {
		return unicode.IsSpace(c) || unicode.IsControl(c) || strings.ContainsRune("<>\"{}|^`\\", c)
	}) < 0
}

func (s *server) triplesWhere(w http.ResponseWriter, r *http.Request, pattern string) ([]triple, bool) {
	query := "SELECT ?s ?p ?o WHERE { " + pattern + " } ORDER BY ?p LIMIT " + strconv.Itoa(entityLimit+1)
	resp, ok := s.queryQLever(w, r, query)
	if !ok {
		return nil, false
	}
	defer resp.Body.Close()

	var result struct {
		Results struct {
			Bindings []triple `json:"bindings"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		writeError(w, http.StatusBadGateway, "invalid qlever response", err)
		return nil, false
	}
	return result.Results.Bindings, true
}

func (s *server) entity() http.HandlerFunc {
	tmpl := template.Must(template.ParseFS(templateFS, "templates/layout.html", "templates/entity.html"))
	return func(w http.ResponseWriter, r *http.Request) {
		iri := r.URL.Query().Get("iri")
		if !validIRI(iri) {
			http.Error(w, "invalid iri", http.StatusBadRequest)
			return
		}

		sections := []tripleSection{{Title: "As subject", Object: true}, {Title: "As object", Subject: true}}
		patterns := []string{
			"VALUES ?s { <" + iri + "> } ?s ?p ?o .",
			"VALUES ?o { <" + iri + "> } ?s ?p ?o .",
		}
		for i, pattern := range patterns {
			triples, ok := s.triplesWhere(w, r, pattern)
			if !ok {
				return
			}
			if len(triples) > entityLimit {
				triples, sections[i].Truncated = triples[:entityLimit], true
			}
			sections[i].Triples = triples
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		data := map[string]any{"Title": "Single Entity", "Name": cleanIRI(iri), "Sections": sections, "Limit": entityLimit}
		if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
			log.Printf("render entity.html: %v", err)
		}
	}
}
