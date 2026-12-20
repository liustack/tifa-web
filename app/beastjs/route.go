// Package beastjs is the page of beastjs: what it is, how to install it, and the way into its docs.
package beastjs

import (
	"github.com/liustack/tifa"

	tifaweb "github.com/liustack/tifa-web"
)

func Load(c *tifa.Ctx) (tifaweb.Library, error) { return tifaweb.LoadLibrary(c, tifaweb.BeastJSDocs) }
