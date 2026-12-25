package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const entityLimit = 10000

var predicateOrder = []string{
	"type", "subClassOf", "label", "comment", "alternateName", "birthDate", "deathDate", "floruit",
	"startDate", "endDate", "publishedOn", "birthPlace", "deathPlace", "burialPlace", "location",
	"is_inside", "locationCreated", "contentLocation", "address", "postalCode", "geo", "neighbor",
	"capital", "flowsInto", "highestPoint", "lowestPoint", "terminus", "url", "image", "logo",
	"slogan", "gender", "givenName", "familyName", "deathCause", "nationality", "nativeLanguage",
	"knowsLanguage", "hairColor", "eyeColor", "hasFather", "hasMother", "spouse", "partner",
	"alumniOf", "academicDegree", "doctoralAdvisor", "studentOf", "worksFor", "memberOf",
	"candidateIn", "playsIn", "sportNumber", "instrument", "fieldOfWork", "interestedIn",
	"beliefSystem", "influencedBy", "representedBy", "award", "notableWork", "appearsIn", "about",
	"creator", "director", "performer", "musicBy", "lyricist", "illustrator", "editor", "artDirector",
	"directorOfPhotography", "productionCompany", "publisher", "manufacturer", "inLanguage",
	"numberOfPages", "numberOfSeasons", "numberOfEpisodes", "duration", "material", "color",
	"organizer", "participant", "winner", "sponsor", "follows", "partOf", "twinnedWith", "leader",
	"officialLanguage", "ownedBy", "namedAfter", "area", "elevation", "length", "mass",
	"populationNumber", "malePopulation", "femalePopulation", "studentsCount", "numberOfEmployees",
	"maximumAttendeeCapacity",
}

var trailingPredicates = []string{
	"isbn", "gtin", "leiCode", "iataCode", "icaoCode", "duns", "iswcCode", "height", "width",
	"sameAs",
}

func predicateRank(iri string) int {
	name := iri[strings.LastIndexAny(iri, "/#")+1:]
	if rank := slices.Index(predicateOrder, name); rank >= 0 {
		return rank
	}
	if rank := slices.Index(trailingPredicates, name); rank >= 0 {
		return len(predicateOrder) + 1 + rank
	}
	return len(predicateOrder)
}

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

	Color int  `json:"-"`
	Span  int  `json:"-"`
	Start bool `json:"-"`
}

func (t triple) WebAddress() string {
	if slices.Contains([]string{"url", "image", "logo"}, strings.TrimPrefix(t.P.Value, prefixes["schema"])) && validIRI(t.O.Value) {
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

const predicateColors = 5

func colorPredicates(sections []tripleSection) {
	neighbors := make(map[string][]string)
	var names []string
	for _, section := range sections {
		previous := ""
		for _, t := range section.Triples {
			name := t.P.String()
			if name == previous {
				continue
			}
			if _, known := neighbors[name]; !known {
				neighbors[name] = nil
				names = append(names, name)
			}
			if previous != "" {
				neighbors[name] = append(neighbors[name], previous)
				neighbors[previous] = append(neighbors[previous], name)
			}
			previous = name
		}
	}

	colors := make(map[string]int)
	last := predicateColors - 1
	for _, name := range names {
		used := make(map[int]bool)
		for _, neighbor := range neighbors[name] {
			if color, ok := colors[neighbor]; ok {
				used[color] = true
			}
		}
		color := (last + 1) % predicateColors
		for tries := 0; used[color] && tries < predicateColors; tries++ {
			color = (color + 1) % predicateColors
		}
		colors[name], last = color, color
	}

	for _, section := range sections {
		for i := range section.Triples {
			section.Triples[i].Color = colors[section.Triples[i].P.String()]
		}
	}
}

const (
	repeatAbove = 21
	repeatEvery = 10
)

func spanPredicates(triples []triple) {
	for first := 0; first < len(triples); {
		end := first + 1
		for end < len(triples) && triples[end].P.String() == triples[first].P.String() {
			end++
		}
		step := end - first
		if step > repeatAbove {
			step = repeatEvery
		}
		triples[first].Start = true
		for i := first; i < end; i += step {
			triples[i].Span = min(step, end-i)
		}
		first = end
	}
}

func (s *server) triplesWhere(w http.ResponseWriter, r *http.Request, pattern string) ([]triple, bool) {
	query := "SELECT ?s ?p ?o WHERE { " + pattern + " FILTER(?p != <" + prefixes["yago"] + "connectionCount> && ?p != <" + prefixes["yago"] + "siteLinks>) } ORDER BY ?p LIMIT " + strconv.Itoa(entityLimit+1)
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
			slices.SortStableFunc(triples, func(a, b triple) int {
				return predicateRank(a.P.Value) - predicateRank(b.P.Value)
			})
			spanPredicates(triples)
			sections[i].Triples = triples
		}
		colorPredicates(sections)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		data := map[string]any{"Title": cleanIRI(iri), "Sections": sections, "Limit": entityLimit}
		if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
			log.Printf("render entity.html: %v", err)
		}
	}
}
