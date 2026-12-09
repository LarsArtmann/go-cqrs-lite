package catalog

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"reflect"
	"strings"
	"unicode"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4/schema"
)

// MessageConfig is implemented by message builders produced by Command[T](),
// Event[T](), and Query[T]().
type MessageConfig interface {
	apply(serviceID ServiceID, reg *Registry)
}

const defaultVersion = "1.0.0"

type messageBuilder struct {
	kind      MessageKind
	id        MessageID
	name      string
	version   string
	summary   string
	schema    *Schema
	direction Direction
	owners    []string
	labels    map[string]string
	producers []ServiceID
	consumers []ServiceID
	triggers  []Ref
	op        *Operation
	responses []ResponseSpec
	examples  []jsontext.Value
	badges    []Badge
	repo      *Repository
	security  []string
	channels  []ChannelID

	bodyMediaType string
	bodySchema    *Schema
}

func (m *messageBuilder) apply(serviceID ServiceID, reg *Registry) {
	msg := Message{
		Kind:       m.kind,
		ID:         m.id,
		Name:       Name(m.name),
		Version:    Version(m.version),
		Summary:    Summary(m.summary),
		Schema:     m.schema,
		Direction:  m.direction,
		Owners:     m.owners,
		Labels:     m.labels,
		Producers:  m.producers,
		Consumers:  m.consumers,
		Triggers:   m.triggers,
		Operation:  m.op,
		Responses:  m.responses,
		Examples:   m.examples,
		Badges:     m.badges,
		Repository: m.repo,
		Security:   m.security,
		Channels:   m.channels,

		RequestBodyMediaType: m.bodyMediaType,
		RequestBodySchema:    m.bodySchema,
	}

	switch m.kind {
	case CommandMessage:
		reg.AddCommand(serviceID, msg)
	case EventMessage:
		reg.AddEvent(serviceID, msg)
	case QueryMessage:
		reg.AddQuery(serviceID, msg)
	}
}

// MessageOption configures a message builder.
type MessageOption func(*messageBuilder)

// WithName overrides the auto-derived message name.
func WithName(name string) MessageOption {
	return func(m *messageBuilder) {
		m.name = name
	}
}

// WithSummary sets the message summary/description.
func WithSummary(summary string) MessageOption {
	return func(m *messageBuilder) {
		m.summary = summary
	}
}

// WithVersion overrides the default message version ("1.0.0").
func WithVersion(version string) MessageOption {
	return func(m *messageBuilder) {
		m.version = version
	}
}

// Owners sets the list of owners (teams or individuals) for the message.
func Owners(owners ...string) MessageOption {
	return func(m *messageBuilder) {
		m.owners = owners
	}
}

// Channels links the message to declared channels. The Channel side of the
// association is declared via Builder.AddChannel + ChannelMessages; without
// this option there was no supported way to set the message→channel direction,
// leaving the docserver's message-page channel links permanently empty.
func Channels(ids ...ChannelID) MessageOption {
	return func(m *messageBuilder) {
		m.channels = append(m.channels, ids...)
	}
}

// Labels sets key-value labels for cross-cutting grouping.
func Labels(labels map[string]string) MessageOption {
	return func(m *messageBuilder) {
		m.labels = labels
	}
}

// Producers sets the list of service IDs that produce this message.
func Producers(ids ...ServiceID) MessageOption {
	return func(m *messageBuilder) {
		m.producers = ids
	}
}

// Consumers sets the list of service IDs that consume this message.
func Consumers(ids ...ServiceID) MessageOption {
	return func(m *messageBuilder) {
		m.consumers = ids
	}
}

// MsgOperation maps this message to an HTTP endpoint.
func MsgOperation(method, path string, statusCodes ...string) MessageOption {
	return func(m *messageBuilder) {
		m.op = &Operation{Method: Method(method), Path: path, StatusCodes: statusCodes}
	}
}

// Response adds a typed response with a body schema auto-derived from T.
func Response[T any](statusCode, description string) MessageOption {
	return func(m *messageBuilder) {
		m.responses = append(m.responses, ResponseSpec{
			StatusCode:  statusCode,
			Description: description,
			Schema:      schema.FromType[T](),
		})
	}
}

// WithResponse adds a typed response without a body schema (e.g. 204 No Content).
func WithResponse(statusCode, description string) MessageOption {
	return func(m *messageBuilder) {
		m.responses = append(m.responses, ResponseSpec{
			StatusCode:  statusCode,
			Description: description,
		})
	}
}

