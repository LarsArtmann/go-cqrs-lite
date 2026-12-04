package systemcatalog

import (
	"maps"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

const (
	defaultTitle   = "System"
	defaultVersion = "1.0.0"
)

// config carries the resolved derivation options.
type config struct {
	title     string
	version   string
	serviceID catalog.ServiceID
	name      string
	summary   string
	owners    []string
	overrides map[string]catalog.MessageConfig
	enrichers map[catalog.MessageKind][]MessageEnricher
	curator   func(*catalog.Builder)
	// deployment is nil unless WithDeployment handed the real one over;
	// the ephemeral boot's in-memory engines are never documented.
	deployment *system.DeploymentConfig
}

// Option configures catalog derivation.
type Option func(*config)

// WithTitle sets the catalog title (also the default service display name
// and, unless [WithServiceID] overrides it, the source of the service id).
func WithTitle(title string) Option {
	return func(c *config) {
		c.title = title
	}
}

// WithVersion sets the catalog and service version
// (default "1.0.0").
func WithVersion(version string) Option {
	return func(c *config) {
		c.version = version
	}
}

// WithServiceID overrides the service id (default: title lowercased and
// hyphenated).
func WithServiceID(id string) Option {
	return func(c *config) {
		c.serviceID = catalog.ServiceID(id)
	}
}

// WithServiceName overrides the service display name (default: the title).
func WithServiceName(name string) Option {
	return func(c *config) {
		c.name = name
	}
}

// WithServiceSummary sets a human-readable summary for the derived service.
func WithServiceSummary(summary string) Option {
	return func(c *config) {
		c.summary = summary
	}
}

// WithServiceOwners sets owner references on the derived service. The
// referenced users/teams themselves are registered by the curator via
// builder.AddUser/AddTeam.
func WithServiceOwners(owners ...string) Option {
	return func(c *config) {
		c.owners = append(c.owners, owners...)
	}
}

// WithDeployment hands the operator's real DeploymentConfig to derivation:
// every declared engine becomes a catalog.DataStore (id = engine name,
// technology = driver, DSN left out) and the derived service reads from and
// writes to each of them. Without it derivation documents no store, and
// catalog.Catalog.Warnings reports the gap. The deployment is documented,
// never booted: FromDomainConfig still boots its ephemeral in-memory system.
func WithDeployment(deployment system.DeploymentConfig) Option {
	return func(c *config) {
		c.deployment = &deployment
	}
}

// WithCurator runs fn with the builder AFTER derivation registered the
// service, its messages, and its deployment stores — the hook for curated
// resources (users, domains, further data stores, flows) that derivation
// must never own.
func WithCurator(fn func(*catalog.Builder)) Option {
	return func(c *config) {
		c.curator = fn
	}
}

// WithMessageOverrides enriches derived messages BY ID (map key = message
// id). Derivation always builds the message first: the reflected payload
// schema of a command or query, the declared schema version of an event,
// the humanized name. The override is then layered on top, so an override
// that only sets name, summary, owners or labels keeps all of that.
//
// Merge contract:
//
//   - What exists is derived: id, kind and direction come from derivation,
//     and an override for an id derivation does not know is ignored.
//   - Every field the override sets wins over the derived value, including
//     a payload schema and a version. Curated beats reflected, because an
//     explicit schema or version is the only way to correct a wrong
//     reflection.
//   - Fields the override leaves empty keep the derived value. Owners are
//     the union of both, labels are merged with the override winning per key,
//     and other lists the override sets replace the derived list.
//
// One limit follows from the opaque catalog message configs: a version of
// "1.0.0" is the builder default and therefore reads as "not set". To pin
// a declared event back to "1.0.0" use [WithMessageEnricher] with
// [catalog.WithVersion], which layers options directly.
func WithMessageOverrides(overrides map[string]catalog.MessageConfig) Option {
	return func(c *config) {
		if c.overrides == nil {
			c.overrides = make(map[string]catalog.MessageConfig, len(overrides))
		}

		maps.Copy(c.overrides, overrides)
	}
}

// MessageEnricher returns message options for one derived message, identified
// by its id. A nil or empty result leaves the message as derived.
type MessageEnricher func(msgID catalog.MessageID) []catalog.MessageOption

// WithMessageEnricher registers enrichers for ONE message kind
// ([catalog.CommandMessage], [catalog.EventMessage] or
// [catalog.QueryMessage]). Each enricher sees every derived message of that
// kind and its options are layered onto the derived options, so the enricher
// can label every event of an aggregate without a map keyed by dotted id.
// An option an enricher returns wins over the derived value; everything it
// does not return keeps the derived value. Calling it again for the same
// kind chains the enrichers in call order, and all of them run BEFORE the
// map overrides of [WithMessageOverrides] are layered on top.
func WithMessageEnricher(kind catalog.MessageKind, enrichers ...MessageEnricher) Option {
	return func(c *config) {
		if c.enrichers == nil {
			c.enrichers = make(map[catalog.MessageKind][]MessageEnricher, 1)
		}

		c.enrichers[kind] = append(c.enrichers[kind], enrichers...)
	}
}

// resolveOptions applies opts over the defaults.
func resolveOptions(opts []Option) config {
	cfg := config{ //nolint:exhaustruct_v5 // option-driven: unset fields are zero by design
		title:   defaultTitle,
		version: defaultVersion,
	}

	for _, opt := range opts {
		opt(&cfg)
	}

	if cfg.name == "" {
		cfg.name = cfg.title
	}

	if cfg.serviceID == "" {
		cfg.serviceID = catalog.ServiceID(defaultServiceID(cfg.title))
	}

	return cfg
}

// defaultServiceID lowercases the title and joins its fields with hyphens
// ("Invoice Service" → "invoice-service").
func defaultServiceID(title string) string {
	return strings.ToLower(strings.Join(strings.Fields(title), "-"))
}
