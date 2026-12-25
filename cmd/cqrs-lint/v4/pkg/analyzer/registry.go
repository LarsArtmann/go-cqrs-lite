package analyzer

import (
	"go/ast"
	"go/token"
)

// CQRSRegistry holds the cross-referenced analysis of all CQRS constructs
// found in the analyzed project.
type CQRSRegistry struct {
	Commands    []CommandMetadata
	Events      []EventInfo
	Folds       []FoldInfo
	Deciders    []DeciderInfo
	Projections []ProjectionInfo

	// EventTypesEmitted tracks event type strings emitted via event.New,
	// event.NewEvent, and event.NewEvents (whose slice argument is a literal of
	// string literals or constants; a slice held in a variable stays unrecorded).
	EventTypesEmitted map[string]EventEmission // event type string → emission location
	// EventTypesInCatalog tracks event types registered via catalog.Event.
	EventTypesInCatalog map[string]bool
	// EventTypesInSchemaDecl tracks event types declared via schema.Event /
	// schema.EventOf / the system.Schemas() builder's Event method — the
	// declaration list that drives upcasting and projection decoding
	// (DomainConfig.Schema). E021 consumes it as the declared-set.
	EventTypesInSchemaDecl map[string]EventEmission // event type string → declaration location
	// SchemaEventTypes tracks event types the domain registers through the
	// system schema helpers (system.SchemaEvent[...]). A declaration, not an
	// emission: it provides a type for E018; it is not an emission for E006,
	// C038 or E004.
	SchemaEventTypes map[string]bool
	// SchemaLadders tracks each declared event's version ladder: the current
	// version and every op's source version (literal forms only — const
	// references stay unresolved). E022 consumes it to flag missing rungs:
	// a stored event at a version with no op never upcasts.
	SchemaLadders map[string]*SchemaLadder // event type string → ladder
	// CommandTypesRegistered tracks command types registered via RegisterTyped.
	// Keys MUST be struct type names — constructor-call registrations are kept
	// in ConstructorHandlers instead (T20-4).
	CommandTypesRegistered map[string]bool
	// ConstructorHandlers records the call text of RegisterTyped/RegisterQuery
	// handlers passed as constructor calls (e.g. `NewMyCommand(bus)`). The
	// concrete command type is not nameable from the call site alone; these
	// are kept OUT of CommandTypesRegistered (whose keys must be type names
	// that lookups can match) and surfaced separately for dumps and future
	// constructor-aware rules (T20-4).
	ConstructorHandlers map[string]bool
	// pendingGenericTypeParamRegs maps a generic helper function name to the
	// index of the type parameter it forwards to system.RegisterCommand as the
	// command type. Resolved against the helper's call sites in a post-pass.
	pendingGenericTypeParamRegs map[string]int

	// EventPayloadTypes tracks struct type names used as payload args to event.New().
	EventPayloadTypes map[string]bool

	// TypeConstValues maps a command.Type/query.Type constant name to its
	// string value, e.g. "GetVisitQueryType" → "GetVisitQuery". Populated by
	// scanning const declarations whose type is command.Type or query.Type.
	// Used to resolve type-constant arguments passed to Register/RegisterTyped
	// when the handler type cannot be extracted directly (method values, bare
	// identifiers). See browser-history feedback (E005/E007 false positives).
	TypeConstValues map[string]string

	// registeredTypeConsts records const names (bare identifier or selector's
	// Sel.Name) passed to Register/RegisterTyped whose target struct could not
	// be resolved at the call site. Resolved against TypeConstValues in a
	// post-pass after all files are scanned (the const decl may be in another
	// file/package).
	registeredTypeConsts []string

	// StrictApplyFolds records the set of fold function names that have been
	// wrapped in a decider.StrictApply call. B005 consults this to suppress the
	// "use decider.StrictApply" suggestion when it has already been adopted.
	// Keys are matched by the LAST identifier segment of the function name
	// (e.g. "foldCounter" for "(Decider).foldCounter" and bare "foldCounter"),
	// so that the fold's FuncName and the StrictApply arg resolve to the same
	// key regardless of qualification. See browser-history feedback (B005).
	StrictApplyFolds map[string]bool

	// pendingHandlerMethods records method names passed as handler arguments to
	// RegisterTyped/RegisterQuery whose target type could not be extracted at
	// the call site (method values like `h.handleCreateGame`). Resolved in a
	// post-pass by finding the method's FuncDecl and extracting the command/
	// query type from its parameter list. See SEC consumer feedback.
	pendingHandlerMethods map[string]bool

	// constAliasExprs records const declarations whose value is a reference
	// to another constant (bare identifier, selector expression, or
	// string(...) conversion) rather than a literal — including type-inherited
	// aliases like `eventUserRegistered = identitymodel.EventUserRegistered`.
	// Resolved into TypeConstValues by ResolveEmittedEventTypeConsts, because
	// the referenced constant may live in another file or package scanned
	// later. See cqrs-htmx feedback (C040 phantoms on alias-emitted events).
	constAliasExprs map[string]ast.Expr

	// pendingEmittedEventTypeRefs and pendingCatalogEventTypeRefs record
	// event-type arguments passed to event.New/event.NewEvent/catalog.Event
	// that could not be resolved to a string at the call site (constant
	// identifiers). Resolved against TypeConstValues by
	// ResolveEmittedEventTypeConsts after all files are scanned — the const
	// declaration and the emission site may live in different files/packages,
	// and alias chains only resolve once every declaration is scanned.
	pendingEmittedEventTypeRefs []pendingEventTypeRef
	pendingCatalogEventTypeRefs []pendingEventTypeRef

	// pendingSchemaEventTypeRefs records event-type arguments passed to
	// schema declarations (schema.Event/EventOf, builder .Event) that could
	// not be resolved to a string at the call site. Resolved alongside the
	// other pending refs by ResolveEmittedEventTypeConsts.
	pendingSchemaEventTypeRefs []pendingEventTypeRef

	// schemaBuilderIdents records per-file local variables initialized from
	// system.Schemas() ("schemas := system.Schemas()"), so builder-method
	// .Event calls through the variable resolve. Same-file only — the fluent
	// API is declared and consumed in one place.
	schemaBuilderIdents map[string]map[string]bool // file path → ident → true

	// emitHelperParams records emit helpers (package-level functions AND
	// methods) whose event.New call passes one of the helper's own PARAMETERS
	// as the event type (func newRoomEvent(t event.Type, ...) {
	// event.New(t, ...) } and func (r *Recorder) emit(eventType event.Type)
	// { event.New(eventType, ...) }). The parameter cannot be resolved at the
	// emission site; call sites of the helper carry the constant. Maps the
	// helper key → parameter index: a function by its bare name, a method by
	// "ReceiverType.method" (pointer and value receiver alike). Function call
	// sites are name-matched like StrictApplyFolds (cross-package collisions
	// are a documented limitation); a method call site is matched by receiver
	// type AND name through type information, never by name alone. See
	// nsfw-classifier feedback (2026-10-03): helper indirection made
	// soft-delete detection blind.
	emitHelperParams map[string]int

	// catalogHelperParams mirrors emitHelperParams for CATALOG declarations:
	// a top-level helper that forwards one of its own parameters as the
	// message id to catalog.Event/simple.Event (the "registerEvent[P](b,
	// aggregate, typ, summary)" wrapper shape). Maps helper name → the
	// parameter index carrying the id. ResolveCatalogHelperCalls replays each
	// call site's constant into EventTypesInCatalog. Without it a
	// wrapper-declared vocabulary stayed invisible and E004 flagged every
	// emitted event (issue #79: CRM, 21 false positives on a complete
	// catalog). Name-matched like emitHelperParams.
	catalogHelperParams map[string]int

	// converterFuncParams records local single-return converter functions
	// whose whole body is a pure conversion of one parameter
	// (`func messageID(t string) catalog.MessageID { return catalog.MessageID(t) }`).
	// Id arguments routed through such a func at catalog/emission/schema call
	// sites resolve by inlining the call with its argument in
	// ResolveConverterRoutedEventIDs. Without it a converter-mediated
	// vocabulary stayed invisible and E004 flagged every emitted event on a
	// complete catalog (issue #121, timesheets). Name-matched like
	// emitHelperParams.
	converterFuncParams map[string]bool

	// pendingConverterEventIDs carries id arguments that were call
	// expressions at scan time — unresolvable until every converter
	// declaration is known. Drained by ResolveConverterRoutedEventIDs.
	pendingConverterEventIDs []pendingConverterEventID

	// TypesWithTypeMethod records struct type names that have a Type() method.
	// Used by E007 to distinguish real CQRS query types (which implement
	// query.Query's Type() method) from DTOs whose name happens to end in "Query".
	TypesWithTypeMethod map[string]bool

	// MetaengineQueries records every metaengine.Query[I,R](collection, ...)
	// declaration with its pushdown capabilities — the utilization rules
	// (F022/F023) coach Go-side sort/filter sites over a registered R type
	// whose declaration lacks SortOnField/FilterOnField (nsfw-classifier
	// feedback, 2026-10-03).
	MetaengineQueries []QueryDeclInfo

	// MetaengineProjections records every metaengine.Query declaration that
	// has at least one fold arm (a metaengine.On / OnTyped / OnRecord /
	// OnRecordTyped argument) as the projection it is: Name is the collection,
	// EventTypes the resolved event type of each arm. Fold arms name the
	// handled event types directly, but nothing else records them, so the
	// coeffect rules (E006/E018) saw none of them. Kept apart from
	// Projections on purpose: its readers must not change behavior. Populated
	// by ResolveMetaengineFoldArms after the scan.
	MetaengineProjections []ProjectionInfo

	// AppliedPushdownKeys records the keys that have at least one APPLIED
	// pushdown read: a collection read through system.Find with
	// system.OrderBy/system.Where (keyed by the resolved collection), or a
	// metaengine.TypedReader[V] method call with metaengine.WithSort /
	// WithSortColumns / WithFilter (keyed by the type name of V). A Query
	// declaration's SortOnField/FilterOnField only pays off when a read
	// applies the sort or filter, so the pushdown credit
	// (FeatureProfile.MetaenginePushdown) requires a key that belongs to a
	// declared query: ask HasAppliedPushdownRead, never the map alone. Filled
	// by ResolveAppliedPushdownReads after the scan.
	AppliedPushdownKeys map[string]bool

	// pendingAppliedPushdownReads records the applied pushdown read sites
	// whose collection is a constant reference; drained by
	// ResolveAppliedPushdownReads once every constant declaration is scanned
	// (the constant may live in another file or package).
	pendingAppliedPushdownReads []pushdownKey

	// parametrizedPushdownReads records reads whose options come from a
	// slice parameter of the enclosing function (func heldWhere(ctx, opts
	// []metaengine.ScanOption) { reader.Scan(ctx, opts...) }): the
	// helper's key (a function by its name, a method by
	// "ReceiverType.method", like emitHelperParams) maps to each read's
	// parameter index and pushdown key. Whether the read applies a sort or
	// filter is decided at the helper's call sites; see
	// resolveParametrizedPushdownReads.
	parametrizedPushdownReads map[string][]parametrizedPushdownRead

	// pendingPushdownCallSites records every call with arguments seen during
	// the scan: a parametrized-read helper may be declared in a file scanned
	// after its callers, so the call sites wait for
	// ResolveAppliedPushdownReads, which drains them.
	pendingPushdownCallSites []pushdownCallSite

	// DataProducts records every catalog.AddDataProduct declaration site
	// with its contract completeness, for the E019 advisory.
	DataProducts []DataProductInfo
}

