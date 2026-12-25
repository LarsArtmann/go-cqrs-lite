package architecture

import (
	"go/ast"
	"go/token"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// e026WorstCasePath counts the dispatch sites of one write path along ONE
// execution path: the path through its body that dispatches the most. The
// count follows control flow instead of summing call sites, because three
// shapes that dispatch once per request must stay silent:
//
//   - sibling branches: an export handler whose switch over the export type
//     picks one of three helpers, each reaching one dispatch, runs ONE
//     branch per request, so its three call sites are not a process;
//   - a batch loop: an ingest handler whose range over the rows dispatches
//     one command per item repeats that command; it does not chain commands
//     that depend on each other, so it is a batch, not a process;
//   - a branch that ends the function: a create handler that dispatches the
//     keyed create and returns when the request carries a key, and
//     dispatches the plain create only otherwise, runs one of the two, so
//     the statement after the if is not on the path through its branch.
//
// A statement list is one path per way out of it (see e026Paths): the paths
// that end the function inside the list are complete on their own, and the
// path that runs past the end of the list goes on through the statements
// after it. An if chooses between its then-branch and its else-chain; a
// switch, a type switch and a select run one case or comm body; a for or a
// range statement counts one iteration of its body. A function literal's
// body contributes its own count, since it is called somewhere on the path.
// A call counts when it is one of the write path's dispatch sites: same
// position and same callee name as a site (see e026SiteKey).
func e026WorstCasePath(path lintutil.WritePath) e026PathTally {
	counter := &e026PathCounter{sites: make(map[e026SiteKey]lintutil.DispatchSite, len(path.Dispatches))}

	for _, site := range path.Dispatches {
		counter.sites[e026SiteKey{pos: site.Pos, callee: site.Callee}] = site
	}

	if path.Body == nil {
		return e026PathTally{}
	}

	return counter.stmts(path.Body.List).worst()
}

// e026SiteKey identifies the call of one dispatch site inside the write
// path's body. The position alone does not: a call starts where its callee
// starts, and the callee of a method call starts where its receiver does, so
// every call of an accessor chain shares one position
// (s.store.System(), s.store.System().CommandDispatcher() and
// s.store.System().CommandDispatcher().Dispatch(ctx, cmd) all start at s).
// The callee name tells the dispatch of such a chain from its accessors.
type e026SiteKey struct {
	pos    token.Pos
	callee string
}

// e026PathTally is what one stretch of a write path contributes to the
// counted path: its dispatch sites, how many of them sit inside a loop, and
// the first of them (token.NoPos when there is none).
type e026PathTally struct {
	count  int
	inLoop int
	first  token.Pos
}

// e026PathCounter walks the statements of a write path's body and measures
// the dispatch sites along the way. It keeps no running count: every
// statement list is measured from zero, and the construct around the list
// places the result on its own paths.
type e026PathCounter struct {
	sites map[e026SiteKey]lintutil.DispatchSite
}

// stmts measures a statement list from zero: its statements run in order on
// the path that reaches them, up to the one that ends that path.
func (c *e026PathCounter) stmts(list []ast.Stmt) e026Paths {
	paths := e026Paths{open: true}

	for _, s := range list {
		if !paths.open {
			break
		}

		paths.then(c.stmt(s))
	}

	return paths
}

// stmt measures one statement, by its control flow; a statement that holds
// no other statement is read as one expression.
func (c *e026PathCounter) stmt(s ast.Stmt) e026Paths {
	switch typed := s.(type) {
	case nil, *ast.EmptyStmt:
		return e026Paths{open: true}
	case *ast.BranchStmt:
		return c.branchStmt(typed)
	case *ast.BlockStmt:
		return c.stmts(typed.List)
	case *ast.LabeledStmt:
		return c.labeledStmt(typed)
	case *ast.IfStmt:
		return c.ifStmt(typed)
	case *ast.SwitchStmt:
		return c.switchStmt(typed, "")
	case *ast.TypeSwitchStmt:
		return c.typeSwitchStmt(typed, "")
	case *ast.SelectStmt:
		return c.selectStmt(typed, "")
	case *ast.ForStmt:
		return c.forStmt(typed, "")
	case *ast.RangeStmt:
		return c.rangeStmt(typed, "")
	case *ast.ReturnStmt:
		return e026Paths{done: c.exprs(typed)}
	case *ast.ExprStmt:
		return c.exprStmt(typed)
	default:
		return c.through(s)
	}
}

// branchStmt measures a jump: a break, a continue and a fallthrough leave
// the list with what ran before them, and the loop, switch or select around
// the list decides where the path goes on. A goto is read as going on past
// itself: where it jumps to is not followed.
func (c *e026PathCounter) branchStmt(s *ast.BranchStmt) e026Paths {
	if s.Tok != token.BREAK && s.Tok != token.CONTINUE && s.Tok != token.FALLTHROUGH {
		return e026Paths{open: true}
	}

	label := ""
	if s.Label != nil {
		label = s.Label.Name
	}

	return e026Paths{exits: []e026Exit{{kind: s.Tok, label: label}}}
}

// labeledStmt measures a labeled statement: its label is where a labeled
// break or continue goes when it names a loop, a switch or a select.
func (c *e026PathCounter) labeledStmt(s *ast.LabeledStmt) e026Paths {
	switch inner := s.Stmt.(type) {
	case *ast.ForStmt:
		return c.forStmt(inner, s.Label.Name)
	case *ast.RangeStmt:
		return c.rangeStmt(inner, s.Label.Name)
	case *ast.SwitchStmt:
		return c.switchStmt(inner, s.Label.Name)
	case *ast.TypeSwitchStmt:
		return c.typeSwitchStmt(inner, s.Label.Name)
	case *ast.SelectStmt:
		return c.selectStmt(inner, s.Label.Name)
	}

	return c.stmt(s.Stmt)
}

// exprStmt measures an expression statement: a panic ends the path like a
// return does, anything else runs and goes on.
func (c *e026PathCounter) exprStmt(s *ast.ExprStmt) e026Paths {
	if call, ok := s.X.(*ast.CallExpr); ok && e026CalleeName(call) == "panic" {
		return e026Paths{done: c.exprs(s)}
	}

	return c.through(s)
}

// through returns the path that runs n (an expression, or a statement that
// holds no other statement) and goes on past it.
func (c *e026PathCounter) through(n ast.Node) e026Paths {
	return e026Paths{fall: c.exprs(n), open: true}
}

// ifStmt measures an if: its init statement and condition run on every
// path, then the then-branch and the else-chain (an else-if chain is one
// branch) are alternatives from there. Without an else, the path that
// skips the branch goes on unchanged.
func (c *e026PathCounter) ifStmt(s *ast.IfStmt) e026Paths {
	paths := c.through(s.Init)
	paths.fall = e026Add(paths.fall, c.exprs(s.Cond))

	paths.or(c.stmt(s.Body).after(paths.fall))
	paths.or(c.stmt(s.Else).after(paths.fall))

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
			branch = branch.after(carry)
		}

		carry, carrying = branch.takeFallthrough()
		branches = append(branches, branch.after(prefix))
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

// forStmt counts one iteration: the init statement and the condition run on
// every path, the body runs once, and the post statement ends the iteration.
func (c *e026PathCounter) forStmt(s *ast.ForStmt, label string) e026Paths {
	paths := c.through(s.Init)
	paths.fall = e026Add(paths.fall, c.exprs(s.Cond))

	return e026Iteration(c.stmts(s.Body.List), c.exprs(s.Post), label).after(paths.fall)
}

// rangeStmt counts one iteration of the range body; the key, the value and
// the ranged expression are expressions like any other.
func (c *e026PathCounter) rangeStmt(s *ast.RangeStmt, label string) e026Paths {
	prefix := e026Add(e026Add(c.exprs(s.Key), c.exprs(s.Value)), c.exprs(s.X))

	return e026Iteration(c.stmts(s.Body.List), e026PathTally{}, label).after(prefix)
}

// exprs returns what the dispatch calls of an expression, or of a statement
// that holds no other statement, contribute. A function literal's body is
// walked as well: it is called somewhere on the path. Its returns and jumps
// end the literal, not the path, so only its count is taken.
func (c *e026PathCounter) exprs(n ast.Node) e026PathTally {
	tally := e026PathTally{}
	if n == nil {
		return tally
	}

	ast.Inspect(n, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.CallExpr:
			c.call(&tally, typed)
		case *ast.FuncLit:
			tally = e026Add(tally, c.stmts(typed.Body.List).worst())

			return false
		}

		return true
	})

	return tally
}

// call counts call when it is one of the write path's dispatch sites: at
// the position of a site, and named like it (see e026SiteKey).
func (c *e026PathCounter) call(tally *e026PathTally, call *ast.CallExpr) {
	site, ok := c.sites[e026SiteKey{pos: call.Pos(), callee: e026CalleeName(call)}]
	if !ok {
		return
	}

	tally.count++

	if site.InLoop {
		tally.inLoop++
	}

	if tally.first == token.NoPos {
		tally.first = site.Pos
	}
}

// e026CalleeName returns the name of the function a call invokes, the way
// the write path's dispatch sites name theirs (DispatchSite.Callee): the
// identifier, the selector's name, behind the parentheses and the type
// arguments of a generic instantiation.
func e026CalleeName(call *ast.CallExpr) string {
	target := call.Fun

	for {
		switch typed := target.(type) {
		case *ast.ParenExpr:
			target = typed.X
		case *ast.IndexExpr:
			target = typed.X
		case *ast.IndexListExpr:
			target = typed.X
		case *ast.Ident:
			return typed.Name
		case *ast.SelectorExpr:
			return typed.Sel.Name
		default:
			return ""
		}
	}
}