// WithParam adds an HTTP parameter to this message.
// The parameter exports as an untyped string; use [WithTypedParam] to declare
// an integer, boolean, enum, or any other typed shape.
func WithParam(name, location, description string, required bool) MessageOption {
	return func(m *messageBuilder) {
		if m.schema == nil {
			m.schema = &Schema{Type: TypeObject, Properties: map[string]Property{}}
		}

		if m.schema.Parameters == nil {
			m.schema.Parameters = []Parameter{}
		}

		m.schema.Parameters = append(m.schema.Parameters, Parameter{
			Name: name, In: location, Description: description, Required: required,
		})
	}
}

// WithExample adds an example payload to this message.
func WithExample(value any) MessageOption {
	return func(m *messageBuilder) {
		raw, err := json.Marshal(value, json.Deterministic(true))
		if err != nil {
			return
		}

		m.examples = append(m.examples, jsontext.Value(raw))
	}
}

// MsgSecurity attaches security scheme IDs to this message.
func MsgSecurity(schemeIDs ...string) MessageOption {
	return func(m *messageBuilder) {
		m.security = schemeIDs
	}
}

// MsgBadges adds visual badges to this message.
func MsgBadges(badges ...Badge) MessageOption {
	return func(m *messageBuilder) {
		m.badges = badges
	}
}

// MsgRepository attaches code repository metadata to this message.
func MsgRepository(language, url string) MessageOption {
	return func(m *messageBuilder) {
		m.repo = &Repository{Language: Language(language), URL: URL(url)}
	}
}

// Command creates a command message configuration for catalog.Builder.AddService.
// The schema is auto-derived from T using reflection on its struct fields and tags.
// The name is auto-derived from T's type name (e.g. CreateUserCmd → "Create User").
// Direction defaults to Receives.
func Command[T any](id MessageID, opts ...MessageOption) MessageConfig {
	return newMessageBuilder[T](CommandMessage, id, Receives, opts)
}

// Event creates an event message configuration for catalog.Builder.AddService.
// The schema is auto-derived from T using reflection on its struct fields and tags.
// The name is auto-derived from T's type name (e.g. UserCreatedEvent → "User Created").
// Direction must be explicit (Sends or Receives).
func Event[T any](id MessageID, direction Direction, opts ...MessageOption) MessageConfig {
	return newMessageBuilder[T](EventMessage, id, direction, opts)
}

// Query creates a query message configuration for catalog.Builder.AddService.
// The schema is auto-derived from T using reflection on its struct fields and tags.
// The name is auto-derived from T's type name (e.g. GetUserQuery → "Get User").
// Direction defaults to Receives.
func Query[T any](id MessageID, opts ...MessageOption) MessageConfig {
	return newMessageBuilder[T](QueryMessage, id, Receives, opts)
}

func newMessageBuilder[T any](
	kind MessageKind,
	msgID MessageID,
	direction Direction,
	opts []MessageOption,
) MessageConfig {
	eventType := reflect.TypeFor[T]()

	name := camelCaseToHuman(eventType.Name())
	// Clone before applying options: FromReflect returns the SHARED cached
	// schema for the type, and options (WithParam) append to its Parameters.
	// Without the clone, concurrent builds race on the cached schema and
	// leak parameters into each other.
	sch := schema.FromReflect(eventType).Clone()

	msgBuilder := &messageBuilder{
		kind:      kind,
		id:        msgID,
		name:      name,
		version:   defaultVersion,
		summary:   "",
		schema:    sch,
		direction: direction,
	}

	for _, opt := range opts {
		opt(msgBuilder)
	}

	return msgBuilder
}

// cmdSuffix is extracted to a constant because it appears 3+ times across the codebase.
const cmdSuffix = "Cmd"

func camelCaseToHuman(s string) string {
	knownSuffixes := []string{
		"Command",
		cmdSuffix,
		"Event",
		"Evt",
		"Query",
		"Qry",
	}

	for _, suffix := range knownSuffixes {
		if stripped, ok := strings.CutSuffix(s, suffix); ok && stripped != "" {
			s = stripped

			break
		}
	}

	var result strings.Builder

	runes := []rune(s)

	for i, r := range runes {
		switch {
		case i == 0:
			result.WriteRune(unicode.ToUpper(r))
		case unicode.IsUpper(r) && startsWord(runes, i):
			result.WriteRune(' ')
			result.WriteRune(r)
		default:
			result.WriteRune(r)
		}
	}

	return result.String()
}

// startsWord reports whether the uppercase rune at runes[i] begins a new word
// rather than continuing an initialism run (ID, URL, API...). Standard camel
// splitter rule: a word starts on a lower-to-upper transition, after a digit,
// or when the uppercase rune is followed by a lowercase one (the last rune of
// an initialism run before the next camel word, e.g. the S in "IDSet").
func startsWord(runes []rune, i int) bool {
	prev := runes[i-1]

	if unicode.IsLower(prev) || unicode.IsDigit(prev) {
		return true
	}

	return unicode.IsUpper(prev) && i+1 < len(runes) && unicode.IsLower(runes[i+1])
}
