// Package liustacksqlitedocs is the docs of sqlite: the sidebar and the pages below /liustack-sqlite/docs.
package liustacksqlitedocs

import (
	"github.com/liustack/tifa"

	tifaweb "github.com/liustack/tifa-web"
	"github.com/liustack/tifa-web/app/docs"
)

// Layout gives every page of the docs the page tree for the sidebar.
func Layout(c *tifa.Ctx) (docs.Frame, error) { return docs.FrameOf(c, tifaweb.SQLiteDocs) }
