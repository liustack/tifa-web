// Package search answers the search box of the docs in the shape Fumadocs' client reads.
package search

import (
	"strings"

	"github.com/liustack/tifa"

	tifaweb "github.com/liustack/tifa-web"
)

// Result is one line of the search list.
type Result struct {
	ID          string   `json:"id"`
	URL         string   `json:"url"`
	Type        string   `json:"type"`
	Content     string   `json:"content"`
	Breadcrumbs []string `json:"breadcrumbs,omitzero"`
}

// Input is the query string of the search.
type Input struct {
	Query string `json:"query"`
}

// GET finds docs of Tifa and the libraries, in the language of the URL (/zh-CN/api/search for Chinese), by title and headings that contain every word of the query.
func GET(c *tifa.Ctx, in Input) ([]Result, error) {
	words := strings.Fields(strings.ToLower(in.Query))
	out := []Result{}
	if len(words) == 0 {
		return out, nil
	}
	match := func(s string) bool {
		s = strings.ToLower(s)
		for _, w := range words {
			if !strings.Contains(s, w) {
				return false
			}
		}
		return true
	}
	for _, a := range tifaweb.Areas {
		for _, d := range a.SortedDocs(c.Language()) {
			url := a.URL(d)
			// A doc of a library names its library, since the box searches every area.
			crumbs := []string{d.Title}
			if a.Slug != tifaweb.TifaDocs.Slug {
				crumbs = []string{a.Name, d.Title}
			}
			if match(d.Title) {
				out = append(out, Result{ID: a.Slug + "/" + d.ID, URL: url, Type: "page", Content: d.Title, Breadcrumbs: crumbs[:len(crumbs)-1]})
			}
			for _, h := range d.Headings() {
				if h.Depth >= 2 && match(h.Text) {
					out = append(out, Result{ID: a.Slug + "/" + d.ID + "#" + h.ID, URL: url + "#" + h.ID, Type: "heading", Content: h.Text, Breadcrumbs: crumbs})
				}
			}
			if len(out) >= 30 {
				return out, nil
			}
		}
	}
	return out, nil
}
