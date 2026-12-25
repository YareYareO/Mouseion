package main

type fieldGroup struct {
	Title  string
	Fields []field
}

type searchForm struct {
	Kind        string
	DefaultType string
	Hierarchy   string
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

func withSliders(ranked map[string]rankedField, form searchForm) searchForm {
	for _, groups := range [][]fieldGroup{form.Open, form.Collapsed} {
		for _, g := range groups {
			for i := range g.Fields {
				_, g.Fields[i].Slider = ranked[g.Fields[i].Name]
			}
		}
	}
	return form
}

func group(title string, names ...string) fieldGroup {
	fields := make([]field, 0, len(names))
	for _, name := range names {
		fields = append(fields, field{Name: name, Range: isRangeField(name), Related: isRelatedField(name)})
	}
	return fieldGroup{Title: title, Fields: fields}
}

var eventForm = withSliders(eventRankedFields, searchForm{
	Kind:        "events",
	DefaultType: "Event",
	Hierarchy:   "event",
	Open: []fieldGroup{
		group("General", "type", "organizer"),
		group("Where and when", "location", "startDate", "endDate"),
		group("Related events", "follows", "partOf"),
		group("Participation", "participant", "winner"),
	},
})

var peopleForm = withSliders(rankedFields, searchForm{
	Kind:        "people",
	DefaultType: "Person",
	Hierarchy:   "person",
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
})

var workForm = withSliders(workRankedFields, searchForm{
	Kind:        "works",
	DefaultType: "Creative work",
	Hierarchy:   "creative-work",
	Open: []fieldGroup{
		group("General", "type", "creator", "inLanguage", "about"),
		group("Where and when", "locationCreated", "location", "startDate"),
		group("People", "performer", "director", "musicBy"),
	},
	Collapsed: []fieldGroup{
		group("Publishing and production", "publisher", "publishedOn", "productionCompany", "endDate"),
		group("Other contributors", "lyricist", "illustrator", "editor", "directorOfPhotography"),
		group("Series and setting", "partOf", "follows", "contentLocation"),
		group("Physical object", "material", "color", "manufacturer"),
	},
})

var placeForm = withSliders(placeRankedFields, searchForm{
	Kind:        "places",
	DefaultType: "Place",
	Hierarchy:   "place",
	Open: []fieldGroup{
		group("General", "type", "location", "neighbor"),
		group("Dates", "startDate", "endDate"),
	},
	Collapsed: []fieldGroup{
		group("Names and geography", "namedAfter", "flowsInto", "highestPoint"),
		group("Government", "capital", "leader", "officialLanguage"),
		group("Ownership and membership", "ownedBy", "memberOf", "partOf"),
		group("Connections", "follows", "twinnedWith", "terminus"),
		group("Buildings and objects", "creator", "material"),
	},
})

var organizationForm = withSliders(organizationRankedFields, searchForm{
	Kind:        "organizations",
	DefaultType: "Organization",
	Hierarchy:   "organization",
	Open: []fieldGroup{
		group("General", "type", "location", "memberOf", "ownedBy"),
		group("Dates", "startDate", "endDate"),
	},
	Collapsed: []fieldGroup{
		group("Structure and history", "partOf", "follows", "namedAfter", "locationCreated", "creator"),
		group("People and activity", "leader", "fieldOfWork", "award", "beliefSystem", "sponsor"),
		group("Other", "officialLanguage", "playsIn"),
	},
})
