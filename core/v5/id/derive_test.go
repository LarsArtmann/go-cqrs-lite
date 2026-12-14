package id_test

import (
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/core/v5/id"
)

func TestDeriveAggregateID(t *testing.T) {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	t.Parallel()

	tests := []struct {
		name   string
		a, b   id.StreamID
		wantEq bool
	}{
		{
			"deterministic",
			id.DeriveStreamID("lock", "user1", "resource1"),
			id.DeriveStreamID("lock", "user1", "resource1"),
			true,
		},
		{
			"different inputs",
			id.DeriveStreamID("lock", "user1", "resource1"),
			id.DeriveStreamID("lock", "user2", "resource1"),
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.a == tt.b; got != tt.wantEq {
				t.Errorf("a == b = %v, want %v", got, tt.wantEq)
			}
		})
	}
}

func TestDeriveAggregateID_DifferentNamespace(t *testing.T) {
	t.Parallel()

	a := id.DeriveStreamID("lock", "user1")
	b := id.DeriveStreamID("unlock", "user1")

	if a == b {
		t.Error("different namespaces should produce different IDs")
	}
}

func TestDeriveAggregateID_NotZero(t *testing.T) {
	t.Parallel()

	got := id.DeriveStreamID("test")

	if got.IsZero() {
		t.Error("derived ID should not be zero")
	}

	if got.String() == "" {
		t.Error("derived ID should not be empty string")
	}
}

type mockStringer struct{ s string }

func (m mockStringer) String() string { return m.s }

func TestAggregateIDFrom(t *testing.T) {
	t.Parallel()

	s := mockStringer{s: "custom-domain-id-123"}
	got := id.StreamIDFrom(s)

	if got.Get() != "custom-domain-id-123" {
		t.Errorf("got %q, want custom-domain-id-123", got.Get())
	}
}

func TestDeriveCommandID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		a, b   id.CommandID
		wantEq bool
	}{
		{
			"deterministic",
			id.DeriveCommandID("deriver", "evt-123", "0"),
			id.DeriveCommandID("deriver", "evt-123", "0"),
			true,
		},
		{
			"different index",
			id.DeriveCommandID("deriver", "evt-123", "0"),
			id.DeriveCommandID("deriver", "evt-123", "1"),
			false,
		},
		{
			"different event",
			id.DeriveCommandID("deriver", "evt-123", "0"),
			id.DeriveCommandID("deriver", "evt-456", "0"),
			false,
		},
		{
			"different namespace",
			id.DeriveCommandID("deriver", "evt-123"),
			id.DeriveCommandID("saga", "evt-123"),
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.a == tt.b; got != tt.wantEq {
				t.Errorf("a == b = %v, want %v", got, tt.wantEq)
			}
		})
	}
}

func TestDeriveCommandID_IsValidULID(t *testing.T) {
	t.Parallel()

	got := id.DeriveCommandID("deriver", "evt-123", "0")

	if got.IsZero() {
		t.Fatal("derived command ID should not be zero")
	}

	// Derived CommandIDs are ULID-encoded (first 16 bytes of SHA-256 packed
	// into a ulid.ULID), so the string form must be a parseable ULID.
	parsed, err := id.ParseCommandID(got.String())
	if err != nil {
		t.Errorf(
			"derived command ID %q should round-trip through ParseCommandID: %v",
			got.String(),
			err,
		)
	}

	if parsed != got {
		t.Errorf("round-trip mismatch: %v != %v", parsed, got)
	}
}

func TestDeriveCommandID_ZeroTimestamp(t *testing.T) {
	t.Parallel()

	derived := id.DeriveCommandID("deriver", "evt-123", "0")
	fresh := id.NewCommandID()

	// Derived IDs must have a zero timestamp (epoch sentinel).
	if !id.IsDerivedCommandID(derived) {
		t.Error("DeriveCommandID result should be detected as derived")
	}

	if id.IsDerivedCommandID(fresh) {
		t.Error("NewCommandID result should NOT be detected as derived")
	}

	// id.ULID on a derived ID must return Unix epoch (1970-01-01), not garbage.
	ts := id.ULID[id.CommandMarker](derived)
	epoch := time.Unix(0, 0)
	if !ts.Equal(epoch) {
		t.Errorf("derived CommandID timestamp should be Unix epoch (1970), got %v", ts)
	}
}

