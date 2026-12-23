package main

import "regexp"

const otherCategory = "Other"

var categoryOrder = []string{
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
}

var categoryRules = []struct {
	category string
	pattern  *regexp.Regexp
}{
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
}

func words(alternatives string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(^|[^\pL])(` + alternatives + `)($|[^\pL])`)
}

func category(name string) string {
	name = separators.ReplaceAllString(name, " ")
	for _, rule := range categoryRules {
		if rule.pattern.MatchString(name) {
			return rule.category
		}
	}
	return otherCategory
}

var separators = regexp.MustCompile(`[_\-]+`)
