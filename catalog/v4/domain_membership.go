package catalog

import "slices"

// DomainMessages is the message membership of one declared domain: the
// messages the domain sends and receives. It is the one definition of the
// message-to-domain edge, shared by the docs pages and the EventCatalog
// exporter through Catalog.MessagesByDomain.
type DomainMessages struct {
	// Domain is the ID of the declared domain.
	Domain DomainID
	// Sends and Receives list the messages the domain sends and receives: its
	// own DomainSends and DomainReceives declaration first, then every further
	// message one of its Services produces or consumes. A declared ref stands
	// for its message even when a service derives it too, so no message is
	// listed twice and the declared version pin is kept.
	Sends    []Ref
	Receives []Ref
}

// MessagesByDomain returns the message membership of every declared domain,
// in Domains order: result i describes Domains[i]. A message belongs to a
// domain when the domain declares it (DomainSends, DomainReceives) or one of
// the domain's Services produces or consumes it; the two sets are united,
// the same union EventCatalog renders for a domain page. A service produces a
// message when it lists the message as a sent event or the message names it
// as a producer; it consumes a message when it lists it as a received event,
// a command or a query, or the message names it as a consumer. A message can
// sit in two domains. The catalog is not modified.
func (c *Catalog) MessagesByDomain() []DomainMessages {
	edges := c.messageEdges()
	membership := make([]DomainMessages, 0, len(c.Domains))

	for _, domain := range c.Domains {
		membership = append(membership, messagesOfDomain(domain, edges))
	}

	return membership
}

// messagesOfDomain unions what the domain declares with what its services
// derive: the declared refs come first and stand for their messages, then
// every further message a service of the domain produces or consumes.
func messagesOfDomain(domain Domain, edges []messageEdge) DomainMessages {
	membership := DomainMessages{
		Domain:   domain.ID,
		Sends:    slices.Clone(domain.Sends),
		Receives: slices.Clone(domain.Receives),
	}

	for _, edge := range edges {
		if sharesService(edge.producers, domain.Services) && !listsRef(membership.Sends, edge.message) {
			membership.Sends = append(membership.Sends, refOf(edge.message))
		}

		if sharesService(edge.consumers, domain.Services) && !listsRef(membership.Receives, edge.message) {
			membership.Receives = append(membership.Receives, refOf(edge.message))
		}
	}

	return membership
}

// messageEdge is one message of the catalog with every service that produces
// or consumes it.
type messageEdge struct {
	message   Message
	producers []ServiceID
	consumers []ServiceID
}

// messageEdges lists every message of the catalog once, in catalog order
// (the first occurrence wins), with the services that produce or consume it:
// those listing it, plus the message's own Producers and Consumers.
func (c *Catalog) messageEdges() []messageEdge {
	index := &messageEdgeIndex{byKey: map[MessageID]int{}, list: []messageEdge{}}

	for _, svc := range c.Services {
		for _, evt := range svc.Events {
			index.add(svc.ID, evt, evt.IsSend())
		}

		for _, cmd := range svc.Commands {
			index.add(svc.ID, cmd, false)
		}

		for _, query := range svc.Queries {
			index.add(svc.ID, query, false)
		}
	}

	return index.list
}

// messageEdgeIndex accumulates the message edges of a catalog.
type messageEdgeIndex struct {
	byKey map[MessageID]int
	list  []messageEdge
}

// add records that svcID produces (or else consumes) the message, then the
// message's own Producers and Consumers declarations.
func (x *messageEdgeIndex) add(svcID ServiceID, msg Message, produces bool) {
	edge := x.edge(msg)

	if produces {
		edge.producers = appendService(edge.producers, svcID)
	} else {
		edge.consumers = appendService(edge.consumers, svcID)
	}

	for _, producer := range msg.Producers {
		edge.producers = appendService(edge.producers, producer)
	}

	for _, consumer := range msg.Consumers {
		edge.consumers = appendService(edge.consumers, consumer)
	}
}

// edge returns the edge of the message, creating it at the end of the list
// when the message key first appears.
func (x *messageEdgeIndex) edge(msg Message) *messageEdge {
	key := Key(msg)
	if at, ok := x.byKey[key]; ok {
		return &x.list[at]
	}

	x.byKey[key] = len(x.list)
	x.list = append(x.list, messageEdge{message: msg, producers: nil, consumers: nil})

	return &x.list[len(x.list)-1]
}

// appendService appends the service ID unless the list already carries it.
func appendService(services []ServiceID, svcID ServiceID) []ServiceID {
	if slices.Contains(services, svcID) {
		return services
	}

	return append(services, svcID)
}

// listsRef reports whether the refs already point at the message, by key.
func listsRef(refs []Ref, msg Message) bool {
	return slices.ContainsFunc(refs, func(ref Ref) bool { return ref.ID == Key(msg) })
}

// sharesService reports whether any of the services belongs to the domain.
func sharesService(services, domainServices []ServiceID) bool {
	return slices.ContainsFunc(services, func(svcID ServiceID) bool {
		return slices.Contains(domainServices, svcID)
	})
}

// refOf points at the message the way a declared ref does: by key and version.
func refOf(msg Message) Ref {
	return Ref{ID: Key(msg), Version: msg.Version}
}
