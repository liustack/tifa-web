package tifaweb

import (
	"github.com/liustack/tifa"
	"github.com/liustack/tifa/content"
)

// The docs are written by cmd/syncdocs from the docs of the Tifa module, into content/docs/en-US
// and content/docs/zh-CN. Run go generate after pnpm install and whenever the Tifa version changes.
//
//go:generate go run ./cmd/syncdocs

// Docs is the docs of Tifa, one entry per page, in a folder per language. Both folders are
// written by cmd/syncdocs, and every doc has a file in each.
var Docs = content.Define[Doc](content.Source{Dir: "docs", Languages: tifa.Languages()})

// The docs of the libraries, in the folders content/liustack-sqlite and content/beastjs, written
// by cmd/syncdocs for the versions pinned in libraries.go. Areas in libraries.go gives them an
// address and a sidebar.
var (
	SQLiteCollection  = content.Define[Doc](content.Source{Dir: "liustack-sqlite", Languages: tifa.Languages()})
	BeastJSCollection = content.Define[Doc](content.Source{Dir: "beastjs", Languages: tifa.Languages()})
)

// Site is the pages that syncdocs writes from the Tifa repository besides the docs: the
// changelog.
var Site = content.Define[Doc](content.Source{Dir: "site"})

// Doc is the front matter of a doc. syncdocs writes it, see cmd/syncdocs/sync.go.
type Doc struct {
	content.Entry
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Source      string `json:"source,omitempty"`     // the file in the Tifa repository the page comes from
	Group       string `json:"group,omitempty"`      // the section of the sidebar
	GroupOrder  int    `json:"groupOrder,omitempty"` // the place of the section, smaller first
	Order       int    `json:"order,omitempty"`      // the place in the section, smaller first
}

// Pages is the pages of the site that are written by hand, in each language of the site: Why and
// Examples.
var Pages = content.Define[Doc](content.Source{Dir: "pages", Languages: tifa.Languages()})
