// Package beastjs is the address of the docs of beastjs, which leads to their first page.
package beastjs

import (
	"github.com/liustack/tifa"

	tifaweb "github.com/liustack/tifa-web"
)

// Load sends the address of the docs to their first page.
func Load(c *tifa.Ctx) (struct{}, error) {
	return struct{}{}, tifa.Redirect(tifaweb.BeastJSDocs.URL(tifaweb.BeastJSDocs.First()), 302)
}
