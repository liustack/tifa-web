// Package liustacksqlite is the address of the docs of sqlite, which leads to their first page.
package liustacksqlite

import (
	"github.com/liustack/tifa"

	tifaweb "github.com/liustack/tifa-web"
)

// Load sends the address of the docs to their first page.
func Load(c *tifa.Ctx) (struct{}, error) {
	return struct{}{}, tifa.Redirect(tifaweb.SQLiteDocs.URL(tifaweb.SQLiteDocs.First()), 302)
}
