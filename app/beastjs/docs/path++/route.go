// Package path is the page of one doc, at /beastjs/docs/{path...}.
package path

import (
	"github.com/liustack/tifa"

	tifaweb "github.com/liustack/tifa-web"
	"github.com/liustack/tifa-web/app/docs"
)

// Page is what the docs page shows.
type Page = docs.Page

// Load finds the doc of the URL.
func Load(c *tifa.Ctx) (Page, error) { return docs.LoadPage(c, tifaweb.BeastJSDocs, c.Param("path")) }
