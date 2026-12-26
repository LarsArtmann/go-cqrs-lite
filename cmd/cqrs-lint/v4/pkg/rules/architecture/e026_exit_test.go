package architecture_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// A branch that ends the handler takes the statements after it off its path:
// these tests run the fixtures of e026_exit_fixture_test.go, the shapes a
// consumer application showed as false positives (an idempotent create that
// returns, a find-or-create with a reopen leg, a guard helper that answers
// the request) and the shapes next to them that must keep reporting.

// A then-branch that dispatches and returns is a path of its own: the
// dispatch after the if is only reached without a key. One per request.
func TestE026_SilentOnIdempotentCreateWithReturn(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"tasks.go": e026IdempotentCreateSrc})

	// Not vacuous: two dispatch sites, outside any loop.
	e026AssertFlatSites(t, ctx, "tasks.go", "taskCreate", 2)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// The find-or-create with a reopen leg: the reopen dispatch returns, so the
// create after the if is not on its path.
func TestE026_SilentOnReopenOrCreateWithReturn(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"reopen.go": e026ReopenOrCreateSrc})
	e026AssertFlatSites(t, ctx, "reopen.go", "reopenOrCreateDeal", 2)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// A helper that answers the request and reports whether it did is the gate
// of the if it is the condition of: its dispatch belongs to the branch it
// picks, so the create behind the guard is not summed with it, plain,
// negated or bound by the init statement. (Not vacuous: the helper's call
// is an indirect dispatch site, and the file's fourth handler, whose
// answered path goes on, reports.)
func TestE026_SilentOnGuardHelperThatAnswersTheRequest(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"company.go": e026GuardHelperSrc})

	for _, fn := range []string{
		"companyCreate", "companyCreateUnlessAnswered", "companyCreateWhenUnhandled", "companyCreateAfterAnswer",
	} {
		sites := e026WritePath(t, ctx, "company.go", fn).Dispatches
		if len(sites) != 2 || sites[0].Direct || sites[0].Callee != "answerArchived" {
			t.Errorf("%s must reach the helper's dispatch through it and dispatch the create itself, got %+v", fn, sites)
		}
	}

	findings := ruletest.RunDetector(t, architecture.NewE026Detector(ctx))
	ruletest.AssertRule(t, findings, "E026", 1)

	for _, guarded := range []string{`"companyCreate"`, `"companyCreateUnlessAnswered"`, `"companyCreateWhenUnhandled"`} {
		for _, f := range findings {
			if strings.Contains(f.Message, "write path "+guarded+" runs") {
				t.Errorf("the guarded handler %s must stay silent: %s", guarded, f.Message)
			}
		}
	}
}

// The gate's dispatch is not dropped: when the answered path goes on, the
// create after the guard follows the helper's dispatch on it, anchored at
// the helper's call.
func TestE026_FiresWhenTheGuardedPathGoesOn(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"company.go": e026GuardHelperSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026GuardHelperSrc, `if a.answerArchived(w, r, r.PathValue("name")) {`)
	e026AssertMessage(t, findings[0], `write path "companyCreateAfterAnswer"`, "(up to 2 dispatches on one request path): ")
}

// Two dispatches in a branch that returns are still a process of two: the
// count is the branch's own, not the branch plus the path after the if.
func TestE026_FiresOnBranchWithTwoDispatchesAndReturn(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"once.go": e026BranchTwoThenReturnSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026BranchTwoThenReturnSrc, `a.dispatch(w, r, CreateDealCmd{Name: "d1"})`)
	e026AssertMessage(t, findings[0], `write path "createAndLinkOnce"`, "(up to 2 dispatches on one request path): ")
}

// Each branch falls through to the row import: two dispatches on either path.
func TestE026_FiresOnIfElsePlusOne(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"rename.go": e026IfElsePlusOneSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026IfElsePlusOneSrc, `a.dispatch(w, r, LinkDealCmd{DealID: "d1", ContactID: contact})`)
	e026AssertMessage(t, findings[0], `write path "renameOrLinkThenImportDeal"`, "(up to 2 dispatches on one request path): ")
}

// A switch whose every case ends the handler takes the dispatch after it off
// every path.
func TestE026_SilentOnSwitchWhereEveryCaseReturns(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"export.go": e026SwitchDefaultReturnSrc})
	e026AssertFlatSites(t, ctx, "export.go", "exportDealsOnce", 4)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// Without a default case the switch is not known to cover every value: the
// dispatch after it still counts with the largest case, as before the fix.
func TestE026_FiresOnSwitchWithoutDefaultAndDispatchAfter(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"export.go": e026SwitchNoDefaultReturnSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertMessage(t, findings[0], `write path "exportDealsOnce"`, "(up to 2 dispatches on one request path): ")
}

// A return inside the loop body ends the request on that iteration: the
// create after the loop is only reached without a row.
func TestE026_SilentOnLoopBodyReturnAndDispatchAfter(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"import.go": e026LoopReturnSrc})

	// Not vacuous: one site inside the loop, one after it.
	sites := e026WritePath(t, ctx, "import.go", "importFirstRow").Dispatches
	if len(sites) != 2 || !sites[0].InLoop || sites[1].InLoop {
		t.Errorf("importFirstRow must have one site inside the loop and one after it, got %+v", sites)
	}

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// A break ends the iteration and goes on past the loop: the counted path is
// one iteration plus the create after it, the loop counted once.
func TestE026_FiresOnLoopBodyBreakAndDispatchAfter(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"import.go": e026LoopBreakSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026LoopBreakSrc, "a.dispatch(w, r, ImportRowCmd{Row: row})")
	e026AssertMessage(t, findings[0], `write path "importOneRow"`, "(up to 2 dispatches on one request path, 1 inside a loop)")
}

// A select is a path per comm body: when every body ends the handler, the
// dispatch after the select is never reached.
func TestE026_SilentOnSelectWhereEveryBodyReturns(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"export.go": e026SelectReturnSrc})
	e026AssertFlatSites(t, ctx, "export.go", "exportFirstReady", 3)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// A panic ends the path like a return does: the dispatch after the if is
// not counted behind the branch.
func TestE026_SilentOnBranchThatPanics(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"panic.go": e026BranchPanicSrc})
	e026AssertFlatSites(t, ctx, "panic.go", "createDealOrPanic", 2)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}
