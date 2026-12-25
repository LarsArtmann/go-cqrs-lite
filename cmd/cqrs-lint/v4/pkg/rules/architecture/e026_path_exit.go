package architecture

// The ways a path leaves a statement list. A list is measured as one path
// per way out of it (e026Paths): the construct around the list places each
// of them where it goes on. A switch and a select catch the breaks named
// after them and run one of their bodies; a loop catches its breaks and
// continues and counts one iteration.

import (
	"go/ast"
	"go/token"
	"slices"
)

// e026Paths is what a statement list contributes, measured from zero. The
// paths that end the function inside the list (a return, a panic, or a
// nested construct that always ends it) are complete, so the statements
// after the list never add to them; the rule's count is the largest of them
// and of the path that runs on past the end of the list, when there is one.
type e026Paths struct {
	done  e026PathTally // the largest of the paths that end the function inside the list
	fall  e026PathTally // the path that runs on past the end of the list; zero unless open
	open  bool          // whether a path runs on past the end of the list
	exits []e026Exit    // the paths that jump out of the list, the largest per kind and label
}

// e026Exit is one way a path jumps out of a statement list before its end.
// The construct around the list decides where such a path goes: a loop
// takes the breaks and continues named after it, a switch its breaks and
// its fallthrough; the others go on jumping.
type e026Exit struct {
	kind  token.Token // token.BREAK, token.CONTINUE or token.FALLTHROUGH
	label string      // the label a labeled break or continue names, "" for an unlabeled one
	tally e026PathTally
}

// targets reports whether a jump is the loop's or the switch's own: it is
// unlabeled, or it names label.
func (e e026Exit) targets(label string) bool {
	return e.label == "" || e.label == label
}

// then continues the paths of a list with what its next statement
// contributes: every path of the statement grows by what ran before it, its
// paths that end the function or jump out become the list's, and the list
// runs on past its own end only when the statement's path does.
func (p *e026Paths) then(next e026Paths) {
	p.done = e026Best(p.done, e026Add(p.fall, next.done))

	for _, exit := range next.exits {
		exit.tally = e026Add(p.fall, exit.tally)
		p.jump(exit)
	}

	if next.open {
		p.fall = e026Add(p.fall, next.fall)

		return
	}

	p.open = false
	p.fall = e026PathTally{}
}

// or adds the alternatives of one construct (the branches of an if, the
// cases of a switch), all measured from the same point: the paths that end
// the function are the larger of both, the jumps the larger per kind and
// label, and a path runs on past the construct when either alternative's
// does, with the larger tally.
func (p *e026Paths) or(alt e026Paths) {
	p.done = e026Best(p.done, alt.done)

	for _, exit := range alt.exits {
		p.jump(exit)
	}

	switch {
	case !p.open:
		p.fall, p.open = alt.fall, alt.open
	case alt.open:
		p.fall = e026Best(p.fall, alt.fall)
	}
}

// e026After returns the paths of a list that starts once prefix ran on each
// of its paths.
func e026After(p e026Paths, prefix e026PathTally) e026Paths {
	p.done = e026Add(prefix, p.done)

	if p.open {
		p.fall = e026Add(prefix, p.fall)
	}

	for i := range p.exits {
		p.exits[i].tally = e026Add(prefix, p.exits[i].tally)
	}

	return p
}

// e026Worst returns the largest path of the list: those that end the function
// inside it, and the one that runs on past its end when there is one.
func e026Worst(p e026Paths) e026PathTally {
	if !p.open {
		return p.done
	}

	return e026Best(p.done, p.fall)
}

// past records a path that goes on past the construct around the list.
func (p *e026Paths) past(tally e026PathTally) {
	p.open = true
	p.fall = e026Best(p.fall, tally)
}

// jump records a path that jumps out of the list, keeping the largest tally
// per kind and label.
func (p *e026Paths) jump(exit e026Exit) {
	for i := range p.exits {
		if p.exits[i].kind == exit.kind && p.exits[i].label == exit.label {
			p.exits[i].tally = e026Best(p.exits[i].tally, exit.tally)

			return
		}
	}

	p.exits = append(p.exits, exit)
}

// takeFallthrough removes the path that leaves the list through a
// fallthrough and returns its tally: the next case body goes on from there.
func (p *e026Paths) takeFallthrough() (e026PathTally, bool) {
	for i := range p.exits {
		if p.exits[i].kind != token.FALLTHROUGH {
			continue
		}

		tally := p.exits[i].tally
		p.exits = slices.Delete(p.exits, i, i+1)

		return tally, true
	}

	return e026PathTally{}, false
}

// e026Alternatives measures a construct that runs one of its branches (a
// case body, a comm body) and goes on past itself. A path that ends the
// function inside a branch is complete and never takes the statements after
// the construct along; a branch that runs to its end, or that breaks out of
// the construct, goes on past it. Without a default branch the construct is
// not known to cover every value, so what goes on past it is the largest
// branch, one that ended the function included: the statements after the
// switch are still counted behind it.
func e026Alternatives(branches []e026Paths, label string, hasDefault bool) e026Paths {
	paths := e026Paths{open: !hasDefault}

	for _, branch := range branches {
		paths.done = e026Best(paths.done, branch.done)

		for _, exit := range branch.exits {
			if exit.kind == token.BREAK && exit.targets(label) {
				paths.past(exit.tally)

				continue
			}

			paths.jump(exit)
		}

		switch {
		case !hasDefault:
			paths.past(e026Worst(branch))
		case branch.open:
			paths.past(branch.fall)
		}
	}

	return paths
}

