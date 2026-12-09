package catalog

import "fmt"

func validateFlows(cat *Catalog) []Violation {
	known := collectCatalogMessages(cat.Services)

	violations := make([]Violation, 0, len(cat.Flows))

	for _, flow := range cat.Flows {
		violations = append(violations, validateFlow(known, flow)...)
	}

	return violations
}

func validateFlow(known map[MessageID]map[Version]bool, flow Flow) []Violation {
	steps := make(map[FlowStepID]bool, len(flow.Steps))
	for _, step := range flow.Steps {
		steps[step.ID] = true
	}

	violations := make([]Violation, 0, len(flow.Steps))

	for _, step := range flow.Steps {
		violations = append(violations, validateFlowStep(known, flow, steps, step)...)
	}

	return violations
}

func validateFlowStep(
	known map[MessageID]map[Version]bool,
	flow Flow,
	steps map[FlowStepID]bool,
	step FlowStep,
) []Violation {
	var violations []Violation

	if step.NextStep != nil {
		violations = append(
			violations,
			validateFlowEdge(flow, steps, step, "nextStep", step.NextStep.ID)...,
		)
	}

	for _, edge := range step.NextSteps {
		violations = append(
			violations,
			validateFlowEdge(flow, steps, step, "nextSteps", edge.ID)...,
		)
	}

	if step.Message != nil && !triggerResolves(known, *step.Message) {
		violations = append(violations, Violation{
			Path: fmt.Sprintf("flows[%s].steps[%s].message", flow.ID, step.ID),
			Message: fmt.Sprintf(
				"dangling message reference: flow %q step %q references %q "+
					"but the catalog declares no such message — "+
					"declare the message or fix the reference id",
				flow.ID,
				step.ID,
				step.Message.ID,
			),
		})
	}

	return violations
}

func validateFlowEdge(
	flow Flow,
	steps map[FlowStepID]bool,
	step FlowStep,
	field string,
	edgeID FlowEdgeID,
) []Violation {
	if steps[FlowStepID(edgeID)] {
		return nil
	}

	return []Violation{{
		Path: fmt.Sprintf("flows[%s].steps[%s].%s", flow.ID, step.ID, field),
		Message: fmt.Sprintf(
			"dangling next step: flow %q step %q jumps to %q "+
				"but the flow declares no such step — "+
				"add the step or fix the id",
			flow.ID,
			step.ID,
			edgeID,
		),
	}}
}

func validateDomainFlows(c *Catalog) []Violation {
	known := make(map[FlowID]bool, len(c.Flows))
	for _, flow := range c.Flows {
		known[flow.ID] = true
	}

	violations := make([]Violation, 0, len(c.Domains))

	for _, domain := range c.Domains {
		violations = append(violations, checkDomainFlowRefs(domain, known)...)
	}

	return violations
}

func checkDomainFlowRefs(domain Domain, known map[FlowID]bool) []Violation {
	violations := make([]Violation, 0, len(domain.Flows))

	for _, flowID := range domain.Flows {
		if known[flowID] {
			continue
		}

		violations = append(violations, Violation{
			Path:    fmt.Sprintf("domains[%s].flows", domain.ID),
			Message: fmt.Sprintf("domain %q references unknown flow %q", domain.ID, flowID),
		})
	}

	return violations
}