// QueryDeclInfo is one metaengine.Query declaration as seen at its call site.
type QueryDeclInfo struct {
	Collection string // first argument (string literal or constant name)
	ResultType string // R type name from the generic instantiation
	Volume     int    // metaengine.Volume(n) literal; 0 when absent
	HasVolume  bool
	// HasFilterOnField/HasSortOnField report declarative pushdown options on
	// the declaration.
	HasFilterOnField bool
	HasSortOnField   bool
	// FoldArms counts the declaration's fold-constructor arguments (calls to
	// metaengine.On / OnTyped / OnRecord / OnRecordTyped).
	FoldArms int
	// EventTypes lists the event type each fold arm handles, in source
	// order. Only the arms that resolve are listed: a string literal or a
	// constant reference; a struct sample is not an event-type string and
	// goes to SampleTypes. Filled by ResolveMetaengineFoldArms once every
	// constant declaration is scanned.
	EventTypes []string
	// SampleTypes lists the Go type names of the struct-sample arms, in
	// source order: metaengine.OnRecord(TaskDone{}, ...) records
	// "TaskDone". The sample-based API uses the type name as the
	// event-type string, so E006 and C038 treat a sample as the handler of
	// the event type equal to its type name; E018 ignores samples because
	// it cannot see what emits them.
	SampleTypes []string
	File        string
	Line        int

	// declName carries the identifier the Query call is assigned to (the
	// right side of a var spec or single-name assignment), recorded only for
	// an unnamed result type: its projection entry is then named after it
	// instead of the collection.
	declName string
	// foldArms carries each arm's classified event-type argument for
	// ResolveMetaengineFoldArms; nil once that post-pass has run.
	foldArms []metaengineFoldArm
	// collectionKey carries the collection argument as the applied-read
	// scanner classifies it, so HasAppliedPushdownRead matches a read of the
	// collection constant's VALUE against a declaration named by the constant
	// (Collection keeps the constant's name).
	collectionKey pushdownKey
	// pkgPath and pos locate the declaration for MetaengineProjections.
	pkgPath string
	pos     token.Position
}