// switchStmt measures an expression switch: the init statement, the tag and
// the case expressions run before a body is chosen, then one case body runs.
func (c *e026PathCounter) switchStmt(s *ast.SwitchStmt, label string) e026Paths {
	paths := c.through(s.Init)
	paths.fall = e026Add(paths.fall, c.exprs(s.Tag))

	return c.switchBody(s.Body, label, paths.fall)
}

// typeSwitchStmt measures a type switch: its init statement and the guarded
// assignment run before a body is chosen, then one case body runs.
func (c *e026PathCounter) typeSwitchStmt(s *ast.TypeSwitchStmt, label string) e026Paths {
	paths := c.through(s.Init)
	paths.fall = e026Add(paths.fall, c.exprs(s.Assign))

	return c.switchBody(s.Body, label, paths.fall)
}

// switchBody measures the case bodies of a switch or a type switch as
// alternatives that start once prefix ran.
func (c *e026PathCounter) switchBody(body *ast.BlockStmt, label string, prefix e026PathTally) e026Paths {
	prefix = e026Add(prefix, c.caseExpressions(body))
	branches, hasDefault := c.caseBodies(body, prefix)

	return e026Alternatives(branches, label, hasDefault)
}

// caseExpressions returns what the case expressions of a switch or a type
// switch contribute: they are evaluated before a body is chosen.
func (c *e026PathCounter) caseExpressions(body *ast.BlockStmt) e026PathTally {
	tally := e026PathTally{}

	for _, s := range body.List {
		clause, ok := s.(*ast.CaseClause)
		if !ok {
			continue
		}

		for _, e := range clause.List {
			tally = e026Add(tally, c.exprs(e))
		}
	}

	return tally
}

// caseBodies measures every case body of a switch or a type switch from
// zero and reports whether one of them is the default. A fallthrough hands
// its path over to the next case body, which is measured behind it.
func (c *e026PathCounter) caseBodies(body *ast.BlockStmt, prefix e026PathTally) ([]e026Paths, bool) {
	branches := make([]e026Paths, 0, len(body.List))
	hasDefault := false

	var carry e026PathTally

	carrying := false

	for _, s := range body.List {
		clause, ok := s.(*ast.CaseClause)
		if !ok {
			continue
		}

		hasDefault = hasDefault || len(clause.List) == 0

		branch := c.stmts(clause.Body)
		if carrying {
			branch = e026After(branch, carry)
		}

		carry, carrying = branch.takeFallthrough()
		branches = append(branches, e026After(branch, prefix))
	}

	return branches, hasDefault
}

// selectStmt measures a select: one comm body runs, with its communication
// statement. A select always runs one of them, so the statements after it
// are reached only through a body that does not end the function.
func (c *e026PathCounter) selectStmt(s *ast.SelectStmt, label string) e026Paths {
	return e026Alternatives(c.commBodies(s.Body), label, true)
}

// commBodies measures each case of a select from zero: its communication
// statement, which runs once the case is chosen, plus its body.
func (c *e026PathCounter) commBodies(body *ast.BlockStmt) []e026Paths {
	branches := make([]e026Paths, 0, len(body.List))

	for _, s := range body.List {
		clause, ok := s.(*ast.CommClause)
		if !ok {
			continue
		}

		branches = append(branches, c.stmts(append([]ast.Stmt{clause.Comm}, clause.Body...)))
	}

	return branches
}

// e026Iteration returns what one iteration of a loop body contributes: a
// path that ends the function inside the body is complete, a break goes on
// past the loop, and the body's end or a continue ends the iteration, which
// goes on past the loop as well once the post statement ran (the loop is
// counted as one iteration). A jump named after another construct is not
// the loop's and goes on jumping.
func e026Iteration(body e026Paths, post e026PathTally, label string) e026Paths {
	paths := e026Paths{done: body.done}

	for _, exit := range body.exits {
		switch {
		case exit.kind == token.BREAK && exit.targets(label):
			paths.past(exit.tally)
		case exit.kind == token.CONTINUE && exit.targets(label):
			paths.past(e026Add(exit.tally, post))
		default:
			paths.jump(exit)
		}
	}

	if body.open {
		paths.past(e026Add(body.fall, post))
	}

	return paths
}

// e026Add grows a by what ran after it on the same path; the first dispatch
// site of b only becomes the path's first one when nothing dispatched
// before it.
func e026Add(a, b e026PathTally) e026PathTally {
	if a.first == token.NoPos {
		a.first = b.first
	}

	a.count += b.count
	a.inLoop += b.inLoop

	return a
}

// e026Best returns the larger of two tallies. Among equals the one whose
// first dispatch site comes first in the source wins, so a tie keeps the
// first branch in source order as the anchor.
func e026Best(a, b e026PathTally) e026PathTally {
	if b.count > a.count {
		return b
	}

	if b.count == a.count && b.first != token.NoPos && b.first < a.first {
		return b
	}

	return a
}
