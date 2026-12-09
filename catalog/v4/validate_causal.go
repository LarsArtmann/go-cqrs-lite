package catalog

import "fmt"

func validateCausalTriggers(services []Service) []Violation {
	known := collectCatalogMessages(services)

	violations := make([]Violation, 0, len(services))

	for _, svc := range services {
		violations = append(violations, validateServiceTriggers(known, svc)...)
	}

	return violations
}

func validateServiceTriggers(known map[MessageID]map[Version]bool, svc Service) []Violation {
	violations := make([]Violation, 0, len(svc.Commands)+len(svc.Events))

	for _, cmd := range svc.Commands {
		violations = append(violations, validateMessageTriggers(known, svc.ID, "command", cmd)...)
	}

	for _, evt := range svc.Events {
		violations = append(violations, validateMessageTriggers(known, svc.ID, "event", evt)...)
	}

	for _, q := range svc.Queries {
		violations = append(violations, validateMessageTriggers(known, svc.ID, "query", q)...)
	}

	return violations
}

func validateMessageTriggers(
	known map[MessageID]map[Version]bool,
	svcID ServiceID,
	kind string,
	msg Message,
) []Violation {
	var violations []Violation

	owner := Key(msg)

	for _, ref := range msg.Triggers {
		if triggerResolves(known, ref) {
			continue
		}

		violations = append(violations, Violation{
			Path: fmt.Sprintf("services[%s].%s[%s].triggers", svcID, kind, owner),
			Message: fmt.Sprintf(
				"dangling trigger: message %q triggers %q but the catalog declares no such message — "+
					"declare the triggered message or fix the trigger id",
				owner,
				ref.ID,
			),
		})
	}

	return violations
}

func triggerResolves(known map[MessageID]map[Version]bool, ref Ref) bool {
	versions, ok := known[ref.ID]
	if !ok {
		return false
	}

	return ref.Version == "" || versions[ref.Version]
}

func collectCatalogMessages(services []Service) map[MessageID]map[Version]bool {
	known := make(map[MessageID]map[Version]bool)

	for _, svc := range services {
		for _, msg := range svc.Commands {
			addCatalogMessage(known, msg)
		}

		for _, msg := range svc.Events {
			addCatalogMessage(known, msg)
		}

		for _, msg := range svc.Queries {
			addCatalogMessage(known, msg)
		}
	}

	return known
}

func addCatalogMessage(known map[MessageID]map[Version]bool, msg Message) {
	key := Key(msg)

	if known[key] == nil {
		known[key] = make(map[Version]bool)
	}

	known[key][msg.Version] = true
}
