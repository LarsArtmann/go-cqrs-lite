package event

import (
	"context"

	"github.com/larsartmann/go-cqrs-lite/core/v5/id"
	"github.com/larsartmann/go-cqrs-lite/core/v5/record"
)

// Causation is the typed representation of command causation on an event
// (ADR-0031). It records which command produced this event, replacing the
// stringly-typed Custom[MetadataKeyCommandType]/Custom[MetadataKeyCommandID]
// pattern while keeping those entries for v2 backward compatibility.
// art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
//
// Deprecated: removed with the v4 train (T26). The canonical causation home
// is the event's cause field ([ImmutableEvent.Cause], stamped by
// [WithCause]); this metadata twin stays so dual-window consumers can keep
// reading metadata.Causation.
type Causation struct {
	CommandType Type
	CommandID   id.CommandID
}

type ctxKeyCausality struct{} // art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26

type causalityCtx struct {
	commandType string
	commandID   id.CommandID
}

// WithCommandCausality stores command type and ID in the context so that
// events created during this command's execution automatically trace back
// to the command that caused them.
//
// Usage in a command handler:
//
//	ctx = event.WithCommandCausality(ctx, "create_user", cmdID)
//	// pass ctx to decider.Execute — events will carry command metadata
func WithCommandCausality(
	ctx context.Context,
	commandType string,
	commandID id.CommandID,
) context.Context {
	return context.WithValue(ctx, ctxKeyCausality{}, causalityCtx{
		commandType: commandType,
		commandID:   commandID,
	})
}

// CommandCausalityFromContext returns the command type and ID stored in the
// context, if any. Returns zero values if no command causality was set.
func CommandCausalityFromContext(
	ctx context.Context,
) (string, id.CommandID, bool) {
	v, exists := ctx.Value(ctxKeyCausality{}).(causalityCtx)
	if !exists {
		return "", id.CommandID{}, false
	}

	return v.commandType, v.commandID, true
}

// CommandCausalityEnricher creates a ContextEnricher that propagates command
// type and ID from the context into event metadata. Use with decider's
// WithEnricher option to automatically trace every event back to the command
// that produced it.
//
//	repo, _ := decider.NewRepository[State](store, bus, d,
//	    decider.WithEnricher(event.CommandCausalityEnricher))
func CommandCausalityEnricher(ctx context.Context) []Option {
	cmdType, cmdID, ok := CommandCausalityFromContext(ctx)
	if !ok {
		return nil
	}

	return []Option{
		WithCause(record.Cause{Kind: record.CauseCommand, ID: cmdID.String()}),
		WithCausation(Type(cmdType), cmdID),
		WithCustom(MetadataKeyCommandType, cmdType),
		WithCustom(MetadataKeyCommandID, cmdID.String()),
	}
}
