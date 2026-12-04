package analyzer_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

const genericRegisterDomainSrc = `package domain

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

func TestGenericRegisterHelper_CommandsAtCallSitesAreRegistered(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"domain/domain.go": genericRegisterDomainSrc,
		"app/app.go": `package app

import (
	"context"

	"example.com/domain"
)

func register[C command.Command](sys *system.System, typ command.Type) {
	_ = system.RegisterCommand[C, domain.State](sys, typ, execute[C])
}

func wire(sys *system.System) {
	register[domain.CmdPing](sys, domain.PingType)
	register[domain.CmdPong](sys, domain.PongType)
}
`,
	})

	for _, name := range []string{"CmdPing", "CmdPong"} {
		if !ctx.Registry.IsCommandRegistered(name) {
			t.Errorf("%s not recorded as registered", name)
		}
	}
}

func TestGenericRegisterHelper_NoE005AndTypeParamNameNotRecorded(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"domain/domain.go": genericRegisterDomainSrc,
		"app/app.go": `package app

import (
	"context"

	"example.com/domain"
)

func register[C command.Command](sys *system.System, typ command.Type) {
	_ = system.RegisterCommand[C, domain.State](sys, typ, func(ctx context.Context, cmd C) error {
		return nil
	})
}

func wire(sys *system.System) {
	register[domain.CmdPing](sys, domain.PingType)
	register[*domain.CmdPong](sys, domain.PongType)
}
`,
	})

	if ctx.Registry.IsCommandRegistered("C") {
		t.Error("type parameter name C must never be recorded as a command type")
	}

	findings := ruletest.RunDetector(t, architecture.NewE005Detector(ctx))
	ruletest.AssertRule(t, findings, "E005", 1)

	if ctx.Registry.IsCommandRegistered("CmdOrphan") {
		t.Error("CmdOrphan has no registration and must not be recorded as registered")
	}
}

func TestGenericRegisterHelper_UnregisteredCommandStillReported(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"domain/domain.go": genericRegisterDomainSrc,
		"app/app.go": `package app

import "example.com/domain"

func register[C command.Command](sys *system.System, typ command.Type) {
	_ = system.RegisterCommand[C, domain.State](sys, typ, execute[C])
}

func wire(sys *system.System) {
	register[domain.CmdPing](sys, domain.PingType)
}
`,
	})

	findings := ruletest.RunDetector(t, architecture.NewE005Detector(ctx))
	ruletest.AssertRule(t, findings, "E005", 2)
}

func TestGenericRegisterHelper_UnresolvableCallSiteRecordsNothing(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"domain/domain.go": genericRegisterDomainSrc,
		"app/app.go": `package app

import "example.com/domain"

func register[C command.Command](sys *system.System, typ command.Type) {
	_ = system.RegisterCommand[C, domain.State](sys, typ, execute[C])
}
`,
	})

	for name, registered := range ctx.Registry.CommandTypesRegistered {
		if registered {
			t.Errorf("CommandTypesRegistered[%q] recorded without a resolvable call site", name)
		}
	}
}

func TestGenericRegisterHelper_TypeParamIndexFollowsDeclarationOrder(t *testing.T) {
	t.Parallel()

	for name, helper := range map[string]string{
		"command second": `func register[S any, C command.Command](sys *system.System, typ command.Type) {
	_ = system.RegisterCommand[C, S](sys, typ, execute[C])
}

func wire(sys *system.System) {
	register[domain.State, domain.CmdPing](sys, domain.PingType)
}`,
		"grouped names": `func register[S, C any](sys *system.System, typ command.Type) {
	_ = system.RegisterCommand[C, S](sys, typ, execute[C])
}

func wire(sys *system.System) {
	register[domain.State, domain.CmdPing](sys, domain.PingType)
}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := analyzer.BuildContextFromSource(t, map[string]string{
				"domain/domain.go": genericRegisterDomainSrc,
				"app/app.go": `package app

import "example.com/domain"

` + helper + "\n",
			})

			if !ctx.Registry.IsCommandRegistered("CmdPing") {
				t.Error("CmdPing (type argument at the command index) not recorded as registered")
			}

			if ctx.Registry.IsCommandRegistered("State") {
				t.Error("State (type argument at the state index) wrongly recorded as registered")
			}
		})
	}
}

func TestGenericRegisterHelper_ChainedGenericHelper(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"domain/domain.go": genericRegisterDomainSrc,
		"app/app.go": `package app

import "example.com/domain"

func register[C command.Command](sys *system.System, typ command.Type) {
	_ = system.RegisterCommand[C, domain.State](sys, typ, execute[C])
}

func registerAll[C command.Command](sys *system.System, typ command.Type) {
	register[C](sys, typ)
}

func wire(sys *system.System) {
	registerAll[domain.CmdPing](sys, domain.PingType)
}
`,
	})

	if !ctx.Registry.IsCommandRegistered("CmdPing") {
		t.Error("CmdPing not recorded as registered through the chained generic helper")
	}

	if ctx.Registry.IsCommandRegistered("C") {
		t.Error("type parameter name C must never be recorded as a command type")
	}
}
