package decider

import (
	"context"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4/eventtest"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

var zzSink any

func TestZZAllocs(t *testing.T) {
	ref := id.NewStreamRef("Counter", id.NewStreamID())
	cache := NewStateCache[counterState](128)
	cache.Put(ref, counterState{Count: 42}, event.Version(10))
	get := testing.AllocsPerRun(20000, func() {
		if _, _, ok := cache.Get(ref); !ok {
			t.Fatal("miss")
		}
	})
	put := testing.AllocsPerRun(20000, func() {
		cache.Put(ref, counterState{Count: 42}, event.Version(10))
	})
	state := counterState{Count: 42}
	clone := testing.AllocsPerRun(20000, func() {
		out, err := cloneState(&state)
		if err != nil {
			t.Fatal(err)
		}
		zzSink = out
	})
	t.Logf("get=%v put=%v clone=%v", get, put, clone)
}

func TestZZAllocsLoad(t *testing.T) {
	ref := id.NewStreamRef("Counter", id.NewStreamID())
	evts := make([]event.Event, 0, 50)
	for i := range 50 {
		evt, err := event.NewEvent(event.Type("counter.incremented"), ref.ID, "Counter", event.Version(i+1), []byte("{}"))
		if err != nil {
			t.Fatal(err)
		}
		evts = append(evts, evt)
	}
	store := eventtest.NewFakeStore()
	if err := store.AppendBatch(context.Background(), ref, evts); err != nil {
		t.Fatal(err)
	}
	repo, err := NewRepository(store, eventtest.NewFakeBus(), Decider[counterState]{Apply: foldCounter},
		WithStateCache[counterState](NewStateCache[counterState](128)))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, _, err := repo.LoadRef(ctx, ref); err != nil {
		t.Fatal(err)
	}
	load := testing.AllocsPerRun(20000, func() {
		if _, _, err := repo.LoadRef(ctx, ref); err != nil {
			t.Fatal(err)
		}
	})
	t.Logf("load=%v", load)
}
