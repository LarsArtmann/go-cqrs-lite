package architecture

import (
	"go/ast"
	"go/token"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// e026WorstCasePath counts the dispatch sites of one write path along ONE
// execution path: the path through its body that dispatches the most. The
// count follows control flow instead of summing call sites, because two
// shapes that dispatch once per request must stay silent:
//
//   - sibling branches: an export handler whose switch over the export type
//     picks one of three helpers, each reaching one dispatch, runs ONE
//     branch per request, so its three call sites are not a process;
//   - a batch loop: an ingest handler whose range over the rows dispatches
//     one command per item repeats that command; it does not chain commands
//     that depend on each other, so it is a batch, not a process.
//
// A statement list sums. An if adds what its init statement and condition
// contain plus the larger of its then-branch and its else-chain; a switch,
// a type switch and a select take the maximum over their case bodies; a for
// or a range statement counts one iteration of its body; and a function
// literal's body contributes its own count, since it is called somewhere on
// the path. A call counts when it is one of the write path's dispatch sites:
// same position and same callee name as a site (see e026SiteKey).
func e026WorstCasePath(path lintutil.WritePath) e026PathTally {
	counter := &e026PathCounter{sites: make(map[e026SiteKey]lintutil.DispatchSite, len(path.Dispatches))}

	for _, site := range path.Dispatches {
		counter.sites[e026SiteKey{pos: site.Pos, callee: site.Callee}] = site
	}

	if path.Body != nil {
		counter.stmts(path.Body.List)
	}

	return counter.tally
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

// e026PathCounter walks the statements of a write path's body and tallies
// the dispatch sites along the way. A sub-counter measures a branch on its
// own, so that the enclosing statement can pick the maximum.
type e026PathCounter struct {
	sites map[e026SiteKey]lintutil.DispatchSite
	tally e026PathTally
}

// stmts adds what each statement of the list contributes, in order.
func (c *e026PathCounter) stmts(list []ast.Stmt) {
	for _, s := range list {
		c.stmt(s)
	}
}

// stmt adds what one statement contributes, by its control flow; a
// statement that holds no other statement is read as one expression.
func (c *e026PathCounter) stmt(s ast.Stmt) {
	switch typed := s.(type) {
	case nil, *ast.EmptyStmt, *ast.BranchStmt:
	case *ast.BlockStmt:
		c.stmts(typed.List)
	case *ast.LabeledStmt:
		c.stmt(typed.Stmt)
	case *ast.IfStmt:
		c.ifStmt(typed)
	case *ast.SwitchStmt:
		c.switchStmt(typed)
	case *ast.TypeSwitchStmt:
		c.typeSwitchStmt(typed)
	case *ast.SelectStmt:
		c.takeMax(c.commBodies(typed.Body)...)
	case *ast.ForStmt:
		c.forStmt(typed)
	case *ast.RangeStmt:
		c.rangeStmt(typed)
	default:
		c.expr(s)
	}
}

// ifStmt adds the init statement and the condition, then the larger of the
// then-branch and the else-chain (an else-if chain is one branch).
func (c *e026PathCounter) ifStmt(s *ast.IfStmt) {
	c.stmt(s.Init)
	c.expr(s.Cond)
	c.takeMax(c.branch(s.Body), c.branch(s.Else))
}

// switchStmt adds the init statement and the tag of an expression switch,
// then the largest case body.
func (c *e026PathCounter) switchStmt(s *ast.SwitchStmt) {
	c.stmt(s.Init)
	c.expr(s.Tag)
	c.takeMax(c.caseBodies(s.Body)...)
}

// typeSwitchStmt adds the init statement and the guarded assignment of a
// type switch, then the largest case body.
func (c *e026PathCounter) typeSwitchStmt(s *ast.TypeSwitchStmt) {
	c.stmt(s.Init)
	c.stmt(s.Assign)
	c.takeMax(c.caseBodies(s.Body)...)
}

// forStmt counts one iteration: the init statement, the condition, the
// body, and the post statement.
func (c *e026PathCounter) forStmt(s *ast.ForStmt) {
	c.stmt(s.Init)
	c.expr(s.Cond)
	c.stmts(s.Body.List)
	c.stmt(s.Post)
}

// rangeStmt counts one iteration of the range body; the key, the value and
// the ranged expression are expressions like any other.
func (c *e026PathCounter) rangeStmt(s *ast.RangeStmt) {
	c.expr(s.Key)
	c.expr(s.Value)
	c.expr(s.X)
	c.stmts(s.Body.List)
}

// caseBodies returns what each case body of a switch or type switch
// contributes on its own. The case expressions are added to the counted
// path first: they are evaluated before a body is chosen.
func (c *e026PathCounter) caseBodies(body *ast.BlockStmt) []e026PathTally {
	tallies := make([]e026PathTally, 0, len(body.List))

	for _, s := range body.List {
		clause, ok := s.(*ast.CaseClause)
		if !ok {
			continue
		}

		for _, e := range clause.List {
			c.expr(e)
		}

		tallies = append(tallies, c.branch(clause.Body...))
	}

	return tallies
}

// commBodies returns what each case of a select contributes on its own: its
// communication statement, which runs once the case is chosen, plus its body.
func (c *e026PathCounter) commBodies(body *ast.BlockStmt) []e026PathTally {
	tallies := make([]e026PathTally, 0, len(body.List))

	for _, s := range body.List {
		clause, ok := s.(*ast.CommClause)
		if !ok {
			continue
		}

		comm := append([]ast.Stmt{clause.Comm}, clause.Body...)
		tallies = append(tallies, c.branch(comm...))
	}

	return tallies
}

// branch measures what one branch contributes on its own: a sub-counter
// walks the statements from zero and its tally is returned instead of being
// added to c. A nil statement is an absent branch.
func (c *e026PathCounter) branch(list ...ast.Stmt) e026PathTally {
	sub := &e026PathCounter{sites: c.sites}
	sub.stmts(list)

	return sub.tally
}

// take adds what a branch contributes to the counted path; its first
// dispatch site only becomes the path's first one when nothing dispatched
// before it.
func (c *e026PathCounter) take(tally e026PathTally) {
	c.tally.count += tally.count
	c.tally.inLoop += tally.inLoop

	if c.tally.first == token.NoPos {
		c.tally.first = tally.first
	}
}

// takeMax adds the largest of the tallies. Among equals the one first in
// source order wins, so a tie keeps the first site of the body as anchor.
func (c *e026PathCounter) takeMax(tallies ...e026PathTally) {
	best := e026PathTally{}

	for _, tally := range tallies {
		if tally.count > best.count {
			best = tally
		}
	}

	c.take(best)
}

// expr adds the dispatch calls of an expression, or of a statement that
// holds no other statement. A function literal's body is walked as well:
// it is called somewhere on the path.
func (c *e026PathCounter) expr(n ast.Node) {
	if n == nil {
		return
	}

	ast.Inspect(n, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.CallExpr:
			c.call(typed)
		case *ast.FuncLit:
			c.stmts(typed.Body.List)

			return false
		}

		return true
	})
}

// call counts call when it is one of the write path's dispatch sites: at
// the position of a site, and named like it (see e026SiteKey).
func (c *e026PathCounter) call(call *ast.CallExpr) {
	site, ok := c.sites[e026SiteKey{pos: call.Pos(), callee: e026CalleeName(call)}]
	if !ok {
		return
	}

	c.tally.count++

	if site.InLoop {
		c.tally.inLoop++
	}

	if c.tally.first == token.NoPos {
		c.tally.first = site.Pos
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
