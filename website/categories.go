package main

import "regexp"

const otherCategory = "Other"

type categorySet struct {
	order []string
	rules []categoryRule
}

type categoryRule struct {
	category string
	pattern  *regexp.Regexp
}

var peopleCategories = categorySet{order: []string{
	"Sports and games",
	"Arts, design and crafts",
	"Music and dance",
	"Film, stage and entertainment",
	"Writing and languages",
	"Media and communication",
	"Politics, government and activism",
	"Military, police and security",
	"Law",
	"Science, education and health",
	"Engineering, technology and transport",
	"Business, finance and work",
	"Religion",
	"Nobility and honours",
	"Fictional, mythical and disputed",
	otherCategory,
}, rules: []categoryRule{
	{"Fictional, mythical and disputed", words(`fictional|hypothetical|disputed|god|goddess|deity|mytholog\w*|legendary|character`)},
	{"Sports and games", words(`\w*player|\w*ball\w*|sport\w*|athlete|cricketer|golfer|curler|\w*gamer|chess|boxer|wrestler|swimmer|cyclist|skier|skater|rower|runner|racer|jockey|coach|referee|umpire|horse trainer|champion|snooker|fencer|gymnast|mountaineer|archer|climber`)},
	{"Religion", words(`catholic|priest|bishop|archbishop|cardinal|pastor|deacon|missionary|religious|muhaddith|anglican|lutheran|orthodox|rabbi|imam|monk|nun|clergy\w*|theolog\w*|astrologer|coadjutor|preacher|abbot|saint`)},
	{"Film, stage and entertainment", words(`actor|actress|film|television|radio|model|youtuber|podcaster|influencer|magician|stunt|camera|gaffer|idol|comedian|circus|entertainer|presenter|announcer|broadcaster|producer|animator|documentarian|make up|performer|socialite`)},
	{"Music and dance", words(`singer|musician|musical|music|composer|dancer|choreographer|bandleader|conductor|instrumentalist|pianist|guitarist|rapper`)},
	{"Military, police and security", words(`military|officer armed forces|armed forces|army|navy|police|spy|warrior|partisan|resistance|combatant|soldier|flight|sailor|sea captain|federal security`)},
	{"Law", words(`jurist|judge|lawyer|barrister|notary|prosecutor|procurator|advocate|justice|solicitor|attorney`)},
	{"Science, education and health", words(`scientist|\w*ologist|physicist|chemist|mathematician|economist|linguist|statistician|scholar|teacher|professor|educator|rector|research\w*|bibliographer|librar\w*|curator|physician|doctor|nurse|director of studies|p[eé]dagogi\w*|acad[eé]mie|studienrat|oberstudienrat|polyglot|astronomer|historian|philosopher|explorer|amtsarzt`)},
	{"Media and communication", words(`journalist|photojournalist|blogger|commentator|media|communicator|moderator|opinion|correspondent|reporter`)},
	{"Writing and languages", words(`writer|author|translator|poet|novelist|copywriter|compiler|editor|playwright`)},
	{"Arts, design and crafts", words(`artist|architect|painter|sculptor|designer|photographer|lithographer|printer|typographer|bookbinder|jewel\w*|watchmaker|tailor|artisan|gallerist|glass|master builder|maker|urban planner|cultural`)},
	{"Engineering, technology and transport", words(`engineer|programmer|technician|mechanic|inventor|pilot|astronaut`)},
	{"Politics, government and activism", words(`politician|official|deputy|senator|president|member of|minister|ministry|mayor|activist|revolutionary|bureaucrat|beamter|\w*beamter|government|secretary|chair|administrator|sovereign|ruler|elector|functionary|diplomat|leader|commies|amtmann|amtshauptmann|oberamtmann|embetsperson|befallningsman|public|chamberlain|court|black rod`)},
	{"Business, finance and work", words(`business\w*|executive|manager|director|accountant|banker|merchant|shopkeeper|laborer|employee|worker|tax\w*|finances|logistician|clerical|collector|waste|peasant|farmer|homemaker|housewife|pensioner|retired|unemployed|expert`)},
	{"Nobility and honours", words(`aristocra\w*|gentry|noble\w*|lady in waiting|hero|medal|cross|geheimrat|knight`)},
}}

var eventCategories = categorySet{order: []string{
	"Sports and games",
	"Music and releases",
	"Festivals and celebrations",
	"Exhibitions and shows",
	"Conferences, meetings and learning",
	"Politics and protest",
	"Crime and justice",
	"Accidents and incidents",
	"Ceremonies and processions",
	"Historical periods",
	"Event formats",
	otherCategory,
}, rules: []categoryRule{
	{"Politics and protest", words(`elections?|political|party conference|state visit|demonstration|protest`)},
	{"Crime and justice", words(`murder|criminal|lawsuit|pogrom|witchcraft|cold case`)},
	{"Accidents and incidents", words(`crash|incident|accident|disaster`)},
	{"Festivals and celebrations", words(`festival|carnival|fair|romería|pageant|pride parade|party`)},
	{"Ceremonies and processions", words(`ceremony|pastoral|processional`)},
	{"Music and releases", words(`concert|music|rapping|album|single`)},
	{"Exhibitions and shows", words(`exhibition|show|performance`)},
	{"Sports and games", words(`olympic|olympiad|championship|sports?|games?|competition`)},
	{"Conferences, meetings and learning", words(`conference|meeting|summit|congress|workshop|hackathon|webinar|talk|camp`)},
	{"Historical periods", words(`year|era`)},
	{"Event formats", words(`recurring|in person|online|hybrid`)},
}}

