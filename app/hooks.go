package app

import (
	"context"

	"github.com/liustack/tifa"
	tifaweb "github.com/liustack/tifa-web"
)

// OnStart runs once before the app listens. A returned error stops the app.
func OnStart(context.Context) error {
	tifa.SetSitemap(tifaweb.Sitemap)
	tifa.SetHTTPHandler(tifaweb.MarkdownForAgents)
	return nil
}
