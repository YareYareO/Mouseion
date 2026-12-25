package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

const peopleLimit = 20

const maxPage = 1000000

type field struct {
	Name    string
	Range   bool
	Slider  bool
	Related bool
}

var personFields = buildPersonFields()

var yearValue = regexp.MustCompile(`^-?\d{1,4}$`)

func buildPersonFields() []field {
	names := []string{
		"type", "alumniOf", "birthDate", "birthPlace", "deathDate", "deathPlace", "familyName",
		"gender", "givenName", "knowsLanguage", "memberOf", "nationality", "spouse", "worksFor",
		"academicDegree", "appearsIn", "beliefSystem", "burialPlace", "candidateIn", "deathCause",
		"doctoralAdvisor", "eyeColor", "fieldOfWork", "floruit", "hairColor", "hasFather",
		"hasMother", "influencedBy", "interestedIn", "nativeLanguage", "notableWork", "partner",
		"playsIn", "representedBy", "studentOf", "instrument", "sportNumber",
	}
	fields := make([]field, 0, len(names))
	for _, name := range names {
		fields = append(fields, field{Name: name, Range: isRangeField(name)})
	}
	return fields
}

func isRangeField(name string) bool {
	return name == "birthDate" || name == "deathDate" || name == "floruit" || name == "startDate" || name == "endDate"
}

func isPlaceField(name string) bool {
	return name == "birthPlace" || name == "deathPlace" || name == "burialPlace" || name == "location" || name == "locationCreated"
}

func isTextField(name string) bool {
	return name == "familyName" || name == "givenName" || name == "sportNumber"
}

func literal(value string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`).Replace(value) + `"`
}

func yearRange(values map[string][]string, subject string, f field, v string) (string, int, error) {
	var conditions []string
	var years []int
	known := 0
	for _, bound := range []struct{ suffix, operator string }{{"_from", ">="}, {"_to", "<="}} {
		inputs, ok := values[f.Name+bound.suffix]
		if !ok {
			continue
		}
		known++
		input := strings.TrimSpace(inputs[0])
		if input == "" {
			continue
		}
		if !yearValue.MatchString(input) {
			return "", 0, errors.New(f.Name + " years must be whole numbers such as 1987 or -500")
		}
		year, err := strconv.Atoi(input)
		if err != nil {
			return "", 0, err
		}
		years = append(years, year)
		conditions = append(conditions, "YEAR("+v+") "+bound.operator+" "+strconv.Itoa(year))
	}
	if len(conditions) == 0 {
		return "", known, nil
	}
	if len(years) == 2 && years[0] > years[1] {
		return "", 0, errors.New(f.Name + " start year is after end year")
	}
	return "  " + subject + " " + prefixed(f.Name) + " " + v + " .\n  FILTER(" + strings.Join(conditions, " && ") + ")\n", known, nil
}

func buildSearchQuery(kind pageKind, values map[string][]string) (query, countQuery string, err error) {
	subject := kind.variable
	var where strings.Builder
	known := 0
	typed := false
	placed := false
	order := ""
	page := 1
	if inputs, ok := values["page"]; ok {
		known++
		n, err := strconv.Atoi(inputs[0])
		if err != nil || n < 1 || n > maxPage {
			return "", "", errors.New("page must be a number from 1 to " + strconv.Itoa(maxPage))
		}
		page = n
	}
	if inputs, ok := values["sort"]; ok {
		known++
		order = inputs[0]
		if order != "" && order != "alphabetical" && order != "importance" {
			return "", "", errors.New("sort must be alphabetical or importance")
		}
	}
	for i, f := range kind.fields {
		if f.Range {
			clause, count, err := yearRange(values, subject, f, "?v"+strconv.Itoa(i))
			if err != nil {
				return "", "", err
			}
			known += count
			where.WriteString(clause)
			continue
		}
		inputs, ok := values[f.Name]
		if !ok {
			continue
		}
		known++
		for j, input := range inputs {
			value := strings.TrimSpace(input)
			if value == "" {
				continue
			}
			if isTextField(f.Name) {
				where.WriteString("  " + subject + " " + prefixed(f.Name) + " " + literal(value) + " .\n")
				continue
			}
			v := "?v" + strconv.Itoa(i) + "_" + strconv.Itoa(j)
			if f.Name == "type" {
				t := "?t" + strconv.Itoa(j)
				where.WriteString("  " + v + " rdfs:label " + literal(value) + "@en .\n  " + v + " rdfs:subClassOf* " + kind.root + " .\n  " + t + " rdfs:subClassOf* " + v + " .\n  " + subject + " rdf:type " + t + " .\n")
				typed = true
				continue
			}
			path := prefixed(f.Name)
			if isPlaceField(f.Name) {
				path += "/yago:is_inside"
				placed = true
			}
			where.WriteString("  " + v + " rdfs:label " + literal(value) + "@en .\n  " + subject + " " + path + " " + v + " .\n")
		}
	}
	if known != len(values) {
		return "", "", errors.New("unknown parameter")
	}
	if where.Len() == 0 {
		return "", "", errors.New("fill in at least one field")
	}
	switch {
	case typed:
	case placed:
		where.WriteString("  FILTER EXISTS { " + subject + " rdf:type ?t . ?t rdfs:subClassOf* " + kind.root + " . }\n")
	default:
		where.WriteString("  " + subject + " rdf:type ?t .\n  ?t rdfs:subClassOf* " + kind.root + " .\n")
	}
	selected, suffix := subject, ""
	if order == "importance" {
		where.WriteString("  " + subject + " yago:connectionCount ?connections .\n")
		selected, suffix = subject+" ?connections", " ORDER BY DESC(?connections) "+subject
	}
	pattern := " WHERE {\n" + where.String() + "}"
	query = prefixHeader() + "SELECT DISTINCT " + selected + pattern + suffix +
		" LIMIT " + strconv.Itoa(peopleLimit) + " OFFSET " + strconv.Itoa((page-1)*peopleLimit)
	countQuery = prefixHeader() + "SELECT (COUNT(DISTINCT " + subject + ") AS ?total)" + pattern
	return query, countQuery, nil
}

