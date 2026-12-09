package catalog

import "fmt"

// Violation represents a single validation issue found in a Catalog.
type Violation struct { //nolint:errname // domain type, not a pure error wrapper
	Path    string
	Message string
}

// Error implements the error interface for Violation.
func (v Violation) Error() string {
	return v.String()
}

const pathTitle = "title"

// String returns a human-readable description of the violation.
func (v Violation) String() string {
	return fmt.Sprintf("%s: %s", v.Path, v.Message)
}

// Validate checks the catalog for common issues and returns all violations found.
// Returns nil if the catalog is valid.
func (c *Catalog) Validate() []Violation {
	var violations []Violation

	if c.Title == "" {
		violations = append(violations, Violation{
			Path:    pathTitle,
			Message: "catalog title must not be empty",
		})
	}

	if c.Version == "" {
		violations = append(violations, Violation{
			Path:    "version",
			Message: "catalog version must not be empty",
		})
	}

	seenMsgIDs := make(map[MessageID]string)
	seenOpPaths := make(map[string]string)

	for _, svc := range c.Services {
		violations = append(violations, validateService(seenMsgIDs, seenOpPaths, svc)...)
	}

	violations = append(violations, validateCausalTriggers(c.Services)...)

	for _, domain := range c.Domains {
		violations = append(violations, validateDomain(domain)...)
	}

	violations = append(violations, validateDomainFlows(c)...)

	violations = append(violations, validateFlows(c)...)

	for _, ch := range c.Channels {
		violations = append(violations, validateChannel(ch)...)
	}

	for _, entity := range c.Entities {
		violations = append(violations, validateEntity(entity)...)
	}

	for _, dp := range c.DataProducts {
		violations = append(violations, validateDataProduct(dp)...)
	}

	for _, agent := range c.Agents {
		violations = append(violations, validateAgent(agent)...)
	}

	for _, doc := range c.CustomDocs {
		violations = append(violations, validateCustomDoc(doc)...)
	}

	return violations
}

func validateCustomDoc(doc CustomDoc) []Violation {
	var violations []Violation

	if doc.ID == "" {
		violations = append(violations, Violation{
			Path:    fmt.Sprintf("customDocs[%s].id", doc.Title),
			Message: "custom doc ID must not be empty",
		})
	}

	return violations
}

func validateService(
	seenMsgIDs map[MessageID]string,
	seenOpPaths map[string]string,
	svc Service,
) []Violation {
	var violations []Violation

	if svc.ID == "" {
		violations = append(violations, Violation{
			Path:    fmt.Sprintf("services[%s].id", svc.Name),
			Message: "service ID must not be empty",
		})
	}

	for _, cmd := range svc.Commands {
		violations = append(
			violations,
			validateMessage(seenMsgIDs, seenOpPaths, "command", svc.ID, cmd)...,
		)
	}

	for _, evt := range svc.Events {
		violations = append(
			violations,
			validateMessage(seenMsgIDs, seenOpPaths, "event", svc.ID, evt)...,
		)
	}

	for _, q := range svc.Queries {
		violations = append(
			violations,
			validateMessage(seenMsgIDs, seenOpPaths, "query", svc.ID, q)...,
		)
	}

	return violations
}

func validateMessage(
	seenMsgIDs map[MessageID]string,
	seenOpPaths map[string]string,
	kind string,
	svcID ServiceID,
	msg Message,
) []Violation {
	var violations []Violation

	path := fmt.Sprintf("services[%s].%s[%s]", svcID, kind, msg.ID)

	if msg.ID == "" && msg.Name == "" {
		violations = append(violations, Violation{
			Path:    path,
			Message: "message must have an ID or Name",
		})
	}

	msgID := Key(msg)

	if prev, exists := seenMsgIDs[msgID]; exists {
		violations = append(violations, Violation{
			Path:    path,
			Message: fmt.Sprintf("duplicate message ID %q (also in %s)", msgID, prev),
		})
	} else {
		seenMsgIDs[msgID] = path
	}

	violations = append(violations, validateOperation(seenOpPaths, path, msg)...)

	return violations
}