var workCategories = categorySet{order: []string{
	"Books and writing",
	"Periodicals and web",
	"Music",
	"Film, television and video",
	"Art and design",
	"Games, software and toys",
	"Manuscripts and inscriptions",
	"Government and official",
	"Ideas, language and style",
	"Collections and adaptations",
	otherCategory,
}, rules: []categoryRule{
	{"Manuscripts and inscriptions", words(`manuscript|papyrus|ogham|codex|stamp seal`)},
	{"Government and official", words(`government\w*|official|legislative|declaration|encyclical|state of the union|press release|standard`)},
	{"Film, television and video", words(`film|films|tvseries|television|video|show|episode|series|broadcasting|hentai|sitcom|drama|program block|magazine format|reportage`)},
	{"Music", words(`music\w*|album|single|play|song|opera|score|march|melodifestivalen|eurovision|chamber|crossover|cover|record chart`)},
	{"Games, software and toys", words(`game\w*|toy|linux|abandonware|card|scale model|replica`)},
	{"Periodicals and web", words(`web\w*|wiki\w*|online|podcast|internet|encyclopedia|news|death notice|letter|presentation|course`)},
	{"Books and writing", words(`book|written|fiction|taxonomic|epic|poetry|couplet|ruba'?i|narrative|atlas|text|sheet|humor|saying|testimony`)},
	{"Art and design", words(`art|artwork|visual|cityscape|design|typeface|logo|plaquette|portfolio|scherenschnitte|infographics|fashion|fittings|holy well|map|monster|steampunk`)},
	{"Ideas, language and style", words(`hypothesis|language|style|epithet|cultural|method`)},
	{"Collections and adaptations", words(`collection|group of works|translated|translation|adaptation|work\w*`)},
}}

var placeCategories = categorySet{order: []string{
	"Regions and divisions",
	"Landforms and water",
	"Parks and nature",
	"Buildings and human-made places",
	"Settlements",
	"Astronomy",
	"Organizations",
	"Fictional and conceptual",
	otherCategory,
}, rules: []categoryRule{
	{"Organizations", words(`organization|tribes`)},
	{"Fictional and conceptual", words(`fictional|mythical|circle of latitude|mineral index`)},
	{"Astronomy", words(`astronomical`)},
	{"Buildings and human-made places", words(`human made|campus|pitch|tourist|logradouro|artificial|oil field|open space`)},
	{"Parks and nature", words(`park|green|grove|meadow|glade|biotope|marsh|mudflat|salt`)},
	{"Landforms and water", words(`landform|upland|lowland|desert|ocean|bank`)},
	{"Settlements", words(`populated|k[oō]iki|village|town|city`)},
	{"Regions and divisions", words(`region\w*|zone|county|subregions|microregions|mesoregions`)},
}}

var organizationCategories = categorySet{order: []string{
	"Business and finance",
	"Government and public bodies",
	"Places and municipalities",
	"Education and research",
	"Religion",
	"Health and emergency",
	"Sports and clubs",
	"Arts, media and culture",
	"Politics, military and crime",
	"Societies and associations",
	otherCategory,
}, rules: []categoryRule{
	{"Places and municipalities", words(`also a place|municipality|municipalities|town|towns|city|cities|village|borough|township|ward|prefectures`)},
	{"Religion", words(`church|synagogue|religious|congregation`)},
	{"Health and emergency", words(`health|hospitalier|hospital|nhs|fire|rescue|snsm|salud`)},
	{"Politics, military and crime", words(`political|armed|military|resistance|criminal|intelligence|police|secret|parliament|advocacy|peace`)},
	{"Government and public bodies", words(`government\w*|public|council|councils|district|judiciary|directorate|delegation|assembly|state|syndicat|committee|regulatory|accrediting|standards|meteorological|postal|international`)},
	{"Education and research", words(`research|academic|student\w*|study|herbarium|scientific|education|bildung|station`)},
	{"Sports and clubs", words(`team|sports?|club|esports`)},
	{"Business and finance", words(`corporation|commercial|stock|financial|shopping|shipyard|distillery|company|kabushiki|manufactory|workshop|shop|chamber of commerce|service|consortium|cooperatives|charitable|fund|copyright|bicycle`)},
	{"Arts, media and culture", words(`museum|art|arts|broadcaster|performing|music|aquarium|community cent\w*|cent(er|re)`)},
	{"Societies and associations", words(`society|association|organi[sz]ation|union|order|family|clan|lineage|group|collective|alliance|syndicate|membership|institution|manorialism|hackerspace|user group|board|fraternal|nation`)},
}}

func words(alternatives string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(^|[^\pL])(` + alternatives + `)($|[^\pL])`)
}

func (c categorySet) category(name string) string {
	name = separators.ReplaceAllString(name, " ")
	for _, rule := range c.rules {
		if rule.pattern.MatchString(name) {
			return rule.category
		}
	}
	return otherCategory
}

var separators = regexp.MustCompile(`[_\-]+`)
