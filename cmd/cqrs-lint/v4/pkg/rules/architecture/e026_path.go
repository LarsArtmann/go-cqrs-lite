package architecture

import (
	"go/ast"
	"go/token"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// e026WorstCasePath counts the dispatch sites of one write path along ONE
// execution path: the path through its body that dispatches the most. The
// count follows control flow instead of summing call sites, because four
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
//     the statement after the if is not on the path through its branch;
//   - a guard helper: `if a.handle(w, r, name) { return }` lets the helper
//     answer the request (unarchiving the archived match), and its dispatch
//     is on that answered path, not on the one that goes on to create.
//
// A statement list is one path per way out of it (see e026Paths): the paths
// that end the function inside the list are complete on their own, and the
// path that runs past the end of the list goes on through the statements
// after it. An if chooses between its then-branch and its else-chain, and
// the helper whose call is its condition goes with the branch it picks; a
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

	return e026Worst(counter.stmts(path.Body.List))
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
// skips the branch goes on unchanged. The call whose value picks the branch
// is the one exception (see e026Gate): its dispatches belong to the branch
// it picks, so a guard helper that answers the request is not counted on
// the path that goes on past the if.
func (c *e026PathCounter) ifStmt(s *ast.IfStmt) e026Paths {
	gate, negated := e026Gate(s)

	prefix := e026Add(c.exprsExcept(s.Init, gate), c.exprsExcept(s.Cond, gate))
	answered := e026Add(prefix, c.exprs(gate))

	thenPrefix, elsePrefix := answered, prefix
	if negated {
		thenPrefix, elsePrefix = prefix, answered
	}

	paths := e026Paths{fall: elsePrefix, open: true}
	then := c.stmt(s.Body)
	paths.or(e026After(then, thenPrefix))

	alternative := c.stmt(s.Else)
	paths.or(e026After(alternative, elsePrefix))

	return paths
}

// e026Gate returns the call whose value picks the branch of an if, and
// whether the then-branch is the one where the call is false. The condition
// is that call, or the variable the init statement assigns it to, behind
// any number of negations: `if a.handle(w, r, name) { return }` reads as the
// helper answering the request on that branch, so its dispatch sits there
// and not on the path that goes on past the if. An error check (`if err :=
// call(); err != nil`) names no gate: its call ran on every path.
func e026Gate(s *ast.IfStmt) (*ast.CallExpr, bool) {
	inner, negated := e026GateValue(s.Cond)
	if call, ok := inner.(*ast.CallExpr); ok {
		return call, negated
	}

	return e026InitGate(s.Init, inner, negated)
}

// e026InitGate returns the call the init statement of an if assigns to the
// variable the condition names, when both are that plain.
func e026InitGate(init ast.Stmt, cond ast.Expr, negated bool) (*ast.CallExpr, bool) {
	assign, ok := init.(*ast.AssignStmt)
	if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return nil, false
	}

	name, ok := assign.Lhs[0].(*ast.Ident)
	if !ok || name.Name == "_" {
		return nil, false
	}

	id, ok := cond.(*ast.Ident)
	if !ok || id.Name != name.Name {
		return nil, false
	}

	call, ok := assign.Rhs[0].(*ast.CallExpr)
	if !ok {
		return nil, false
	}

	return call, negated
}

// e026GateValue strips the negations and the parentheses off the condition
// of an if and reports whether the then-branch is where the value is false.
func e026GateValue(cond ast.Expr) (ast.Expr, bool) {
	negated := false

	for {
		switch typed := cond.(type) {
		case *ast.ParenExpr:
			cond = typed.X
		case *ast.UnaryExpr:
			if typed.Op != token.NOT {
				return cond, negated
			}

			cond = typed.X
			negated = !negated
		default:
			return cond, negated
		}
	}
}

// forStmt counts one iteration: the init statement and the condition run on
// every path, the body runs once, and the post statement ends the iteration.
func (c *e026PathCounter) forStmt(s *ast.ForStmt, label string) e026Paths {
	paths := c.through(s.Init)
	paths.fall = e026Add(paths.fall, c.exprs(s.Cond))

	iteration := e026Iteration(c.stmts(s.Body.List), c.exprs(s.Post), label)

	return e026After(iteration, paths.fall)
}

// rangeStmt counts one iteration of the range body; the key, the value and
// the ranged expression are expressions like any other.
func (c *e026PathCounter) rangeStmt(s *ast.RangeStmt, label string) e026Paths {
	prefix := e026Add(e026Add(c.exprs(s.Key), c.exprs(s.Value)), c.exprs(s.X))

	iteration := e026Iteration(c.stmts(s.Body.List), e026PathTally{}, label)

	return e026After(iteration, prefix)
}

// exprs returns what the dispatch calls of an expression, or of a statement
// that holds no other statement, contribute. A function literal's body is
// walked as well: it is called somewhere on the path. Its returns and jumps
// end the literal, not the path, so only its count is taken.
func (c *e026PathCounter) exprs(n ast.Node) e026PathTally {
	return c.exprsExcept(n, nil)
}

// exprsExcept returns what n contributes without the calls of skip and of
// its arguments, which are measured on their own (see e026Gate).
func (c *e026PathCounter) exprsExcept(n ast.Node, skip *ast.CallExpr) e026PathTally {
	tally := e026PathTally{}
	if n == nil {
		return tally
	}

	ast.Inspect(n, func(node ast.Node) bool {
		if skip != nil && node == skip {
			return false
		}

		return c.measure(&tally, node)
	})

	return tally
}

// measure adds what node contributes to tally, when it is a dispatch call
// or a function literal, and reports whether its children are walked.
func (c *e026PathCounter) measure(tally *e026PathTally, node ast.Node) bool {
	switch typed := node.(type) {
	case *ast.CallExpr:
		c.call(tally, typed)
	case *ast.FuncLit:
		*tally = e026Add(*tally, e026Worst(c.stmts(typed.Body.List)))

		return false
	}

	return true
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
