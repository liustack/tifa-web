// Package liustacksqlite is the page of sqlite: what it is, how to install it, and the way into its docs.
package liustacksqlite

import (
	"github.com/liustack/tifa"

	tifaweb "github.com/liustack/tifa-web"
)

func Load(c *tifa.Ctx) (tifaweb.Library, error) { return tifaweb.LoadLibrary(c, tifaweb.SQLiteDocs) }
