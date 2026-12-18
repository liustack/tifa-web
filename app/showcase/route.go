// Package showcase is the page of the sites built with Tifa.
package showcase

import (
	"github.com/liustack/tifa"

	tifaweb "github.com/liustack/tifa-web"
)

func Load(c *tifa.Ctx) (tifaweb.Prose, error) { return tifaweb.LoadProse(c, "showcase") }
