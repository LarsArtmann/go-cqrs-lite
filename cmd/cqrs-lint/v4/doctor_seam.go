package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"io"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// dispatchSeamFacts is what the doctor reports about a declared dispatch
// seam (rules.dispatch-seam): the seam, the dispatch sites of the
// write-path resolver that go through it and those that bypass it, and how
// often the seam is called at all.
type dispatchSeamFacts struct {
	Declared  string                  // the raw config value
	Seam      analyzer.DispatchSeam   // the parsed value (zero when invalid)
	Invalid   bool                    // the value does not parse
	Through   int                     // dispatch sites whose call is the seam
	Bypass    int                     // every other dispatch site
	CallSites int                     // calls resolving to the seam, anywhere
}

// collectDispatchSeamFacts computes the seam facts of the run over the
// analyzed non-test files. nil when no seam is declared, so every output
// stays exactly as without the key.
func collectDispatchSeamFacts(cfg *AppConfig, actx *analyzer.AnalysisContext) *dispatchSeamFacts {
	if cfg == nil || strings.TrimSpace(cfg.Rules.DispatchSeam) == "" {
		return nil
	}

	facts := &dispatchSeamFacts{Declared: strings.TrimSpace(cfg.Rules.DispatchSeam)}

	seam, ok := cfg.Rules.DeclaredSeam()
	if !ok {
		facts.Invalid = true

		return facts
	}

	facts.Seam = seam
	facts.count(actx)

	return facts
}

// count walks the analyzed non-test files: every call resolving to the seam
// is a call site, and every dispatch site the write-path resolver reports
// goes either through the seam or around it.
func (f *dispatchSeamFacts) count(actx *analyzer.AnalysisContext) {
	if actx == nil {
		return
	}

	seamBody := declarationBody(analyzer.FindSeamDeclaration(actx, f.Seam))

	for _, gf := range actx.GoFiles {
		if gf.IsTest {
			continue
		}

		calls := seamCalls(gf, f.Seam)
		f.CallSites += len(calls)
		f.countDispatchSites(actx, gf, calls, seamBody)
	}
}

// countDispatchSites classifies the dispatch sites of gf: through the seam
// when the site's call resolves to it, around it otherwise. A dispatch
// inside the seam's own declaration is the seam at work and counts neither
// way.
func (f *dispatchSeamFacts) countDispatchSites(
	actx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	calls []*ast.CallExpr,
	seamBody *ast.BlockStmt,
) {
	through := make(map[token.Pos]bool, len(calls))
	for _, call := range calls {
		through[call.Pos()] = true
	}

	for _, path := range lintutil.AnalyzeWritePaths(actx, gf) {
		for _, site := range path.Dispatches {
			if insideBody(seamBody, site.Pos) {
				continue
			}

			if through[site.Pos] {
				f.Through++
			} else {
				f.Bypass++
			}
		}
	}
}

// seamCalls returns, in source order, the calls of gf that resolve to seam.
func seamCalls(gf *analyzer.GoFile, seam analyzer.DispatchSeam) []*ast.CallExpr {
	var calls []*ast.CallExpr

	ast.Inspect(gf.AST, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && analyzer.CallTargetsSeam(gf, call, seam) {
			calls = append(calls, call)
		}

		return true
	})

	return calls
}

// declarationBody returns the body of a function declaration, nil included.
func declarationBody(fn *ast.FuncDecl) *ast.BlockStmt {
	if fn == nil {
		return nil
	}

	return fn.Body
}

// insideBody reports whether pos lies within body (false for a nil body).
func insideBody(body *ast.BlockStmt, pos token.Pos) bool {
	return body != nil && body.Pos() <= pos && pos <= body.End()
}

// renderDoctorDispatchSeam prints the declared dispatch seam with the
// dispatch sites through it and around it, and warns when nothing calls
// the seam. Without the key it prints nothing.
func renderDoctorDispatchSeam(w io.Writer, cfg *AppConfig, actx *analyzer.AnalysisContext) {
	facts := collectDispatchSeamFacts(cfg, actx)
	if facts == nil {
		return
	}

	_, _ = fmt.Fprintln(w, "DISPATCH SEAM")
	_, _ = fmt.Fprintln(w, "─────────────")
	_, _ = fmt.Fprintf(w, "  Declared:        %s\n", facts.Declared)

	if facts.Invalid {
		_, _ = fmt.Fprintf(w, "  Status:          INVALID (want %q or %q); B032 reports every command.New\n",
			analyzer.DispatchSeamFunctionForm, analyzer.DispatchSeamMethodForm)
		_, _ = fmt.Fprintln(w)
		_, _ = fmt.Fprintln(w)

		return
	}

	_, _ = fmt.Fprintf(w, "  Dispatch sites:  %d through the seam, %d bypass it\n", facts.Through, facts.Bypass)

	if facts.CallSites == 0 {
		_, _ = fmt.Fprintf(w, "  WARNING: the declared dispatch seam %s is never called here: check the name\n",
			facts.Declared)
	}

	_, _ = fmt.Fprintln(w)
	_, _ = fmt.Fprintln(w)
}

// dispatchSeamJSON is the machine-readable dispatch-seam fact of the
// doctor report; omitted entirely without a declared seam.
type dispatchSeamJSON struct {
	Declared    string `json:"declared"`
	Invalid     bool   `json:"invalid,omitempty"`
	Through     int    `json:"through"`
	Bypass      int    `json:"bypass"`
	NeverCalled bool   `json:"neverCalled,omitempty"`
}

// seamFactJSON shapes the facts for the doctor report (nil stays nil).
func seamFactJSON(facts *dispatchSeamFacts) *dispatchSeamJSON {
	if facts == nil {
		return nil
	}

	return &dispatchSeamJSON{
		Declared:    facts.Declared,
		Invalid:     facts.Invalid,
		Through:     facts.Through,
		Bypass:      facts.Bypass,
		NeverCalled: !facts.Invalid && facts.CallSites == 0,
	}
}
