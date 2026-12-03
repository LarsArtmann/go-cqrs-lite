package catalog

import "fmt"

// Warning is a declared-gap finding: the catalog is structurally valid, but
// something a reader would expect is absent. Unlike [Violation] it never
// blocks a build; it is the signal that separates "none" from "never told".
type Warning struct {
	Path    string
	Message string
}

// String returns a human-readable description of the warning.
func (w Warning) String() string {
	return fmt.Sprintf("%s: %s", w.Path, w.Message)
}

// Warnings reports the declared gaps in the catalog. It never fails a build
// (see [Catalog.Validate] and the compat package for violations).
//
// The composed checks are:
//
//   - a service that neither reads from nor writes to a data store; honest
//     for a stateless relay, but the usual symptom of stores nobody declared.
func (c *Catalog) Warnings() []Warning {
	if c == nil {
		return nil
	}

	warnings := make([]Warning, 0)

	for _, svc := range c.Services {
		if len(svc.ReadsFrom) > 0 || len(svc.WritesTo) > 0 {
			continue
		}

		warnings = append(warnings, Warning{
			Path: fmt.Sprintf("services[%s]", svc.ID),
			Message: "service declares no data store: it neither reads from nor writes to one." +
				" Declare its stores (DataStore + ServiceReadsFrom/ServiceWritesTo)" +
				" or confirm the service is stateless",
		})
	}

	return warnings
}
