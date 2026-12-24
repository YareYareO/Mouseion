package main

import "net/http"

type pageKind struct {
	name     string
	variable string
	root     string
	flag     string
	fields   []field
	ranked   map[string]rankedField
}

var peopleKind = pageKind{
	name:     "people",
	variable: "?person",
	root:     "schema:Person",
	flag:     "is_person",
	fields:   personFields,
	ranked:   rankedFields,
}

var eventKind = pageKind{
	name:     "events",
	variable: "?event",
	root:     "schema:Event",
	flag:     "is_event",
	fields:   eventForm.fields(),
	ranked:   eventRankedFields,
}

func kindOf(r *http.Request) pageKind {
	if r.URL.Query().Get("kind") == eventKind.name {
		return eventKind
	}
	return peopleKind
}

func (k pageKind) typeFilter(name string) string {
	if name == "type" {
		return " AND " + k.flag + " = 1"
	}
	return ""
}
