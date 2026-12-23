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

func page(title, file string, fields []field) http.HandlerFunc {
	tmpl := template.Must(template.ParseFS(templateFS, "templates/layout.html", "templates/"+file))
	return func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, "layout", map[string]any{"Title": title, "Fields": fields}); err != nil {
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
	dbPath := flag.String("db", "../assistant_db/yago4_6_values.db", "path to the SQLite database")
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
	mux.HandleFunc("GET /people", page("People", "people.html", personFields))
	mux.HandleFunc("GET /person-hierarchy", s.personHierarchy(&hierarchyPage{title: "Person Hierarchy", minAmount: 100}))
	mux.HandleFunc("GET /person-hierarchy-full", s.personHierarchy(&hierarchyPage{title: "Person Hierarchy Full"}))
	mux.HandleFunc("GET /entity", s.entity())
	mux.Handle("GET /static/", http.FileServerFS(staticFS))
	mux.HandleFunc("GET /api/triples", s.triples)
	mux.HandleFunc("GET /api/navigation", s.navigation)
	mux.HandleFunc("GET /api/people", s.people)
	mux.HandleFunc("GET /api/random", s.random)
	mux.HandleFunc("GET /api/suggest", s.suggest)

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