// DataProductInfo is one catalog data-product declaration as seen at its
// AddDataProduct call site.
type DataProductInfo struct {
	Name         string
	File         string
	Line, Column int
	OutputCount  int
	Contracted   int // outputs carrying an explicit Contract
}

// NewCQRSRegistry creates an empty registry.
func NewCQRSRegistry() *CQRSRegistry {
	return &CQRSRegistry{
		EventTypesEmitted:           make(map[string]EventEmission),
		EventTypesInCatalog:         make(map[string]bool),
		EventTypesInSchemaDecl:      make(map[string]EventEmission),
		SchemaLadders:               make(map[string]*SchemaLadder),
		CommandTypesRegistered:      make(map[string]bool),
		ConstructorHandlers:         make(map[string]bool),
		EventPayloadTypes:           make(map[string]bool),
		TypeConstValues:             make(map[string]string),
		StrictApplyFolds:            make(map[string]bool),
		pendingHandlerMethods:       make(map[string]bool),
		constAliasExprs:             make(map[string]ast.Expr),
		TypesWithTypeMethod:         make(map[string]bool),
		emitHelperParams:            make(map[string]int),
		catalogHelperParams:         make(map[string]int),
		converterFuncParams:         make(map[string]bool),
		pendingGenericTypeParamRegs: make(map[string]int),
	}
}

