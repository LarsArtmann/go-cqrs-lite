package loopback

import (
	"math/rand"
	"reflect"
	"time"

	"github.com/fxamacker/cbor/v2"

	"github.com/larsartmann/go-cqrs-lite/metaengine/irohengine/v4"
)

// opDecMode decodes CBOR maps into map[string]interface{} (matching JSON
// semantics) instead of the default map[interface{}]interface{}.
var opDecMode = func() cbor.DecMode {
	dm, _ := cbor.DecOptions{
		DefaultMapType: reflect.TypeFor[map[string]any](),
	}.DecMode()

	return dm
}()

func (t *LoopbackTransport) acceptLoop() {
	defer t.acceptWG.Done()

	for {
		conn, err := t.listener.Accept()
		if err != nil {
			return // listener closed
		}

		t.mu.Lock()
		if t.closed {
			t.mu.Unlock()

			_ = conn.Close()

			return
		}

		pc := &peerConn{conn: conn} //nolint:exhaustruct_v5 // a zero sync.Mutex is ready to use
		t.conns[conn.RemoteAddr().String()] = pc
		t.mu.Unlock()

		go t.handleConnection(pc)
	}
}

func (t *LoopbackTransport) handleConnection(pc *peerConn) {
	for {
		data, err := readFrame(pc.conn)
		if err != nil {
			return // connection closed or error
		}

		var op irohengine.WriteOp
		if err := opDecMode.Unmarshal(data, &op); err != nil {
			continue
		}

		if !t.markSeen(op.ID) {
			continue
		}

		if !op.PublishedAt.IsZero() {
			t.recordLatency(time.Since(op.PublishedAt))
		}

		if t.maxDelay > 0 {
			time.Sleep(
				time.Duration(rand.Int63n(t.maxDelay.Nanoseconds())),
			) // #nosec G404 -- synthetic network jitter, not a security value
		}

		t.mu.RLock()
		subs := t.subs
		t.mu.RUnlock()

		for _, s := range subs {
			s(op)
		}
	}
}

func (t *LoopbackTransport) recordLatency(d time.Duration) {
	t.latencyMu.Lock()
	defer t.latencyMu.Unlock()

	t.latencyMs = append(t.latencyMs, d)
	if len(t.latencyMs) > rttWindowSize {
		t.latencyMs = t.latencyMs[len(t.latencyMs)-rttWindowSize:]
	}
}

func (t *LoopbackTransport) markSeen(opID string) bool {
	//art-dupl:accept transport twin — loopback/quic dedup-ring guards are dep-isolated mirrors
	t.dedupMu.Lock()
	defer t.dedupMu.Unlock()

	if t.dedupRing.Has(opID) {
		return false
	}

	t.dedupRing.Add(opID)

	return true
}
