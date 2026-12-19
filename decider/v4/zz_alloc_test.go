package decider

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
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
		out, err := cloneState(state)
		if err != nil {
			t.Fatal(err)
		}
		zzSink = out
	})
	t.Logf("get=%v put=%v clone=%v", get, put, clone)
}
