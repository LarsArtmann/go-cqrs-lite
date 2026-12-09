package system

import (
	"slices"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
)

// RegisterCommandOption tunes command registration.
type RegisterCommandOption func(*registerCommandConfig)

type registerCommandConfig struct {
	streamType string
	emits      []event.Type
	declared   bool
}

type commandDeclaration struct {
	streamType string
	emits      []event.Type
	declared   bool
}

// Emits declares the event types the command can emit. Repeatable; duplicates are removed.
func Emits(types ...event.Type) RegisterCommandOption {
	return func(c *registerCommandConfig) {
		c.declared = true
		c.emits = append(c.emits, types...)
	}
}

// OnStream declares the stream type the command targets (metadata only; routing is unchanged).
func OnStream(streamType string) RegisterCommandOption {
	return func(c *registerCommandConfig) { c.streamType = streamType }
}

func (c registerCommandConfig) declaration() commandDeclaration {
	emits := slices.Clone(c.emits)
	slices.Sort(emits)
	emits = slices.Compact(emits)

	return commandDeclaration{streamType: c.streamType, emits: emits, declared: c.declared}
}
