package architecture

import "github.com/larsartmann/go-cqrs-lite/catalog/v4"

// domainSection builds the section for one domain and its message
// membership (catalog.Catalog.MessagesByDomain).
func domainSection(domain catalog.Domain, messages catalog.DomainMessages, idx *refIndex) section {
	sec := newSection(
		kindDomain,
		string(domain.ID),
		string(domain.Name),
	)

	sec.version = string(domain.Version)
	sec.summary = string(domain.Summary)

	sec.badges = domain.Badges
	sec.meta = metaLine(
		[]markup{
			ownerMeta(idx, domain.Owners),
			countMeta(len(domain.Services), "service", "services"),
			countMeta(len(domain.SubDomains), "sub-domain", "sub-domains"),
		},
	)

	sec.left = domainBlocks(domain)
	sec.right = domainRefs(domain, messages, idx)

	return sec
}

// domainBlocks builds the left-column blocks of a domain section.
func domainBlocks(domain catalog.Domain) []block {
	blocks := make([]block, 0)

	if terms := termList(domain.UbiquitousLanguage); terms != "" {
		blocks = append(blocks, blockHTML("Ubiquitous language", terms))
	}

	if links := attachmentLinks(domain.Attachments); links != "" {
		blocks = append(blocks, blockHTML("Attachments", links))
	}

	return blocks
}

// domainRefs builds the relationship boxes of a domain section. Sends and
// Receives are the domain's message membership: the messages its services
// produce or consume plus its declared Sends/Receives, the same lists the
// docs page and the EventCatalog exporter show.
func domainRefs(domain catalog.Domain, messages catalog.DomainMessages, idx *refIndex) []block {
	refs := make([]block, 0)
	refs = appendRefs(refs, "Services", idx.messagesOf(kindService, idStrings(domain.Services)))
	refs = appendRefs(refs, "Sends", idx.anyOf(refIDs(messages.Sends)))
	refs = appendRefs(refs, "Receives", idx.anyOf(refIDs(messages.Receives)))
	refs = appendRefs(refs, "Sub-domains", idx.messagesOf(kindDomain, idStrings(domain.SubDomains)))
	refs = appendRefs(refs, "Entities", idx.messagesOf(kindEntity, domain.Entities))
	refs = appendRefs(refs, "Flows", idx.messagesOf(kindFlow, idStrings(domain.Flows)))
	refs = appendRefs(
		refs,
		"Data products",
		idx.messagesOf(kindDataProduct, idStrings(domain.DataProducts)),
	)

	return refs
}

// termList renders a domain's ubiquitous language dictionary.
func termList(terms []catalog.UbiquitousLanguageTerm) markup {
	if len(terms) == 0 {
		return ""
	}

	return renderInto(func(w *htmlWriter) {
		for _, term := range terms {
			w.open("div", htmlClass("attr"))
			w.open("div", htmlClass("attr-head"))
			w.element("span", string(term.Name), htmlClass("attr-name"))
			w.close("div")

			if term.Description != "" {
				w.element("p", term.Description, htmlClass("attr-desc"))
			}

			w.close("div")
		}
	})
}

// attachmentLinks renders external attachments as links with descriptions.
func attachmentLinks(items []catalog.Attachment) markup {
	if len(items) == 0 {
		return ""
	}

	return renderInto(func(w *htmlWriter) {
		w.open("ul", htmlClass("attachments"))

		for _, item := range items {
			w.open("li")
			w.raw(
				externalLink(
					string(item.URL),
					defaultIfEmpty(string(item.Title), string(item.URL)),
				),
			)

			if item.Description != "" {
				w.element("p", string(item.Description), htmlClass("attr-desc"))
			}

			w.close("li")
		}

		w.close("ul")
	})
}
