package main

import (
	"sort"
	"strings"
)

var prefixes = map[string]string{
	"rdf":    "http://www.w3.org/1999/02/22-rdf-syntax-ns#",
	"rdfs":   "http://www.w3.org/2000/01/rdf-schema#",
	"schema": "http://schema.org/",
	"yago":   "http://yago-knowledge.org/resource/",
}

var predicatePrefixes = map[string]string{
	"type":                  "rdf",
	"alumniOf":              "schema",
	"birthDate":             "schema",
	"birthPlace":            "schema",
	"deathDate":             "schema",
	"deathPlace":            "schema",
	"familyName":            "schema",
	"gender":                "schema",
	"givenName":             "schema",
	"knowsLanguage":         "schema",
	"memberOf":              "schema",
	"nationality":           "schema",
	"spouse":                "schema",
	"worksFor":              "schema",
	"instrument":            "schema",
	"academicDegree":        "yago",
	"appearsIn":             "yago",
	"beliefSystem":          "yago",
	"burialPlace":           "yago",
	"candidateIn":           "yago",
	"deathCause":            "yago",
	"doctoralAdvisor":       "yago",
	"eyeColor":              "yago",
	"fieldOfWork":           "yago",
	"floruit":               "yago",
	"hairColor":             "yago",
	"hasFather":             "yago",
	"hasMother":             "yago",
	"influencedBy":          "yago",
	"interestedIn":          "yago",
	"nativeLanguage":        "yago",
	"notableWork":           "yago",
	"partner":               "yago",
	"playsIn":               "yago",
	"representedBy":         "yago",
	"studentOf":             "yago",
	"sportNumber":           "yago",
	"location":              "schema",
	"organizer":             "schema",
	"startDate":             "schema",
	"endDate":               "schema",
	"follows":               "yago",
	"partOf":                "yago",
	"participant":           "yago",
	"winner":                "yago",
	"award":                 "yago",
	"sponsor":               "schema",
	"neighbor":              "yago",
	"flowsInto":             "yago",
	"highestPoint":          "yago",
	"capital":               "yago",
	"leader":                "yago",
	"officialLanguage":      "yago",
	"ownedBy":               "yago",
	"twinnedWith":           "yago",
	"terminus":              "yago",
	"namedAfter":            "yago",
	"inLanguage":            "schema",
	"locationCreated":       "schema",
	"director":              "schema",
	"musicBy":               "schema",
	"performer":             "schema",
	"publisher":             "schema",
	"productionCompany":     "schema",
	"lyricist":              "schema",
	"illustrator":           "schema",
	"editor":                "schema",
	"about":                 "schema",
	"contentLocation":       "schema",
	"color":                 "schema",
	"material":              "schema",
	"manufacturer":          "schema",
	"creator":               "yago",
	"publishedOn":           "yago",
	"directorOfPhotography": "yago",
}

func prefixed(predicate string) string {
	return predicatePrefixes[predicate] + ":" + predicate
}

func prefixHeader() string {
	names := make([]string, 0, len(prefixes))
	for name := range prefixes {
		names = append(names, name)
	}
	sort.Strings(names)
	var header strings.Builder
	for _, name := range names {
		header.WriteString("PREFIX " + name + ": <" + prefixes[name] + ">\n")
	}
	return header.String()
}
