package main

import (
	"bytes"
	"database/sql"
	"embed"
	"flag"
	"html/template"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

type server struct {
	db        *sql.DB
	qleverURL string
	client    *http.Client
}

func page(title, file string, form any) http.HandlerFunc {
	tmpl := template.Must(template.ParseFS(templateFS, "templates/layout.html", "templates/"+file))
	return func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, "layout", map[string]any{"Title": title, "Form": form}); err != nil {
			log.Printf("render %s: %v", file, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		buf.WriteTo(w)
	}
}

func main() {
	addr := flag.String("addr", "localhost:8080", "listen address")
	dbPath := flag.String("db", "../assistant_db/assistant.db", "path to the SQLite database")
	qleverURL := flag.String("qlever", "http://localhost:9004", "QLever endpoint")
	flag.Parse()

	db, err := sql.Open("sqlite3", "file:"+*dbPath+"?mode=ro")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("open %s: %v", *dbPath, err)
	}

	s := &server{
		db:        db,
		qleverURL: *qleverURL,
		client:    &http.Client{Timeout: 30 * time.Second},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", page("Home", "home.html", nil))
	mux.HandleFunc("GET /people", page("People", "search.html", peopleForm))
	mux.HandleFunc("GET /events", page("Event", "search.html", eventForm))
	mux.HandleFunc("GET /works", page("Creative Work", "search.html", workForm))
	mux.HandleFunc("GET /places", page("Place", "search.html", placeForm))
	mux.HandleFunc("GET /organizations", page("Organization", "search.html", organizationForm))
	mux.HandleFunc("GET /person-hierarchy", s.hierarchy(&hierarchyPage{title: "Person Hierarchy", kind: peopleKind, categories: peopleCategories, minAmount: 100}))
	mux.HandleFunc("GET /person-hierarchy-full", s.hierarchy(&hierarchyPage{title: "Person Hierarchy Full", kind: peopleKind, categories: peopleCategories}))
	mux.HandleFunc("GET /event-hierarchy", s.hierarchy(&hierarchyPage{title: "Event Hierarchy", kind: eventKind, categories: eventCategories, minAmount: 100}))
	mux.HandleFunc("GET /event-hierarchy-full", s.hierarchy(&hierarchyPage{title: "Event Hierarchy Full", kind: eventKind, categories: eventCategories}))
	mux.HandleFunc("GET /creative-work-hierarchy", s.hierarchy(&hierarchyPage{title: "Creative Work Hierarchy", kind: workKind, categories: workCategories, minAmount: 100}))
	mux.HandleFunc("GET /creative-work-hierarchy-full", s.hierarchy(&hierarchyPage{title: "Creative Work Hierarchy Full", kind: workKind, categories: workCategories}))
	mux.HandleFunc("GET /place-hierarchy", s.hierarchy(&hierarchyPage{title: "Place Hierarchy", kind: placeKind, categories: placeCategories, minAmount: 100}))
	mux.HandleFunc("GET /place-hierarchy-full", s.hierarchy(&hierarchyPage{title: "Place Hierarchy Full", kind: placeKind, categories: placeCategories}))
	mux.HandleFunc("GET /organization-hierarchy", s.hierarchy(&hierarchyPage{title: "Organization Hierarchy", kind: organizationKind, categories: organizationCategories, minAmount: 100}))
	mux.HandleFunc("GET /organization-hierarchy-full", s.hierarchy(&hierarchyPage{title: "Organization Hierarchy Full", kind: organizationKind, categories: organizationCategories}))
	mux.HandleFunc("GET /entity", s.entity())
	mux.Handle("GET /static/", http.FileServerFS(staticFS))
	mux.HandleFunc("GET /api/people", s.people)
	mux.HandleFunc("GET /api/events", s.events)
	mux.HandleFunc("GET /api/works", s.works)
	mux.HandleFunc("GET /api/places", s.places)
	mux.HandleFunc("GET /api/organizations", s.organizations)
	mux.HandleFunc("GET /api/random", s.random)
	mux.HandleFunc("GET /api/suggest", s.suggest)
	mux.HandleFunc("GET /api/range", s.labelRange)
	mux.HandleFunc("GET /api/related", s.related)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Printf("listening on http://%s", *addr)
	log.Fatal(srv.ListenAndServe())
}
