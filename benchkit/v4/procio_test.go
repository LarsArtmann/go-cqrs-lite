package benchkit

import (
	"path/filepath"
	"testing"
)

func TestParseProcIO(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantCalls uint64
		wantBytes uint64
		wantOK    bool
	}{
		{
			name:      "real file shape",
			body:      "rchar: 8456\nwchar: 4096\nsyscr: 31\nsyscw: 7\nread_bytes: 0\nwrite_bytes: 8192\ncancelled_write_bytes: 0\n",
			wantCalls: 7,
			wantBytes: 8192,
			wantOK:    true,
		},
		{
			name:      "lines in another order",
			body:      "write_bytes: 8192\nsyscw: 7\n",
			wantCalls: 7,
			wantBytes: 8192,
			wantOK:    true,
		},
		{
			name:   "write_bytes missing",
			body:   "syscw: 7\nrchar: 8456\n",
			wantOK: false,
		},
		{
			name:   "syscw missing",
			body:   "write_bytes: 8192\nwchar: 4096\n",
			wantOK: false,
		},
		{
			name:   "empty body",
			body:   "",
			wantOK: false,
		},
		{
			name:      "non-numeric future line ignored",
			body:      "syscw: 7\nfuture_counter: n/a\nwrite_bytes: 8192\n",
			wantCalls: 7,
			wantBytes: 8192,
			wantOK:    true,
		},
		{
			name:   "write_bytes not numeric",
			body:   "syscw: 7\nwrite_bytes: abc\n",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseProcIO(tt.body)
			if ok != tt.wantOK {
				t.Fatalf("parseProcIO ok = %v, want %v", ok, tt.wantOK)
			}

			if got.writeSyscalls != tt.wantCalls {
				t.Errorf("writeSyscalls = %d, want %d", got.writeSyscalls, tt.wantCalls)
			}

			if got.writeBytes != tt.wantBytes {
				t.Errorf("writeBytes = %d, want %d", got.writeBytes, tt.wantBytes)
			}
		})
	}
}

func TestReadProcIOFrom_MissingFileIsUnavailable(t *testing.T) {
	got, ok := readProcIOFrom(filepath.Join(t.TempDir(), "does-not-exist"))
	if ok {
		t.Fatal("readProcIOFrom ok = true for a missing file, want false")
	}

	if got != (procIO{}) {
		t.Errorf("readProcIOFrom = %+v for a missing file, want the zero procIO", got)
	}
}
