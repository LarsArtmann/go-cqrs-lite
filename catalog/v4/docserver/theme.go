package docserver

import (
	"cmp"
	"context"
	"io"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/navigation"
	"github.com/larsartmann/templ-components/utils"
)

// NavLink is one consumer-provided entry of the docs navigation rendered by
// the built-in chrome (see Config.NavLinks).
type NavLink struct {
	// Href is the link target, rendered verbatim.
	Href string

	// Text is the visible link label.
	Text string
}

// homeNavLinkText labels the link Config.HomeHref prepends to the nav.
const homeNavLinkText = "Home"

// pageTheme carries the consumer chrome overrides derived from Config,
// threaded through every page component. The zero value renders the
// built-in chrome byte-identically: no extra stylesheet, the default
// five-link nav, and layout.Base as the page shell.
type pageTheme struct {
	cssPath   string
	brandHref string
	homeHref  string
	navLinks  []NavLink
	shell     func(templ.Component) templ.Component
}

// newPageTheme extracts the chrome overrides of cfg. Every field defaults
// to zero so an unset Config keeps today's pages.
func newPageTheme(cfg Config) pageTheme {
	return pageTheme{
		cssPath:   cfg.CSSPath,
		brandHref: cfg.BrandHref,
		homeHref:  cfg.HomeHref,
		navLinks:  cfg.NavLinks,
		shell:     cfg.Shell,
	}
}

// docsShell is the shell seam every docserver page renders through. It
// hands the page body (the docs nav plus the page content, exactly what
// layout.Base would wrap in <main>) to the consumer's Config.Shell when
// one is configured; otherwise it renders the built-in layout.Base chrome,
// with Config.CSSPath appended as a second stylesheet after the default
// docs-ui.css link. Byte-identical to a bare layout.Base call when the
// theme is zero.
func docsShell(theme pageTheme, base layout.PageProps) templ.Component {
	return templ.ComponentFunc(docsShellRenderer(theme, base))
}

func docsShellRenderer(theme pageTheme, base layout.PageProps) func(context.Context, io.Writer) error {
	return func(ctx context.Context, w io.Writer) error {
		content := contentOrNop(ctx)

		if theme.shell != nil {
			return theme.shell(content).Render(ctx, w)
		}

		if theme.cssPath != "" {
			base.HeadContent = stylesheetAfter(theme.cssPath, base.HeadContent)
		}

		return layout.Base(base).Render(templ.WithChildren(ctx, content), w)
	}
}

func contentOrNop(ctx context.Context) templ.Component {
	content := templ.GetChildren(ctx)
	if content == nil {
		return templ.NopComponent
	}

	return content
}

// stylesheetAfter renders href as a <link rel="stylesheet"> after the
// existing head content. layout.Base emits HeadContent last in <head>,
// after the default docs-ui.css link, so a consumer stylesheet wins the
// cascade and can override the emitted custom properties.
func stylesheetAfter(href string, existing templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if existing != nil {
			if err := existing.Render(ctx, w); err != nil {
				return err
			}
		}

		return layout.Stylesheet(href, nil).Render(ctx, w)
	})
}

// defaultDocsNavLinks is the five-link docs nav rendered when
// Config.NavLinks is empty.
func defaultDocsNavLinks(docsPrefix string) []navigation.NavLinkProps {
	return []navigation.NavLinkProps{
		{Href: docsPrefix, Text: "Overview"},
		{Href: docsPrefix + "/eventcatalog", Text: eventCatalogTitle},
		{Href: docsPrefix + "/openapi", Text: "OpenAPI"},
		{Href: docsPrefix + "/asyncapi", Text: "AsyncAPI"},
		{Href: docsPrefix + "/d2", Text: "Architecture"},
	}
}

// navProps builds the built-in nav for one page. Consumer overrides replace
// exactly the defaults they name: NavLinks replaces the five docs links,
// BrandHref repoints the brand, HomeHref prepends a Home link; zero values
// keep today's nav. Only used by the built-in chrome (a consumer Shell
// renders its own navigation).
func (t pageTheme) navProps(brand, docsPrefix, currentPath, nonce string) navigation.SimpleNavProps {
	links := defaultDocsNavLinks(docsPrefix)
	if len(t.navLinks) > 0 {
		links = make([]navigation.NavLinkProps, 0, len(t.navLinks))
		for _, link := range t.navLinks {
			links = append(links, navigation.NavLinkProps{Href: link.Href, Text: link.Text})
		}
	}

	if t.homeHref != "" {
		links = append(
			[]navigation.NavLinkProps{{Href: t.homeHref, Text: homeNavLinkText}},
			links...,
		)
	}

	return navigation.SimpleNavProps{
		BaseProps:   utils.BaseProps{Nonce: nonce},
		BrandText:   brand,
		BrandHref:   cmp.Or(t.brandHref, docsPrefix),
		Links:       links,
		RightItems:  layout.ThemeToggle("Toggle theme", nonce),
		CurrentPath: currentPath,
		Sticky:      true,
	}
}
