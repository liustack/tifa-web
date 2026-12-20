// Package path is the page of one doc, at /docs/{path...}.
package path

import (
	"github.com/liustack/tifa"

	tifaweb "github.com/liustack/tifa-web"
	"github.com/liustack/tifa-web/app/docs"
)

// Page is what the docs page shows. It is the same for the docs of the libraries.
type Page = docs.Page

// Load finds the doc of the URL. /docs itself goes to the first doc.
func Load(c *tifa.Ctx) (Page, error) { return docs.LoadPage(c, tifaweb.TifaDocs, c.Param("path")) }