func (s *server) people(w http.ResponseWriter, r *http.Request) {
	s.search(w, r, peopleKind)
}

func (s *server) events(w http.ResponseWriter, r *http.Request) {
	s.search(w, r, eventKind)
}

func (s *server) works(w http.ResponseWriter, r *http.Request) {
	s.search(w, r, workKind)
}

func (s *server) places(w http.ResponseWriter, r *http.Request) {
	s.search(w, r, placeKind)
}

func (s *server) organizations(w http.ResponseWriter, r *http.Request) {
	s.search(w, r, organizationKind)
}

func (s *server) search(w http.ResponseWriter, r *http.Request, kind pageKind) {
	query, countQuery, err := buildSearchQuery(kind, r.URL.Query())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	resp, ok := s.queryQLever(w, r, query)
	if !ok {
		return
	}
	defer resp.Body.Close()

	var result struct {
		Results struct {
			Bindings []map[string]struct {
				Value string `json:"value"`
			} `json:"bindings"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		writeError(w, http.StatusBadGateway, "invalid qlever response", err)
		return
	}

	people := make([]string, 0, len(result.Results.Bindings))
	for _, b := range result.Results.Bindings {
		people = append(people, b[kind.variable[1:]].Value)
	}
	comments, ok := s.englishComments(w, r, people)
	if !ok {
		return
	}
	total, ok := s.countResults(w, r, countQuery)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{kind.name: people, "comments": comments, "total": total, "pageSize": peopleLimit, "query": query})
}

func (s *server) countResults(w http.ResponseWriter, r *http.Request, query string) (int, bool) {
	resp, ok := s.queryQLever(w, r, query)
	if !ok {
		return 0, false
	}
	defer resp.Body.Close()

	var result struct {
		Results struct {
			Bindings []struct {
				Total struct {
					Value int `json:"value,string"`
				}
			} `json:"bindings"`
		} `json:"results"`
	}
	err := json.NewDecoder(resp.Body).Decode(&result)
	if err == nil && len(result.Results.Bindings) != 1 {
		err = errors.New("no count returned")
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "invalid qlever response", err)
		return 0, false
	}
	return result.Results.Bindings[0].Total.Value, true
}

func (s *server) englishComments(w http.ResponseWriter, r *http.Request, people []string) (map[string]string, bool) {
	comments := make(map[string]string, len(people))
	if len(people) == 0 {
		return comments, true
	}
	query := prefixHeader() + "SELECT ?person ?comment WHERE { VALUES ?person { <" + strings.Join(people, "> <") +
		"> } ?person rdfs:comment ?comment . FILTER(LANG(?comment) = \"en\") }"

	resp, ok := s.queryQLever(w, r, query)
	if !ok {
		return nil, false
	}
	defer resp.Body.Close()

	var result struct {
		Results struct {
			Bindings []struct {
				Person, Comment struct {
					Value string `json:"value"`
				}
			} `json:"bindings"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		writeError(w, http.StatusBadGateway, "invalid qlever response", err)
		return nil, false
	}
	for _, b := range result.Results.Bindings {
		comments[b.Person.Value] = b.Comment.Value
	}
	return comments, true
}
