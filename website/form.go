package main

type fieldGroup struct {
	Title  string
	Fields []field
}

type searchForm struct {
	Kind        string
	DefaultType string
	Open        []fieldGroup
	Collapsed   []fieldGroup
}

func (f searchForm) fields() []field {
	var fields []field
	for _, groups := range [][]fieldGroup{f.Open, f.Collapsed} {
		for _, g := range groups {
			fields = append(fields, g.Fields...)
		}
	}
	return fields
}

func group(title string, names ...string) fieldGroup {
	fields := make([]field, 0, len(names))
	for _, name := range names {
		_, slider := rankedFields[name]
		if _, ok := eventRankedFields[name]; ok {
			slider = true
		}
		fields = append(fields, field{Name: name, Range: isRangeField(name), Slider: slider})
	}
	return fieldGroup{Title: title, Fields: fields}
}

var eventForm = searchForm{
	Kind:        "events",
	DefaultType: "Event",
	Open: []fieldGroup{
		group("General", "type", "organizer"),
		group("Where and when", "location", "startDate", "endDate"),
		group("Related events", "follows", "partOf"),
		group("Participation", "participant", "winner"),
	},
}

var peopleForm = searchForm{
	Kind:        "people",
	DefaultType: "Person",
	Open: []fieldGroup{
		group("General", "type", "gender"),
		group("Life", "birthDate", "birthPlace", "deathDate", "deathPlace"),
		group("Interests and beliefs", "fieldOfWork", "interestedIn", "influencedBy", "beliefSystem"),
	},
	Collapsed: []fieldGroup{
		group("More about life", "burialPlace", "floruit"),
		group("Nationality and language", "nationality", "nativeLanguage", "knowsLanguage"),
		group("Name", "givenName", "familyName"),
		group("Family and relationships", "hasFather", "hasMother", "spouse", "partner"),
		group("Education", "alumniOf", "academicDegree", "studentOf", "doctoralAdvisor"),
		group("Career and memberships", "worksFor", "memberOf", "representedBy", "candidateIn"),
		group("Works and performance", "notableWork", "appearsIn", "instrument"),
		group("Sports", "playsIn", "sportNumber"),
		group("Appearance and cause of death", "eyeColor", "hairColor", "deathCause"),
	},
}
