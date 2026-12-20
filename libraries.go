package tifaweb

import (
	"github.com/liustack/tifa"
	"github.com/liustack/tifa/content"
)

// The versions of the libraries whose docs the site serves. They are not dependencies of the site
// (beastjs is one of Tifa, at the version Tifa needs, and a second line in go.mod would move it),
// so they are pinned here, and cmd/syncdocs reads them from this file. To move to a release, change
// the version, run go generate and commit the result.
//
// The docs lay out docs/ as Tifa does, but no release has them yet, so these are the pseudo-versions
// of main (go list -m github.com/liustack/sqlite@main).
const (
	SQLiteVersion  = "v0.11.1-0.20261220042954-0205ba90913c"
	BeastJSVersion = "v0.36.1-0.20261220051450-bdcf7decae2e"
)

// Area is one set of docs of the site: Tifa's, or those of a library. Each has its own sidebar,
// at its own address, in its own collection.
type Area struct {
	Slug       string // the name of the area in code and in the content folder
	Name       string // the title of the sidebar
	Repo       string // the GitHub path, such as liustack/sqlite
	Base       string // the address of the docs, such as /docs
	Collection *content.Collection[Doc]
	version    string // of a library. Tifa's comes from the build
}

// The areas of the site, in the order of the footer.
var (
	TifaDocs   = Area{Slug: "tifa", Name: "Tifa", Repo: "liustack/tifa", Base: "/docs", Collection: Docs}
	SQLiteDocs = Area{Slug: "liustack-sqlite", Name: "liustack/sqlite", Repo: "liustack/sqlite", Base: "/liustack-sqlite/docs", version: SQLiteVersion,
		Collection: SQLiteCollection}
	BeastJSDocs = Area{Slug: "beastjs", Name: "beastjs", Repo: "liustack/beastjs", Base: "/beastjs/docs", version: BeastJSVersion,
		Collection: BeastJSCollection}
	Areas = []Area{TifaDocs, SQLiteDocs, BeastJSDocs}
)

// Version is the version of the repository the docs are of.
func (a Area) Version() (string, error) {
	if a.version != "" {
		return a.version, nil
	}
	return TifaVersion()
}

// Repository is the address of the repository on GitHub.
func (a Area) Repository() string { return "https://github.com/" + a.Repo }

// SourceURL is the address on GitHub of a file of the repository at the version of the docs.
func (a Area) SourceURL(file string) (string, error) {
	v, err := a.Version()
	if err != nil {
		return "", err
	}
	return a.Repository() + "/blob/" + gitRef(v) + "/" + file, nil
}

// URL is the address of a doc, without the language prefix, which Tifa adds. The first doc is at
// the address of the docs itself, as /docs.
func (a Area) URL(d Doc) string {
	if d.Path == a.First().Path {
		return a.Base
	}
	return a.Base + "/" + d.Path
}

// SortedDocs returns every doc of a language in the order of the sidebar.
func (a Area) SortedDocs(language string) []Doc { return sortDocs(a.Collection.In(language)) }

// Find returns the doc at a path below the docs of the area, in a language.
func (a Area) Find(language, path string) (Doc, error) { return a.Collection.Get(language, path) }

// First is the doc the address of the area shows.
func (a Area) First() Doc { return a.SortedDocs(English)[0] }

// AreaOf is the area with a slug.
func AreaOf(slug string) Area {
	for _, a := range Areas {
		if a.Slug == slug {
			return a
		}
	}
	panic("no docs area " + slug)
}

// ShortVersion is how the sidebar names a version: a release as it is, a pseudo-version by its
// commit.
func ShortVersion(v string) string { return gitRef(v) }

// Library is the page of a library: its text, and where its docs and its repository are.
type Library struct {
	Prose
	Docs string `json:"docs"`
	Repo string `json:"repo"`
}

// LoadLibrary reads the page of the library of an area. The page is in content/pages under the
// slug of the area.
func LoadLibrary(c *tifa.Ctx, a Area) (Library, error) {
	p, err := LoadProse(c, a.Slug)
	if err != nil {
		return Library{}, err
	}
	return Library{Prose: p, Docs: a.URL(a.First()), Repo: a.Repository()}, nil
}
