package docserver

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

func putFakeD2OnPATH(t *testing.T, script string) {
	t.Helper()

	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("no /bin/sh to run the fake d2 binary")
	}

	path := writeFakeD2(t, script)
	dir := t.TempDir()

	if err := os.Rename(path, filepath.Join(dir, "d2")); err != nil {
		t.Fatalf("move fake d2 onto PATH: %v", err)
	}

	t.Setenv("PATH", dir)
}

func TestErrorCodesD2CLI(t *testing.T) {
	tests := []struct {
		name       string
		arrange    func(t *testing.T) func(string) (string, error)
		d2Source   string
		wantCode   string
		wantFamily errorfamily.Family
		wantInner  string
	}{
		{
			name: "empty output is a rejection",
			arrange: func(t *testing.T) func(string) (string, error) {
				putFakeD2OnPATH(t, "exit 0\n")

				return D2CLI()
			},
			d2Source:   "a -> b",
			wantCode:   "catalog.d2_cli_empty_output",
			wantFamily: errorfamily.Rejection,
		},
		{
			name: "missing binary is infrastructure",
			arrange: func(t *testing.T) func(string) (string, error) {
				t.Setenv("PATH", t.TempDir())

				return D2CLI()
			},
			d2Source:   "a -> b",
			wantCode:   "catalog.d2_cli_binary_not_found",
			wantFamily: errorfamily.Infrastructure,
		},
		{
			name: "failing default layout is infrastructure",
			arrange: func(t *testing.T) func(string) (string, error) {
				putFakeD2OnPATH(t, "echo 'bad syntax' >&2\nexit 1\n")

				return D2CLI()
			},
			d2Source:   "a ->",
			wantCode:   "catalog.d2_cli_render_failed",
			wantFamily: errorfamily.Infrastructure,
		},
		{
			name: "failing ELK retry wraps the layout failure",
			arrange: func(t *testing.T) func(string) (string, error) {
				putFakeD2OnPATH(t, "echo 'goes from a container to a descendant' >&2\nexit 1\n")

				return D2CLI()
			},
			d2Source:   "a.b -> a.b.c",
			wantCode:   "catalog.d2_cli_render_failed",
			wantFamily: errorfamily.Infrastructure,
			wantInner:  "catalog.d2_cli_layout_failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hook := tt.arrange(t)

			svg, err := hook(tt.d2Source)
			if err == nil {
				t.Fatalf("D2CLI() = %q, nil; want an error", svg)
			}

			if got := errorfamily.Code(err); got != tt.wantCode {
				t.Errorf("Code(err) = %q, want %q (err: %v)", got, tt.wantCode, err)
			}

			if got := errorfamily.Classify(err); got != tt.wantFamily {
				t.Errorf("Classify(err) = %v, want %v (err: %v)", got, tt.wantFamily, err)
			}

			if svg != "" {
				t.Errorf("D2CLI() returned %q alongside the error; want empty SVG", svg)
			}

			if tt.wantInner != "" {
				assertWrappedCode(t, err, errors.Unwrap(err), tt.wantInner)
			}
		})
	}
}

func assertWrappedCode(t *testing.T, err, inner error, want string) {
	t.Helper()

	if got := errorfamily.Code(inner); got != want {
		t.Errorf("Code(wrapped) = %q, want %q", got, want)
	}

	if got := errorfamily.Classify(inner); got != errorfamily.Infrastructure {
		t.Errorf("Classify(wrapped) = %v, want Infrastructure", got)
	}

	if !errors.Is(err, inner) {
		t.Errorf("the %s error is not reachable through the chain of %v", want, err)
	}
}
