package docserver

import (
	"net/http"

	"github.com/larsartmann/templ-components/feedback"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4/d2"
)

// D2Option configures the D2 diagram handler.
type D2Option func(*d2Config)

type d2Config struct {
	description string
}

// WithD2Description sets the description on the generated D2 diagram.
func WithD2Description(desc string) D2Option {
	return func(c *d2Config) {
		c.description = desc
	}
}

// D2Handler returns an http.HandlerFunc that serves the catalog
// as a D2 architecture diagram (text/plain).
//
// This is a standalone handler — it does not require a DocsServer.
// Use it when you only need the D2 diagram endpoint, or alongside
// a DocsServer for the full documentation suite.
func D2Handler(cat *catalog.Catalog, opts ...D2Option) http.HandlerFunc {
	cfg := d2Config{} //nolint:exhaustruct_v5 // optional fields

	for _, opt := range opts {
		opt(&cfg)
	}

	exporterOpts := []d2.Option{}
	if cfg.description != "" {
		exporterOpts = append(exporterOpts, d2.WithDescription(cfg.description))
	}

	exporter := d2.NewExporter(
		string(cat.Title),
		string(cat.Version),
		exporterOpts...,
	)

	return func(w http.ResponseWriter, _ *http.Request) {
		text := exporter.Export(cat)

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(text))
	}
}

// exportD2 renders the D2 diagram source for the current catalog snapshot.
func (ds *DocsServer) exportD2() string {
	cat := ds.provider()

	return d2.NewExporter(string(cat.Title), string(cat.Version)).Export(cat)
}

// d2Fallback explains why the architecture page shows only the D2 source.
type d2Fallback struct {
	alertType feedback.FeedbackType
	title     string
	message   string
}

func d2FallbackForDisabled() d2Fallback {
	return d2Fallback{
		alertType: feedback.FeedbackInfo,
		title:     "Diagram rendering disabled",
		message:   "Diagram rendering is disabled on this server (DocsServer.Config.DisableD2Render), so only the diagram source is shown. Paste it into any D2 renderer.",
	}
}

func d2FallbackForUnconfigured() d2Fallback {
	return d2Fallback{
		alertType: feedback.FeedbackInfo,
		title:     "Diagram rendering not configured",
		message:   "This server has no D2 rendering hook, so only the diagram source is shown. Paste it into any D2 renderer, or configure DocsServer.Config.D2SVG to render the diagram here.",
	}
}

func d2FallbackForRenderError(err error) d2Fallback {
	return d2Fallback{
		alertType: feedback.FeedbackWarning,
		title:     "Diagram rendering failed",
		message:   "The server's D2 renderer returned an error, so only the diagram source is shown: " + err.Error(),
	}
}

func (ds *DocsServer) serveD2View(w http.ResponseWriter, r *http.Request) {
	r = ds.applyCSP(w, r)

	diagram := ds.exportD2()

	var (
		svg      string
		fallback *d2Fallback
	)

	switch {
	case ds.config.D2SVG != nil:
		rendered, err := ds.config.D2SVG(diagram)
		svg = rendered

		if err != nil {
			fallback = new(d2FallbackForRenderError(err))
		}
	case ds.config.DisableD2Render:
		fallback = new(d2FallbackForDisabled())
	default:
		fallback = new(d2FallbackForUnconfigured())
	}

	ds.renderComponent(
		w, r,
		d2Page(newPageTheme(ds.config), ds.config.ServiceName, ds.config.DocsPath, diagram, svg, fallback),
	)
}

func (ds *DocsServer) serveD2Text(w http.ResponseWriter, _ *http.Request) {
	text := ds.exportD2()

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(text))
}
