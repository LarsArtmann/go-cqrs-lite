package decider

import (
	"errors"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

type timeState struct {
	At time.Time
}

// TestCloneState_RefusesCloneThatDiffers pins the coded refusal behind the
// lossy-clone rule (#209): a clone the codec changed is never handed out,
// and the error names the reason.
func TestCloneState_RefusesCloneThatDiffers(t *testing.T) {
	t.Parallel()

	state := timeState{At: time.Date(2026, 12, 18, 19, 45, 11, 43159273, time.UTC)}

	clone, err := cloneState(&state)
	if !errors.Is(err, errCacheCloneLossy) {
		t.Fatalf("a changed clone must be refused with errCacheCloneLossy, got %v (clone %+v)", err, clone)
	}

	if code := errorfamily.Code(err); code != "decider.cache_clone_lossy" {
		t.Errorf("code = %q, want decider.cache_clone_lossy", code)
	}

	if family := errorfamily.Classify(err); family != errorfamily.Infrastructure {
		t.Errorf("family = %v, want %v (the cache could not do its job)", family, errorfamily.Infrastructure)
	}
}

// TestCloneState_ReturnsCloneThatMatches shows the other side of the rule:
// an unchanged clone is returned and shares nothing with the original.
func TestCloneState_ReturnsCloneThatMatches(t *testing.T) {
	t.Parallel()

	state := struct {
		Name  string
		Items []string
	}{Name: "Acme", Items: []string{"a"}}

	clone, err := cloneState(&state)
	if err != nil {
		t.Fatalf("cloneState: %v", err)
	}

	if clone == &state {
		t.Fatal("clone must be a fresh value, not the original")
	}

	if clone.Name != state.Name || len(clone.Items) != 1 || clone.Items[0] != "a" {
		t.Fatalf("clone = %+v, want %+v", *clone, state)
	}

	clone.Items[0] = "mutated"

	if state.Items[0] != "a" {
		t.Fatal("clone shares its slice backing array with the original")
	}
}

// unencodableState cannot be encoded. undecodableState encodes to a byte
// string it then refuses to decode, the only codec failure the clone can
// hit after a successful encode: the decoder calls UnmarshalBinary for byte
// strings alone.
type unencodableState struct {
	Fn func()
}

type undecodableState struct {
	Value byte
}

func (s undecodableState) MarshalBinary() ([]byte, error) { return []byte{s.Value}, nil }

func (undecodableState) UnmarshalBinary([]byte) error { return errors.New("boom") }

// TestCloneState_WrapsCodecErrors names the coded error of each codec
// failure: the cache turns it into a miss, the caller can still see why.
func TestCloneState_WrapsCodecErrors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		clone func() error
		code  string
	}{
		{
			name: "encode",
			clone: func() error {
				_, err := cloneState(&unencodableState{Fn: func() {}})

				return err
			},
			code: "decider.cache_clone_encode",
		},
		{
			name: "decode",
			clone: func() error {
				_, err := cloneState(&undecodableState{Value: 1})

				return err
			},
			code: "decider.cache_clone_decode",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if code := errorfamily.Code(tc.clone()); code != tc.code {
				t.Fatalf("code = %q, want %s", code, tc.code)
			}
		})
	}
}

// TestStateCache_GetDropsLossyEntry pins the egress side: an entry that
// cannot come back unchanged is never served and is dropped, so it cannot
// mask the full-load path. Put refuses such a state, so the entry is
// planted behind its back.
func TestStateCache_GetDropsLossyEntry(t *testing.T) {
	t.Parallel()

	cache := NewStateCache[timeState](4).(*otterCache[timeState])
	ref := id.NewStreamRef("Party", id.NewStreamID())
	key := ref.String()

	cache.cache.Set(key, &cacheEntry[timeState]{
		state:   timeState{At: time.Date(2026, 12, 18, 19, 45, 11, 43159273, time.UTC)},
		version: event.Version(3),
	})

	if _, _, ok := cache.Get(ref); ok {
		t.Fatal("a changed clone must be a miss, never a hit")
	}

	if _, ok := cache.cache.GetIfPresent(key); ok {
		t.Fatal("the entry must be dropped after the refused clone")
	}
}