// Golden values captured on 2026-12-11 from the NUL-free SHA-256 path BEFORE
// inputs containing a NUL byte moved to the length-prefixed SHA-512/256
// encoding. NUL-free inputs must keep deriving byte-identical IDs (zero
// migration), so these strings are frozen.
const ( // art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	// hex(hashNamespacedKeys("lock", "user-1", "res-7")), the Get() value of
	// the derived StreamID.
	goldenStreamIDLockUser1Res7 = "db5d4a9ec715db2b68abf8b5e36b44e46a9c74165f1767ea0f9798e7946403fe"
	// DeriveCommandID("dedupe", "order-9"): ULID over the first 10 bytes of
	// hashNamespacedKeys("dedupe", "order-9") =
	// 94e0ca0c96b1a7b48020b40917c7e99a6034d89c79ff1860807d3e76f900f6b8.
	goldenCommandIDDedupeOrder9 = "0000000000JKGCM34PP6KV9010"
)

// deriveInput is one DeriveStreamID/DeriveCommandID argument list: a
// namespace plus zero or more keys.
type deriveInput struct { // art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	namespace string
	keys      []string
}

// streamID derives the StreamID for the input.
func (input deriveInput) streamID() id.StreamID {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	return id.DeriveStreamID(input.namespace, input.keys...)
}

// commandID derives the CommandID for the input.
func (input deriveInput) commandID() id.CommandID {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	return id.DeriveCommandID(input.namespace, input.keys...)
}

// hasNUL reports whether the namespace or any key contains a NUL byte.
func (input deriveInput) hasNUL() bool {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	return strings.ContainsRune(input.namespace, 0) ||
		slices.ContainsFunc(input.keys, func(key string) bool { return strings.ContainsRune(key, 0) })
}

// String renders the input as its DeriveStreamID/DeriveCommandID call.
func (input deriveInput) String() string {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	return fmt.Sprintf("(%q, %q)", input.namespace, input.keys)
}

// legacyHashMessage rebuilds the byte string that NUL-free inputs are hashed
// under: the namespace, then a NUL byte before every key.
func legacyHashMessage(input deriveInput) string {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	var message strings.Builder
	message.WriteString(input.namespace)

	for _, key := range input.keys {
		message.WriteString("\x00")
		message.WriteString(key)
	}

	return message.String()
}

// lengthPrefixedHashMessage rebuilds the byte string that NUL-containing
// inputs are hashed under: every field as a uvarint byte length followed by
// the field bytes, namespace first, then each key.
func lengthPrefixedHashMessage(input deriveInput) string {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	var message strings.Builder
	message.Write(binary.AppendUvarint(nil, uint64(len(input.namespace))))
	message.WriteString(input.namespace)

	for _, key := range input.keys {
		message.Write(binary.AppendUvarint(nil, uint64(len(key))))
		message.WriteString(key)
	}

	return message.String()
}

// assertDistinctDerivations fails the test when both inputs derive the same
// StreamID or the same CommandID.
func assertDistinctDerivations(t *testing.T, left, right deriveInput) {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	t.Helper()

	if left.streamID() == right.streamID() {
		t.Errorf("DeriveStreamID: %s and %s derive the same ID %s", left, right, left.streamID().Get())
	}

	if left.commandID() == right.commandID() {
		t.Errorf("DeriveCommandID: %s and %s derive the same ID %s", left, right, left.commandID().String())
	}
}

// nulContainingInputs returns inputs that each contain at least one NUL byte,
// in the namespace, in a key, or in both. Several of them hashed to the same
// legacy byte string before the length-prefixed variant encoding existed.
func nulContainingInputs() []deriveInput {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	return []deriveInput{
		{"a", []string{"b\x00c"}},
		{"a\x00b", []string{"c"}},
		{"", []string{"\x00a"}},
		{"\x00", []string{"a"}},
		{"ns", []string{"a\x00b"}},
		{"ns", []string{"a", "b\x00"}},
		{"ns", []string{"a", "\x00b"}},
		{"ns", []string{"a\x00", "b"}},
		{"ns\x00a", []string{"b"}},
		{"a\x00", []string{"b"}},
		{"a", []string{"\x00b"}},
		{"\x00", []string{""}},
		{"", []string{"", "\x00"}},
		{"\x00", nil},
		{"n\x00s", []string{"a\x00b", "c\x00d"}},
		{"\x00\x00", []string{"\x00\x00"}},
		{"ns\x00", []string{"\x00ns", "k\x00ey"}},
	}
}

