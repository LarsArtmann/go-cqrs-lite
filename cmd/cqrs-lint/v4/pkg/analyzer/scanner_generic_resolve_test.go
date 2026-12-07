package analyzer

import (
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

const genericResolveDomainSrc = `package domain

type State struct{}

type CmdPing struct {
	*BasicCommand
}

type CmdPong struct {
	*BasicCommand
}

type CmdOrphan struct {
	*BasicCommand
}
`

const genericResolveRegisterHelperSrc = `package app

import (
	"example.com/domain"
	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

func register[C command.Command](sys *system.System, typ command.Type) {
	_ = system.RegisterCommand[C, domain.State](sys, typ, execute[C])
}

func execute[C command.Command](sys *system.System, cmd C) error {
	return nil
}
`

func scanWithoutGenericResolve(t *testing.T, sources map[string]string) *AnalysisContext {
	t.Helper()

	fset := token.NewFileSet()
	ctx := &AnalysisContext{
		Fset:     fset,
		Registry: NewCQRSRegistry(),
	}

	for _, filename := range slices.Sorted(maps.Keys(sources)) {
		file, err := parser.ParseFile(fset, filename, sources[filename], parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", filename, err)
		}

		gf := &GoFile{
			Path: filename,
			AST:  file,
			Pkg: &packages.Package{
				PkgPath:   "example.com/" + path.Dir(filename),
				TypesInfo: &types.Info{},
			},
			IsTest: strings.HasSuffix(filename, "_test.go"),
		}

		ctx.GoFiles = append(ctx.GoFiles, gf)
		if !gf.IsTest {
			scanFile(ctx, gf)
		}
	}

	return ctx
}

// TestResolveGenericTypeParamRegistrations_MarksConcreteCallSiteTypes pins
// that a concrete command type handed to a generic registration helper at a
// call site becomes registered only once the resolve pass has run.
func TestResolveGenericTypeParamRegistrations_MarksConcreteCallSiteTypes(t *testing.T) {
	t.Parallel()

	ctx := scanWithoutGenericResolve(t, map[string]string{
		"domain/domain.go": genericResolveDomainSrc,
		"app/register.go":  genericResolveRegisterHelperSrc,
		"app/wire.go": `package app

import (
	"example.com/domain"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

func wire(sys *system.System) {
	register[domain.CmdPing](sys, "ping")
	register[*domain.CmdPong](sys, "pong")
}
`,
	})

	if index, ok := ctx.Registry.pendingGenericTypeParamRegs["register"]; !ok || index != 0 {
		t.Fatalf("helper register must be pending at type parameter index 0 before the resolve pass; pending=%v",
			ctx.Registry.pendingGenericTypeParamRegs)
	}

	if len(ctx.Registry.CommandTypesRegistered) != 0 {
		t.Fatalf("scanning alone must not mark any command type; registered=%v",
			ctx.Registry.CommandTypesRegistered)
	}

	ResolveGenericTypeParamRegistrations(ctx)

	for _, name := range []string{"CmdPing", "CmdPong"} {
		if !ctx.Registry.IsCommandRegistered(name) {
			t.Errorf("%s is received by the helper at a call site and must be registered; registered=%v",
				name, ctx.Registry.CommandTypesRegistered)
		}
	}

	for _, name := range []string{"C", "CmdOrphan"} {
		if ctx.Registry.IsCommandRegistered(name) {
			t.Errorf("%s is never received by the helper at a call site and must not be registered", name)
		}
	}
}

// TestResolveGenericTypeParamRegistrations_FollowsChainedTypeParameter pins
// that a call site passing the type parameter of a second generic function
// chains resolution to that function's own call sites.
func TestResolveGenericTypeParamRegistrations_FollowsChainedTypeParameter(t *testing.T) {
	t.Parallel()

	ctx := scanWithoutGenericResolve(t, map[string]string{
		"domain/domain.go": genericResolveDomainSrc,
		"app/register.go":  genericResolveRegisterHelperSrc,
		"app/wire.go": `package app

import (
	"example.com/domain"
	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

func registerAll[C command.Command](sys *system.System, typ command.Type) {
	register[C](sys, typ)
}

func wire(sys *system.System) {
	registerAll[domain.CmdPing](sys, "ping")
}
`,
	})

	if len(ctx.Registry.pendingGenericTypeParamRegs) != 1 {
		t.Fatalf("only the helper itself may be pending before the resolve pass; pending=%v",
			ctx.Registry.pendingGenericTypeParamRegs)
	}

	if len(ctx.Registry.CommandTypesRegistered) != 0 {
		t.Fatalf("scanning alone must not mark any command type; registered=%v",
			ctx.Registry.CommandTypesRegistered)
	}

	ResolveGenericTypeParamRegistrations(ctx)

	if !ctx.Registry.IsCommandRegistered("CmdPing") {
		t.Errorf("CmdPing is received by the chained helper at a call site and must be registered; registered=%v",
			ctx.Registry.CommandTypesRegistered)
	}

	if ctx.Registry.IsCommandRegistered("C") {
		t.Errorf("a type parameter name is not a concrete command type and must not be registered")
	}
}

// TestResolveGenericTypeParamRegistrations_WithoutPendingHelpersIsNoOp pins
// that resolving a context with no pending generic registration leaves the
// registry unchanged.
func TestResolveGenericTypeParamRegistrations_WithoutPendingHelpersIsNoOp(t *testing.T) {
	t.Parallel()

	ctx := BuildContextFromSource(t, map[string]string{
		"domain/domain.go": genericResolveDomainSrc,
		"app/wire.go": `package app

import (
	"example.com/domain"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

func wire(sys *system.System) {
	_ = system.RegisterCommand[domain.CmdPing, domain.State](sys, "ping", executePing)
}

func executePing(sys *system.System, cmd domain.CmdPing) error {
	return nil
}
`,
	})

	if len(ctx.Registry.pendingGenericTypeParamRegs) != 0 {
		t.Fatalf("a non-generic registration must leave nothing pending; pending=%v",
			ctx.Registry.pendingGenericTypeParamRegs)
	}

	if !ctx.Registry.IsCommandRegistered("CmdPing") {
		t.Fatalf("the direct registration must already be recorded by scanning; registered=%v",
			ctx.Registry.CommandTypesRegistered)
	}

	before := maps.Clone(ctx.Registry.CommandTypesRegistered)

	ResolveGenericTypeParamRegistrations(ctx)

	if !maps.Equal(before, ctx.Registry.CommandTypesRegistered) {
		t.Errorf("the registry must stay unchanged without pending generic registrations; before=%v after=%v",
			before, ctx.Registry.CommandTypesRegistered)
	}
}

// TestZZProbe is a temporary probe.
func TestZZProbe(t *testing.T) {
	t.Parallel()

	ctx := scanWithoutGenericResolve(t, map[string]string{
		"domain/domain.go": genericResolveDomainSrc,
		"app/register.go": `package app

import (
	"example.com/domain"
	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

type registry[T command.Command] struct {
	sys *system.System
}

func (r registry[T]) register(typ command.Type) {
	_ = system.RegisterCommand[T, domain.State](r.sys, typ, execute[T])
}

func execute[C command.Command](sys *system.System, cmd C) error {
	return nil
}
`,
		"app/wire.go": `package app

import (
	"example.com/domain"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

func wire(sys *system.System) {
	registry[domain.CmdPing]{sys: sys}.register("ping")
}
`,
	})

	t.Logf("PROBE after scan: registered=%v pending=%v", ctx.Registry.CommandTypesRegistered, ctx.Registry.pendingGenericTypeParamRegs)

	ResolveGenericTypeParamRegistrations(ctx)

	t.Logf("PROBE after resolve: registered=%v pending=%v", ctx.Registry.CommandTypesRegistered, ctx.Registry.pendingGenericTypeParamRegs)
}
