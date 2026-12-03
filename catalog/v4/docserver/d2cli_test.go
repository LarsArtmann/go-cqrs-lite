package docserver

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func writeFakeD2(t *testing.T, script string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "d2")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatalf("write fake d2: %v", err)
	}

	return path
}

func TestD2CLI_RendersSVG(t *testing.T) {
	binary := writeFakeD2(t, `printf '<svg>'
cat
printf '</svg>'
`)

	svg, err := D2CLI(WithD2Binary(binary))("a -> b")
	if err != nil {
		t.Fatalf("D2CLI: %v", err)
	}

	if want := "<svg>a -> b</svg>"; svg != want {
		t.Errorf("svg = %q, want %q", svg, want)
	}
}

func TestD2CLI_MemoizesLastDiagram(t *testing.T) {
	counter := filepath.Join(t.TempDir(), "calls")
	binary := writeFakeD2(t, `echo x >> "`+counter+`"
printf '<svg/)'
`)

	hook := D2CLI(WithD2Binary(binary))

	for range 3 {
		if _, err := hook("a -> b"); err != nil {
			t.Fatalf("D2CLI: %v", err)
		}
	}

	if _, err := hook("b -> c"); err != nil {
		t.Fatalf("D2CLI second diagram: %v", err)
	}

	calls, err := os.ReadFile(counter)
	if err != nil {
		t.Fatalf("read counter: %v", err)
	}

	if got := strings.Count(string(calls), "x"); got != 2 {
		t.Errorf("d2 invoked %d times, want 2 (one per distinct diagram)", got)
	}
}

func TestD2CLI_FailedRenderErrors(t *testing.T) {
	binary := writeFakeD2(t, `echo "boom: bad syntax" >&2
exit 1
`)

	_, err := D2CLI(WithD2Binary(binary))("a ->")
	if err == nil {
		t.Fatal("expected an error from a failing d2")
	}

	for _, want := range []string{"d2 render failed", "boom: bad syntax"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}

func TestD2CLI_RetriesWithELKWhenDefaultLayoutRejectsDiagram(t *testing.T) {
	binary := writeFakeD2(t, `for arg in "$@"; do
	if [ "$arg" = "elk" ]; then
		printf '<svg>elk</svg>'
		exit 0
	fi
done
echo "goes from a container to a descendant" >&2
exit 1
`)

	svg, err := D2CLI(WithD2Binary(binary))("a.b -> a.b.c")
	if err != nil {
		t.Fatalf("D2CLI: %v", err)
	}

	if want := "<svg>elk</svg>"; svg != want {
		t.Errorf("svg = %q, want %q", svg, want)
	}
}

func TestD2CLI_FailedRenderNamesLastLayoutAndNoRetryAfterTimeout(t *testing.T) {
	binary := writeFakeD2(t, `echo "boom" >&2
exit 1
`)

	_, err := D2CLI(WithD2Binary(binary))("a ->")
	if err == nil || !strings.Contains(err.Error(), "layout elk") {
		t.Errorf("expected the ELK retry to be named in the error, got %v", err)
	}

	slow := writeFakeD2(t, `sleep 30
`)
	started := time.Now()

	_, err = D2CLI(WithD2Binary(slow), WithD2Timeout(200*time.Millisecond))("a -> b")
	if err == nil {
		t.Fatal("expected a timeout error")
	}

	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Errorf("a timed-out render must not be retried; took %s", elapsed)
	}
}

func TestD2CLI_EmptyOutputErrors(t *testing.T) {
	binary := writeFakeD2(t, `exit 0
`)

	_, err := D2CLI(WithD2Binary(binary))("a -> b")
	if err == nil || !strings.Contains(err.Error(), "no SVG on stdout") {
		t.Fatalf("expected a no-SVG error, got %v", err)
	}
}

func TestD2CLI_TimeoutErrors(t *testing.T) {
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("no /bin/sh to run the fake d2 binary")
	}

	binary := writeFakeD2(t, `sleep 30
`)

	start := time.Now()
	_, err := D2CLI(WithD2Binary(binary), WithD2Timeout(200*time.Millisecond))("a -> b")
	if err == nil {
		t.Fatal("expected a timeout error")
	}

	if !strings.Contains(err.Error(), "d2 render failed") {
		t.Errorf("error %q lacks the render-failed prefix", err)
	}

	if time.Since(start) > 10*time.Second {
		t.Errorf("timeout did not bound the invocation: %s", time.Since(start))
	}
}

func TestD2CLIOption_OptionsConfigureTheHook(t *testing.T) {
	var _ D2CLIOption = WithD2Binary("d2")
	var _ D2CLIOption = WithD2Timeout(time.Second)

	binary := writeFakeD2(t, `printf '<svg/)'
`)

	svg, err := D2CLI(WithD2Binary(binary), WithD2Timeout(time.Minute))("a -> b")
	if err != nil || svg != "<svg/)" {
		t.Errorf("D2CLI() = %q, %v; want the option-configured hook to render", svg, err)
	}
}

func TestD2CLI_ResolvesDefaultBinaryFromPATH(t *testing.T) {
	dir := t.TempDir()
	real := writeFakeD2(t, `printf '<svg id="from-path"/)'
`)
	linked := filepath.Join(dir, "d2")
	if err := os.Symlink(real, linked); err != nil {
		t.Skipf("cannot symlink on this filesystem: %v", err)
	}

	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	svg, err := D2CLI()("a -> b")
	if err != nil {
		t.Fatalf("D2CLI: %v", err)
	}

	if !strings.Contains(svg, `id="from-path"`) {
		t.Errorf("svg = %q, want the d2 resolved through PATH", svg)
	}
}

func TestD2CLI_MissingBinaryErrors(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	_, err := D2CLI()("a -> b")
	if err == nil || !strings.Contains(err.Error(), "d2 binary not found in PATH") {
		t.Fatalf("expected a not-found error, got %v", err)
	}

	if _, err := D2CLI(WithD2Binary(filepath.Join(t.TempDir(), "missing-d2")))("a -> b"); err == nil {
		t.Fatal("expected an error for an explicit path that does not exist")
	}
}

func TestD2CLI_RealBinaryWhenInstalled(t *testing.T) {
	svg, err := D2CLI()("x -> y")
	if err != nil {
		t.Skipf("d2 not in PATH (%v); covered by the fake-binary tests", strconv.Quote(err.Error()))
	}

	if !strings.Contains(svg, "<svg") {
		t.Errorf("svg = %q, want an SVG document", svg)
	}
}
