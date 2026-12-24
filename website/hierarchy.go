package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const hierarchyQuery = `PREFIX rdfs: <http://www.w3.org/2000/01/rdf-schema#>
PREFIX schema: <http://schema.org/>
SELECT ?child ?parent WHERE {
  ?child rdfs:subClassOf* %[1]s .
  ?child rdfs:subClassOf ?parent .
  ?parent rdfs:subClassOf* %[1]s .
}`

type classInfo struct {
	label  string
	amount int64
	listed bool
}

type edge struct {
	child, parent string
}

func classIRI(prefixedName string) string {
	prefix, name, _ := strings.Cut(prefixedName, ":")
	return prefixes[prefix] + name
}

type hierarchyPage struct {
	title      string
	kind       pageKind
	categories categorySet
	minAmount  int64
	mu         sync.Mutex
	plain      []byte
	zipped     []byte
	built      time.Time
}

func contractHierarchy(classes map[string]classInfo, edges []edge, minAmount int64, root string) []edge {
	parents := make(map[string][]string)
	for _, e := range edges {
		parents[e.child] = append(parents[e.child], e.parent)
	}
	shown := func(iri string) bool {
		return iri == root || classes[iri].amount > minAmount
	}

	var contracted []edge
	for child := range classes {
		if child == root || !shown(child) {
			continue
		}
		seen := map[string]bool{child: true}
		stack := []string{child}
		for len(stack) > 0 {
			node := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, parent := range parents[node] {
				if seen[parent] {
					continue
				}
				seen[parent] = true
				if shown(parent) {
					contracted = append(contracted, edge{child, parent})
				} else {
					stack = append(stack, parent)
				}
			}
		}
	}
	return contracted
}

func className(iri string, classes map[string]classInfo) string {
	if label := classes[iri].label; label != "" {
		return label
	}
	return strings.ReplaceAll(iri[strings.LastIndexByte(iri, '/')+1:], "_", " ")
}

func capitalize(name string) string {
	first, size := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(first)) + name[size:]
}

func renderHierarchy(classes map[string]classInfo, edges []edge, root string, categories categorySet) template.HTML {
	children := make(map[string][]string)
	for _, e := range edges {
		if e.child != e.parent {
			children[e.parent] = append(children[e.parent], e.child)
		}
	}
	for _, list := range children {
		slices.SortFunc(list, func(a, b string) int {
			if classes[a].amount != classes[b].amount {
				if classes[a].amount > classes[b].amount {
					return -1
				}
				return 1
			}
			return strings.Compare(a, b)
		})
	}

	owner := map[string]string{root: ""}
	queue := []string{root}
	for i := 0; i < len(queue); i++ {
		for _, child := range children[queue[i]] {
			if _, seen := owner[child]; !seen {
				owner[child] = queue[i]
				queue = append(queue, child)
			}
		}
	}

	var out bytes.Buffer
	var write func(iri, parent string)
	write = func(iri, parent string) {
		text := html.EscapeString(capitalize(className(iri, classes)))
		if info := classes[iri]; info.listed {
			text += " (" + strconv.FormatInt(info.amount, 10) + ")"
		}
		list := children[iri]
		switch {
		case len(list) == 0:
			out.WriteString("<li>" + text)
		case owner[iri] != parent:
			out.WriteString("<li>" + text + " [subtypes listed under " + html.EscapeString(className(owner[iri], classes)) + "]")
		default:
			out.WriteString("<li><details>")
			out.WriteString("<summary>" + text + "</summary><ul>\n")
			for _, child := range list {
				write(child, iri)
			}
			out.WriteString("</ul></details>")
		}
		out.WriteString("</li>\n")
	}
	groups := make(map[string][]string)
	for _, child := range children[root] {
		name := categories.category(className(child, classes))
		groups[name] = append(groups[name], child)
	}

	out.WriteString("<p><strong>" + html.EscapeString(className(root, classes)))
	if info := classes[root]; info.listed {
		out.WriteString(" (" + strconv.FormatInt(info.amount, 10) + ")")
	}
	out.WriteString("</strong></p>\n<ul>\n")
	for _, group := range categories.order {
		list := groups[group]
		if len(list) == 0 {
			continue
		}
		slices.SortFunc(list, func(a, b string) int {
			return strings.Compare(strings.ToLower(className(a, classes)), strings.ToLower(className(b, classes)))
		})
		out.WriteString("<li><details><summary>" + html.EscapeString(group) + "</summary><ul>\n")
		for _, child := range list {
			write(child, root)
		}
		out.WriteString("</ul></details></li>\n")
	}
	out.WriteString("</ul>")
	return template.HTML(out.String())
}

func (s *server) classTypes(ctx context.Context, flag string) (map[string]classInfo, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT value, COALESCE(label, ''), amount FROM "type" WHERE `+flag+` = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	classes := make(map[string]classInfo)
	for rows.Next() {
		var iri string
		info := classInfo{listed: true}
		if err := rows.Scan(&iri, &info.label, &info.amount); err != nil {
			return nil, err
		}
		classes[iri] = info
	}
	return classes, rows.Err()
}

func (s *server) subclassEdges(ctx context.Context, root string) ([]edge, error) {
	form := url.Values{"query": {fmt.Sprintf(hierarchyQuery, root)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.qleverURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/sparql-results+json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("qlever returned " + resp.Status)
	}

	var result struct {
		Results struct {
			Bindings []struct {
				Child, Parent struct {
					Value string `json:"value"`
				}
			} `json:"bindings"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	edges := make([]edge, 0, len(result.Results.Bindings))
	for _, b := range result.Results.Bindings {
		edges = append(edges, edge{b.Child.Value, b.Parent.Value})
	}
	return edges, nil
}

func (s *server) buildHierarchy(ctx context.Context, page *hierarchyPage) error {
	page.mu.Lock()
	defer page.mu.Unlock()
	if page.plain != nil {
		return nil
	}

	classes, err := s.classTypes(ctx, page.kind.flag)
	if err != nil {
		return err
	}
	edges, err := s.subclassEdges(ctx, page.kind.root)
	if err != nil {
		return err
	}
	root := classIRI(page.kind.root)
	if page.minAmount > 0 {
		edges = contractHierarchy(classes, edges, page.minAmount, root)
	}

	tmpl, err := template.ParseFS(templateFS, "templates/layout.html", "templates/hierarchy.html")
	if err != nil {
		return err
	}
	var plain, zipped bytes.Buffer
	data := map[string]any{"Title": page.title, "Tree": renderHierarchy(classes, edges, root, page.categories), "Lazy": page.minAmount == 0}
	if err := tmpl.ExecuteTemplate(&plain, "layout", data); err != nil {
		return err
	}
	compressor := gzip.NewWriter(&zipped)
	if _, err := compressor.Write(plain.Bytes()); err != nil {
		return err
	}
	if err := compressor.Close(); err != nil {
		return err
	}
	page.plain, page.zipped, page.built = plain.Bytes(), zipped.Bytes(), time.Now()
	return nil
}

func (s *server) hierarchy(page *hierarchyPage) http.HandlerFunc {
	go func() {
		if err := s.buildHierarchy(context.Background(), page); err != nil {
			log.Printf("build %s: %v", page.title, err)
		}
	}()
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.buildHierarchy(r.Context(), page); err != nil {
			writeError(w, http.StatusBadGateway, "page could not be built", err)
			return
		}
		body := page.plain
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Vary", "Accept-Encoding")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			body = page.zipped
		}
		http.ServeContent(w, r, "", page.built, bytes.NewReader(body))
	}
}
