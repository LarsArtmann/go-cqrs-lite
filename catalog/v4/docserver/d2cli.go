package docserver

import (
	"bytes"
	"context"
	"os/exec"
	"sync"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

const defaultD2Timeout = 15 * time.Second

var errD2EmptyOutput error = errorfamily.NewRejection(
	"catalog.d2_cli_empty_output",
	"d2 render failed: no SVG on stdout",
)

// D2CLIOption configures the [D2CLI] hook.
type D2CLIOption func(*d2CLIConfig)

type d2CLIConfig struct {
	binary  string
	timeout time.Duration
}

// WithD2Binary pins the d2 executable path. The default resolves `d2`
// through PATH once, at the first render.
func WithD2Binary(path string) D2CLIOption {
	return func(c *d2CLIConfig) {
		c.binary = path
	}
}

// WithD2Timeout bounds one d2 invocation (default 15s). A render that
// exceeds it fails, and the D2 page falls back to the source view.
func WithD2Timeout(d time.Duration) D2CLIOption {
	return func(c *d2CLIConfig) {
		c.timeout = d
	}
}

// D2CLI returns a [Config.D2SVG] hook that renders D2 source to SVG by
// running the `d2` CLI. It is the one-line opt-in for a rendered
// architecture page:
//
//	cfg.D2SVG = docserver.D2CLI()
//
// It uses only os/exec, so the module stays dependency-free; the binary is
// a deployment dependency. A diagram that d2's default layout cannot lay
// out (a connection from a container to a descendant, which nested
// services produce) is retried with the ELK layout. A missing binary or a
// failed render returns an error, which the D2 page turns into the
// source-only view alongside that error. The last rendered diagram is
// memoized, so a stable catalog pays one render.
func D2CLI(opts ...D2CLIOption) func(d2Source string) (string, error) {
	cfg := d2CLIConfig{timeout: defaultD2Timeout} //nolint:exhaustruct_v5 // optional binary

	for _, opt := range opts {
		opt(&cfg)
	}

	hook := &d2CLI{cfg: cfg}

	return hook.render
}

type d2CLI struct {
	cfg      d2CLIConfig
	mu       sync.Mutex
	resolved string
	cached   string
	svg      string
}

func (h *d2CLI) render(d2Source string) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.cached != "" && h.cached == d2Source {
		return h.svg, nil
	}

	if h.cfg.binary == "" && h.resolved == "" {
		resolved, err := exec.LookPath("d2")
		if err != nil {
			return "", errorfamily.WrapInfrastructuref(
				err,
				"catalog.d2_cli_binary_not_found",
				"d2 binary not found in PATH",
			)
		}

		h.resolved = resolved
	}

	binary := h.cfg.binary
	if binary == "" {
		binary = h.resolved
	}

	svg, err := h.run(binary, d2Source)
	if err != nil {
		return "", err
	}

	h.cached, h.svg = d2Source, svg

	return svg, nil
}

// d2LayoutFallbacks are tried in order. d2's default layout (dagre) rejects
// container-to-descendant connections, which catalog exports emit as soon as
// a service is nested; ELK lays those out.
var d2LayoutFallbacks = []string{"", "elk"} //nolint:gochecknoglobals // read-only table

func (h *d2CLI) run(binary, d2Source string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), h.cfg.timeout)
	defer cancel()

	var lastErr error

	for _, layout := range d2LayoutFallbacks {
		svg, err := h.invoke(ctx, binary, layout, d2Source)
		if err == nil {
			return svg, nil
		}

		lastErr = err

		if ctx.Err() != nil {
			break
		}
	}

	return "", lastErr //nolint:wrapcheck // each invoke error is already fully described
}

func (h *d2CLI) invoke(ctx context.Context, binary, layout, d2Source string) (string, error) {
	args := []string{}
	if layout != "" {
		args = append(args, "--layout", layout)
	}

	args = append(args, "-")

	// #nosec G204 -- the binary is operator-chosen (PATH lookup or an explicit path); the diagram goes in over stdin, never into argv
	cmd := exec.CommandContext(ctx, binary, args...)
	// A killed d2 may leave a grandchild holding the pipes open; stop waiting for it.
	cmd.WaitDelay = time.Second
	cmd.Stdin = bytes.NewBufferString(d2Source)

	var svg, stderr bytes.Buffer

	cmd.Stdout = &svg
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if layout != "" {
			err = errorfamily.WrapInfrastructuref(err, "catalog.d2_cli_layout_failed", "(layout %s)", layout)
		}

		return "", errorfamily.WrapInfrastructuref(
			err,
			"catalog.d2_cli_render_failed",
			"d2 render failed (stderr: %q)",
			bytes.TrimSpace(stderr.Bytes()),
		)
	}

	if svg.Len() == 0 {
		return "", errD2EmptyOutput
	}

	return svg.String(), nil
}
