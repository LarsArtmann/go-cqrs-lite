package catalog

import "fmt"

func validateDomainFlows(c *Catalog) []Violation {
	var violations []Violation

	known := make(map[FlowID]bool, len(c.Flows))
	for _, flow := range c.Flows {
		known[flow.ID] = true
	}

	for _, domain := range c.Domains {
		violations = append(violations, checkDomainFlowRefs(domain, known)...)
	}

	return violations
}

func checkDomainFlowRefs(domain Domain, known map[FlowID]bool) []Violation {
	var violations []Violation

	for _, id := range domain.Flows {
		if known[id] {
			continue
		}

		violations = append(violations, Violation{
			Path:    fmt.Sprintf("domains[%s].flows", domain.ID),
			Message: fmt.Sprintf("domain %q references unknown flow %q", domain.ID, id),
		})
	}

	return violations
}