// nulFreeInputs returns inputs without any NUL byte. They stay on the SHA-256
// path; the control-byte rows feed SHA-256 the same byte string that some
// NUL-containing inputs feed SHA-512/256 (see
// TestDerive_NULInput_NeverEqualsNULFreeInput).
func nulFreeInputs() []deriveInput {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	return []deriveInput{
		{"lock", []string{"user-1", "res-7"}},
		{"dedupe", []string{"order-9"}},
		{"ns", []string{"a", "b"}},
		{"ns", []string{"ab"}},
		{"", []string{"a"}},
		{"a", []string{"bc"}},
		{"ns", nil},
		{"", []string{""}},
		{"\x01", []string{"", ""}},
		{"\x02a", []string{"", ""}},
		{"", []string{"\x01", ""}},
	}
}

// TestDerive_NULFreeInputs_Unchanged pins the IDs of inputs without a NUL
// byte: they must stay byte-identical to the SHA-256 values derived before
// the NUL-containing variant encoding was introduced (zero migration).
func TestDerive_NULFreeInputs_Unchanged(t *testing.T) {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	t.Parallel()

	tests := []struct {
		input       deriveInput
		wantStream  string
		wantCommand string
	}{
		{
			deriveInput{"lock", []string{"user-1", "res-7"}},
			goldenStreamIDLockUser1Res7,
			"",
		},
		{
			deriveInput{"dedupe", []string{"order-9"}},
			"94e0ca0c96b1a7b48020b40917c7e99a6034d89c79ff1860807d3e76f900f6b8",
			goldenCommandIDDedupeOrder9,
		},
		{
			deriveInput{"deriver", []string{"evt-123", "0"}},
			"f1ea366f3e8684ed416b6c87180a559df6942174793d1e9e7c7b193bda4c7e9b",
			"0000000000Y7N3CVSYGT2ETGBB",
		},
		{
			deriveInput{"ns", []string{"a", "b"}},
			"a1dbe38eb9cd7c8cf902046d72bf4b934a397188d5da1ec877b45c7862cf9fe7",
			"",
		},
		{
			deriveInput{"", []string{"a"}},
			"022a6979e6dab7aa5ae4c3e5e45f7e977112a7e63593820dbec1ec738a24f93c",
			"",
		},
		{
			deriveInput{"ns", nil},
			"7bfba6e0021f1fd1183dfefe60216f13140365788780f2a26fd8fc1f08b2aa2c",
			"",
		},
		{
			deriveInput{"ns", []string{""}},
			"f42465f7d066fec7182b541f866127876a0f8c7bf0e936f70a1de34a323125ea",
			"",
		},
		{
			deriveInput{"lock", []string{"user1", "resource1"}},
			"a9dd830efcb3f045404165e7bcd199a2cd7a1752b8b16e361e64fcd4193c42cf",
			"",
		},
	}

	for _, tt := range tests {
		if tt.input.hasNUL() {
			t.Fatalf("table row %s contains a NUL byte; it does not belong in the NUL-free golden", tt.input)
		}

		if got := tt.input.streamID().Get(); got != tt.wantStream {
			t.Errorf("DeriveStreamID%s = %s, want %s", tt.input, got, tt.wantStream)
		}

		if tt.wantCommand != "" {
			if got := tt.input.commandID().String(); got != tt.wantCommand {
				t.Errorf("DeriveCommandID%s = %s, want %s", tt.input, got, tt.wantCommand)
			}
		}
	}
}

