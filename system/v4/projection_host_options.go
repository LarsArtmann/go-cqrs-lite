package system

import (
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/watermill/v4"
)

// projectionHostOptions assembles the options for the projection host: the
// consumer's own first, then the live subscription on the system bus.
//
// When the constructor built the bus, live delivery is ordered behind the
// catch-up drain: the in-process watermill bus registers the handler and
// returns from SubscribeAll, so the drain runs and opens the gate. A
// subscriber whose SubscribeAll blocks must never get that ordering: the
// drain could not start and every live event would wait forever.
func projectionHostOptions(domain DomainConfig, bus event.Bus) []projectionhost.HostOption {
	opts := append(
		make([]projectionhost.HostOption, 0, len(domain.ProjectionHostOptions)+2),
		domain.ProjectionHostOptions...,
	)

	if _, ok := bus.(event.Subscriber); !ok {
		return opts
	}

	opts = append(opts, projectionhost.WithSubscriber(bus))

	if _, ok := bus.(*watermill.EventBus); ok {
		opts = append(opts, projectionhost.WithLiveDeliveryAfterCatchUp())
	}

	return opts
}
