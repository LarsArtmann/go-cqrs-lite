//go:build !unix

package benchkit

// usageSnapshot reports an unavailable snapshot on non-Unix platforms
// (Windows, js/wasm), where syscall.Getrusage does not exist. Every field
// stays zero and ok stays false, so the derived usage fields stay zero too.
func usageSnapshot() rusageSnapshot { return rusageSnapshot{} }