// TestDerive_NULAliasingPairs_Differ covers the input pairs whose
// NUL-separated legacy encoding was the same byte string (found by the
// nightly fuzzer on 2026-12-11): both sides of every pair derived the same
// StreamID and the same CommandID. Each row keeps proving that it still
// spells the same legacy message, so the table cannot silently stop
// reproducing the bug.
func TestDerive_NULAliasingPairs_Differ(t *testing.T) {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	t.Parallel()

	tests := []struct {
		name string
		a, b deriveInput
	}{
		{
			"NUL moves from the key into the namespace",
			deriveInput{"a", []string{"b\x00c"}},
			deriveInput{"a\x00b", []string{"c"}},
		},
		{
			"NUL moves from the key into the empty namespace",
			deriveInput{"", []string{"\x00a"}},
			deriveInput{"\x00", []string{"a"}},
		},
		{
			"two keys versus one key with an inner NUL",
			deriveInput{"ns", []string{"a", "b"}},
			deriveInput{"ns", []string{"a\x00b"}},
		},
		{
			"NUL moves from the namespace into the key",
			deriveInput{"ns\x00a", []string{"b"}},
			deriveInput{"ns", []string{"a\x00b"}},
		},
		{
			"NUL at the field boundary on both sides",
			deriveInput{"a\x00", []string{"b"}},
			deriveInput{"a", []string{"\x00b"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if !tt.a.hasNUL() && !tt.b.hasNUL() {
				t.Fatalf("stale table row: at least one of %s and %s must contain a NUL byte", tt.a, tt.b)
			}

			if legacyHashMessage(tt.a) != legacyHashMessage(tt.b) {
				t.Fatalf("stale table row: %s and %s no longer share a legacy message", tt.a, tt.b)
			}

			assertDistinctDerivations(t, tt.a, tt.b)
		})
	}
}

// TestDerive_NULInputs_PairwiseDistinct checks the injective property of the
// length-prefixed encoding: every pair of different NUL-containing inputs
// derives a different StreamID and a different CommandID.
func TestDerive_NULInputs_PairwiseDistinct(t *testing.T) {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	t.Parallel()

	inputs := nulContainingInputs()

	for _, input := range inputs {
		if !input.hasNUL() {
			t.Errorf("table row %s contains no NUL byte; it belongs to the NUL-free table", input)
		}
	}

	for leftIndex, left := range inputs {
		for _, right := range inputs[leftIndex+1:] {
			assertDistinctDerivations(t, left, right)
		}
	}
}

// TestDerive_NULInput_NeverEqualsNULFreeInput checks that the SHA-512/256
// variant path never shares an ID with the SHA-256 legacy path. Rows marked
// sameHashInputBytes feed the two hash functions the SAME byte string, so
// their IDs differ only because the variant path does not reuse SHA-256.
func TestDerive_NULInput_NeverEqualsNULFreeInput(t *testing.T) {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	t.Parallel()

	tests := []struct {
		name               string
		withNUL            deriveInput
		nulFree            deriveInput
		sameHashInputBytes bool
	}{
		{
			"NUL namespace versus 0x01 namespace with two empty keys",
			deriveInput{"\x00", []string{""}},
			deriveInput{"\x01", []string{"", ""}},
			true,
		},
		{
			"NUL-suffixed namespace versus 0x02-prefixed namespace",
			deriveInput{"a\x00", []string{""}},
			deriveInput{"\x02a", []string{"", ""}},
			true,
		},
		{
			"NUL key versus 0x01 key",
			deriveInput{"", []string{"\x00"}},
			deriveInput{"", []string{"\x01", ""}},
			true,
		},
		{
			"NUL key versus the NUL-free split that shared its legacy digest",
			deriveInput{"ns", []string{"a\x00b"}},
			deriveInput{"ns", []string{"a", "b"}},
			false,
		},
		{
			"NUL namespace versus empty namespace",
			deriveInput{"\x00", []string{"a"}},
			deriveInput{"", []string{"a"}},
			false,
		},
		{
			"NUL inside the key versus the key without it",
			deriveInput{"a\x00b", []string{"c"}},
			deriveInput{"ab", []string{"c"}},
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if !tt.withNUL.hasNUL() || tt.nulFree.hasNUL() {
				t.Fatalf("stale table row: %s must contain a NUL byte and %s must not", tt.withNUL, tt.nulFree)
			}

			if tt.sameHashInputBytes && lengthPrefixedHashMessage(tt.withNUL) != legacyHashMessage(tt.nulFree) {
				t.Fatalf("stale table row: %s and %s no longer share their hash input bytes", tt.withNUL, tt.nulFree)
			}

			assertDistinctDerivations(t, tt.withNUL, tt.nulFree)
		})
	}

	// Cross product of both tables: no NUL-containing input may share an ID
	// with any NUL-free input.
	for _, withNUL := range nulContainingInputs() {
		for _, nulFree := range nulFreeInputs() {
			assertDistinctDerivations(t, withNUL, nulFree)
		}
	}
}
