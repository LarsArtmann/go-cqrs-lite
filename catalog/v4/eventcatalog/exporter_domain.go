package eventcatalog

import (
	"os"
	"path/filepath"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

// domainMessagesByDomainID indexes the catalog's message-to-domain
// membership (catalog.Catalog.MessagesByDomain, the definition the docs
// Event Catalog page groups by) per domain ID, so the export tree lists
// under a domain exactly the messages the served page shows for it.
func domainMessagesByDomainID(cat *catalog.Catalog) map[catalog.DomainID]catalog.DomainMessages {
	membership := cat.MessagesByDomain()
	byID := make(map[catalog.DomainID]catalog.DomainMessages, len(membership))
	for _, messages := range membership {
		byID[messages.Domain] = messages
	}

	return byID
}

// writeDomain writes one domain page (domains/<id>/index.mdx) and its
// ubiquitous-language sidecar. The page's sends and receives are the
// domain's message membership: its declared Sends/Receives, or, when it
// declares neither, the messages its services produce and consume.
func (e *Exporter) writeDomain(domain catalog.Domain, messages catalog.DomainMessages) error {
	dir := filepath.Join(e.outputDir, "domains", string(domain.ID))

	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return errorfamily.Newf(errorfamily.Infrastructure, "catalog.exporter.13",
			"create domain dir: %v", err)
	}

	content, err := renderMDX(
		domainFrontmatter(domain, messages),
		string(domain.Name),
		string(domain.Summary),
		true,
	)
	if err != nil {
		return errorfamily.Newf(errorfamily.Infrastructure, "catalog.exporter.13b",
			"render domain %s: %v", domain.ID, err)
	}

	if err := e.writeMDXFile(filepath.Join(dir, indexFile), content); err != nil {
		return errorfamily.Newf(errorfamily.Infrastructure, "catalog.exporter.13c",
			"write domain %s: %v", domain.ID, err)
	}

	if err := e.writeUbiquitousLanguageFile(dir, domain.UbiquitousLanguage); err != nil {
		return errorfamily.Newf(errorfamily.Infrastructure, "catalog.exporter.13d",
			"write ubiquitous language for %s: %v", domain.ID, err)
	}

	return nil
}

// domainFrontmatter builds the frontmatter of a domain page.
func domainFrontmatter(domain catalog.Domain, messages catalog.DomainMessages) domainFM {
	return domainFM{
		ID:           string(domain.ID),
		Name:         string(domain.Name),
		Version:      string(domain.Version),
		Summary:      string(domain.Summary),
		Owners:       domain.Owners,
		Services:     toPointers(domain.Services),
		Sends:        toRefs(messages.Sends),
		Receives:     toRefs(messages.Receives),
		Entities:     toPointers(domain.Entities),
		Flows:        toPointers(domain.Flows),
		Domains:      toPointers(domain.SubDomains),
		DataProducts: toPointers(domain.DataProducts),
		Badges:       toBadges(domain.Badges),
		Attachments:  toAttachments(domain.Attachments),
		baseConfigFM: toBaseConfig(domain.BaseConfig),
	}
}