// pendingEventTypeRef is one event-type argument that could not be resolved
// to a string at its call site and awaits post-pass const resolution.
type pendingEventTypeRef struct {
	constName string
	file      string
	line      int
}

// CommandByName finds a command by struct type name.
func (r *CQRSRegistry) CommandByName(name string) *CommandMetadata {
	for i := range r.Commands {
		if r.Commands[i].Name == name {
			return &r.Commands[i]
		}
	}

	return nil
}

// IsCommandRegistered returns true if a command type has been registered
// via RegisterTyped or similar.
func (r *CQRSRegistry) IsCommandRegistered(cmdType string) bool {
	return r.CommandTypesRegistered[cmdType]
}

// IsEventInCatalog returns true if an event type has been cataloged.
func (r *CQRSRegistry) IsEventInCatalog(eventType string) bool {
	return r.EventTypesInCatalog[eventType]
}

// IsEventSchemaDeclared returns true if an event type carries a schema
// declaration (schema.Event/EventOf or the system.Schemas() builder).
func (r *CQRSRegistry) IsEventSchemaDeclared(eventType string) bool {
	_, ok := r.EventTypesInSchemaDecl[eventType]
	return ok
}

// schemaLadder returns the event type's ladder, creating an empty one when
// first seen (ops may be recorded before the declaration call is scanned).
func (r *CQRSRegistry) schemaLadder(eventType string) *SchemaLadder {
	ladder, ok := r.SchemaLadders[eventType]
	if !ok {
		ladder = &SchemaLadder{}
		r.SchemaLadders[eventType] = ladder
	}

	return ladder
}