func validateOperation(seenOpPaths map[string]string, path string, msg Message) []Violation {
	var violations []Violation

	if msg.Operation != nil {
		violations = append(
			violations,
			validateOperationDetails(seenOpPaths, path, msg.Operation)...,
		)
	}

	for _, resp := range msg.Responses {
		// Bodyless statuses are exempt: a nil schema is the truthful
		// declaration there (see isBodylessStatus).
		if len(resp.StatusCode) == 3 && resp.StatusCode[0] == '2' &&
			resp.Schema == nil && !isBodylessStatus(resp.StatusCode) {
			violations = append(violations, Violation{
				Path:    fmt.Sprintf("%s.responses[%s]", path, resp.StatusCode),
				Message: "2xx response has no body schema",
			})
		}
	}

	return violations
}

// isBodylessStatus reports the status codes that prohibit a response body
// by HTTP semantics (RFC 9110 sections 15.3.5 / 15.4.5): 204 No Content and
// 304 Not Modified. For these, a nil response schema is the truthful
// declaration, not a missing contract.
func isBodylessStatus(code string) bool {
	return code == "204" || code == "304"
}

func validateOperationDetails(
	seenOpPaths map[string]string,
	path string,
	op *Operation,
) []Violation {
	var violations []Violation

	if op.Method != "" && op.Path == "" {
		violations = append(violations, Violation{
			Path:    path + ".operation",
			Message: "operation method is set but path is empty",
		})
	}

	if op.Method != "" && op.Path != "" {
		opKey := fmt.Sprintf("%s %s", op.Method, op.Path)

		if prev, exists := seenOpPaths[opKey]; exists {
			violations = append(violations, Violation{
				Path:    path + ".operation",
				Message: fmt.Sprintf("duplicate operation %q (also in %s)", opKey, prev),
			})
		} else {
			seenOpPaths[opKey] = path
		}
	}

	return violations
}

// requireID returns a violation when id is empty. prefix is the collection key
// used in the path (e.g. "domains"); label is the human-readable kind used in
// the message (e.g. "data product").
func requireID[ID ~string](id ID, name Name, prefix, label string) []Violation {
	if id == "" {
		return []Violation{{
			Path:    fmt.Sprintf("%s[%s].id", prefix, name),
			Message: label + " ID must not be empty",
		}}
	}

	return nil
}

func validateDomain(domain Domain) []Violation {
	var violations []Violation

	violations = append(violations, requireID(domain.ID, domain.Name, "domains", "domain")...)

	seen := make(map[ServiceID]bool, len(domain.Services))

	for _, svcID := range domain.Services {
		if seen[svcID] {
			violations = append(violations, Violation{
				Path:    fmt.Sprintf("domains[%s].services", domain.ID),
				Message: fmt.Sprintf("duplicate service %q", svcID),
			})
		}

		seen[svcID] = true
	}

	return violations
}

func validateChannel(ch Channel) []Violation {
	var violations []Violation

	violations = append(violations, requireID(ch.ID, ch.Name, "channels", "channel")...)

	seen := make(map[MessageID]bool, len(ch.Messages))

	for _, msgID := range ch.Messages {
		if seen[msgID] {
			violations = append(violations, Violation{
				Path:    fmt.Sprintf("channels[%s].messages", ch.ID),
				Message: fmt.Sprintf("duplicate message %q", msgID),
			})
		}

		seen[msgID] = true
	}

	return violations
}

func validateEntity(entity Entity) []Violation {
	var violations []Violation

	violations = append(violations, requireID(entity.ID, entity.Name, "entities", "entity")...)

	seenProps := make(map[string]bool, len(entity.Properties))
	for _, prop := range entity.Properties {
		if prop.Name == "" {
			violations = append(violations, Violation{
				Path:    fmt.Sprintf("entities[%s].properties", entity.ID),
				Message: "entity property must have a name",
			})

			continue
		}

		if seenProps[string(prop.Name)] {
			violations = append(violations, Violation{
				Path:    fmt.Sprintf("entities[%s].properties[%s]", entity.ID, prop.Name),
				Message: "duplicate entity property",
			})
		}

		seenProps[string(prop.Name)] = true

		if prop.Type == "" {
			violations = append(violations, Violation{
				Path:    fmt.Sprintf("entities[%s].properties[%s]", entity.ID, prop.Name),
				Message: "entity property must have a type",
			})
		}
	}

	return violations
}

func validateDataProduct(dp DataProduct) []Violation {
	return requireID(dp.ID, dp.Name, "dataProducts", "data product")
}

func validateAgent(agent Agent) []Violation {
	return requireID(agent.ID, agent.Name, "agents", "agent")
}
