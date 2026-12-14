package id

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"strings"
)

// hashNamespacedKeys returns the digest of namespace followed by each key.
// Shared by DeriveStreamID, DeriveCommandID, and any future deterministic-ID
// derivation.
//
// NUL-free inputs (no 0x00 byte in the namespace or in any key) keep the
// original encoding: the SHA-256 digest of namespace followed by each key
// separated by a NUL byte. Every ID ever derived from such inputs stays
// byte-identical (zero migration). The NUL separator prevents ambiguity when
// a key can itself contain the namespace bytes (e.g. namespace="ab",
// keys=["cd"] vs namespace="abc", keys=["d"] would collide without it).
//
// That encoding is not injective once a field contains a NUL byte: ("a",
// "b\x00c") and ("a\x00b", "c") hash the same bytes. When the namespace or
// any key contains a NUL byte, the fields are therefore hashed as an
// unambiguous length-prefixed message (uvarint byte length, then the field
// bytes; namespace first, then each key) under a DIFFERENT hash function,
// SHA-512/256. The length prefix makes the encoding injective, and the
// different hash function guarantees that a variant digest can never equal a
// legacy digest short of a cross-function collision. Plain SHA-256 over the
// length-prefixed message would not do: every byte string is the legacy
// message of some NUL-free input, so it would still alias.
func hashNamespacedKeys(namespace string, keys ...string) []byte {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	if hasNUL(namespace, keys) {
		return hashNamespacedKeysLengthPrefixed(namespace, keys)
	}

	hasher := sha256.New()
	_, _ = hasher.Write([]byte(namespace))

	for _, key := range keys {
		_, _ = hasher.Write([]byte{0})
		_, _ = hasher.Write([]byte(key))
	}

	return hasher.Sum(nil)
}

// hasNUL reports whether the namespace or any of the keys contains a NUL byte.
func hasNUL(namespace string, keys []string) bool {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	if strings.ContainsRune(namespace, 0) {
		return true
	}

	for _, key := range keys {
		if strings.ContainsRune(key, 0) {
			return true
		}
	}

	return false
}

// hashNamespacedKeysLengthPrefixed returns the SHA-512/256 digest of the
// encoding used for inputs that contain a NUL byte: every field (namespace
// first, then each key) as a uvarint byte length followed by the field bytes.
// See hashNamespacedKeys for why this path must not use SHA-256.
func hashNamespacedKeysLengthPrefixed(namespace string, keys []string) []byte {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	hasher := sha512.New512_256()
	_, _ = hasher.Write(lengthPrefixed(namespace))

	for _, key := range keys {
		_, _ = hasher.Write(lengthPrefixed(key))
	}

	return hasher.Sum(nil)
}

// lengthPrefixed encodes field as a uvarint byte length followed by the field
// bytes: the unambiguous wire form of one field on the NUL-containing path.
func lengthPrefixed(field string) []byte {
	//art-dupl:accept ADR-0152 v5 copy-forward twin of the v4 train; removed with v4 in T26
	prefixed := binary.AppendUvarint(nil, uint64(len(field)))

	return append(prefixed, field...)
}
