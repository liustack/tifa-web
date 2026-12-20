package docs

import (
	"strings"

	"github.com/liustack/tifa"
	"github.com/liustack/tifa/content"

	tifaweb "github.com/liustack/tifa-web"
)

// Layout gives every docs page the page tree for the sidebar, in the language of the page, and
// the version of Tifa the docs are for.
func Layout(c *tifa.Ctx) (Frame, error) { return FrameOf(c, tifaweb.TifaDocs) }

// Frame is what the docs layout shows around a page. The docs of a library have the same one.
type Frame struct {
	Tree Tree `json:"tree"`
	// Name is the title of the sidebar, Version what the docs are of and Repo the address of the
	// repository on GitHub. Only the docs of a library show a Name and a Repo: Tifa's are the site.
	Name    string `json:"name"`
	Version string `json:"version"`
	Repo    string `json:"repo"`
	Library bool   `json:"library"`
}

// FrameOf is the frame of the docs of an area.
func FrameOf(c *tifa.Ctx, a tifaweb.Area) (Frame, error) {
	v, err := a.Version()
	if err != nil {
		return Frame{}, err
	}
	if a.Slug != tifaweb.TifaDocs.Slug {
		v = tifaweb.ShortVersion(v)
	}
	return Frame{Tree: BuildTree(a, c.Language()), Name: a.Name, Version: v, Repo: a.Repository(), Library: a.Slug != tifaweb.TifaDocs.Slug}, nil
}

// Page is what the docs page shows.
type Page struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Body        tifa.HTML         `json:"body"`
	Headings    []content.Heading `json:"headings"`
	// Markdown is the address of the Markdown version of the page, in the language of the page.
	Markdown string `json:"markdown"`
	// Source is the file of the doc in the repository, at the version of the site.
	Source string `json:"source"`
	// Site is the title of the head: Tifa, or the name of the library.
	Site string `json:"site"`
}

// LoadPage finds the doc of the URL below the docs of an area. An empty path, the address of the
// docs themselves, shows the first doc, and the own path of the first doc sends there for good.
func LoadPage(c *tifa.Ctx, a tifaweb.Area, path string) (Page, error) {
	path = strings.Trim(path, "/")
	first := a.First().Path
	if path == first {
		return Page{}, tifa.Redirect(a.Base, 301)
	}
	if path == "" {
		path = first
	}
	d, err := a.Find(c.Language(), path)
	if err != nil {
		return Page{}, err
	}
	md := a.URL(d) + ".md"
	if c.Language() == tifaweb.Chinese {
		md = "/" + c.Language() + md
	}
	source, err := a.SourceURL(d.Source)
	if err != nil {
		return Page{}, err
	}
	return Page{Title: d.Title, Description: d.Description, Body: d.Body(), Headings: d.Headings(), Markdown: md, Source: source, Site: a.Name}, nil
}
