package principles

import (
	"fmt"
	"go/ast"
	"go/token"
	"maps"
	"slices"
	"strings"
	"unicode"
)

// reason gives the reason the design wrote with the marker, such as "// one: the hub is one per machine": on the line
// of pos, on the line before it, or in the doc comment of the function g (nil: none).
func (f *file) reason(marker string, pos token.Pos, g *ast.FuncDecl) string {
	l := f.line(pos)
	for _, at := range []int{l, l - 1} {
		if r, ok := strings.CutPrefix(f.comments[at], marker+":"); ok {
			return strings.TrimSpace(r)
		}
	}
	if g != nil && g.Doc != nil {
		for _, c := range g.Doc.List {
			if r, ok := strings.CutPrefix(strings.TrimSpace(strings.TrimPrefix(c.Text, "//")), marker+":"); ok {
				return strings.TrimSpace(r)
			}
		}
	}
	return ""
}

// counts are the words of a name that names a count.
func counts() []string {
	return []string{"max", "limit", "workers", "count", "size", "slots", "parallel", "each", "per"}
}

// words splits a Go name at its capitals and underscores, in lower case.
func words(name string) []string {
	var out []string
	cur := ""
	for i, r := range name {
		if r == '_' || i > 0 && unicode.IsUpper(r) && cur != "" && !unicode.IsUpper(rune(cur[len(cur)-1])) {
			out = append(out, strings.ToLower(cur))
			cur = ""
		}
		if r != '_' {
			cur += string(r)
		}
	}
	return append(out, strings.ToLower(cur))
}

// many finds the places with a fixed count of one.
func many(m *model, _ Source) Table {
	t := Table{Unchecked: "counts outside the Go code (workflows, scripts, settings files)"}
	add := func(f *file, pos token.Pos, finding string, weight int) {
		t.Rows = append(t.Rows, Row{f.place(pos), finding, f.reason("one", pos, nil), weight})
	}
	for _, f := range m.files {
		for _, d := range f.ast.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, s := range g.Specs {
				v, ok := s.(*ast.ValueSpec)
				if !ok {
					continue
				}
				if g.Tok == token.VAR && f.typeText(v.Type) == "sync.Once" {
					add(f, v.Pos(), "`"+v.Names[0].Name+"`: done once per process", 2)
				}
				for i, val := range v.Values {
					if i >= len(v.Names) {
						break
					}
					name := v.Names[i].Name
					if g.Tok == token.CONST && text(val) == "1" && slices.ContainsFunc(words(name), func(w string) bool { return slices.Contains(counts(), w) }) {
						add(f, v.Pos(), "`"+name+" = 1`: a fixed count of one", 3)
					}
					if g.Tok == token.VAR && instance(val) {
						add(f, v.Pos(), "`"+name+"`: one shared instance per process", 2)
					}
				}
			}
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok || len(c.Args) != 2 || text(c.Fun) != "make" || text(c.Args[1]) != "1" {
				return true
			}
			if _, ok := c.Args[0].(*ast.ChanType); ok {
				add(f, c.Pos(), "`"+text(c)+"`: a queue with one place", 1)
			}
			return true
		})
	}
	return t
}

func (f *file) typeText(e ast.Expr) string {
	if e == nil {
		return ""
	}
	return text(e)
}

// instance says whether e makes one value of a struct: T{...} or &T{...}, not a list or a map.
func instance(e ast.Expr) bool {
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = u.X
	}
	c, ok := e.(*ast.CompositeLit)
	if !ok {
		return false
	}
	switch c.Type.(type) {
	case *ast.Ident, *ast.SelectorExpr:
		return true
	}
	return false
}

// local are the door interfaces that reach only this machine's files and clock.
func local(iface string) bool { return iface == "Files" || iface == "Clock" || iface == "Watcher" }

// outside gives, for each function that calls an outside service, itself or through others, the call it reaches
// first, as the way to it: "Log.Append" or "write -> HubPort.Write".
func (m *model) outside() map[string]string {
	way := map[string]string{}
	for _, g := range m.order {
		for _, c := range g.doors {
			if !local(c.iface) && !g.door {
				way[g.key] = c.name()
				break
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, g := range m.order {
			if g.door || way[g.key] != "" {
				continue
			}
			for _, c := range g.calls {
				if w := way[c.key]; w != "" {
					way[g.key] = w[strings.LastIndex(w, " ")+1:]
					changed = true
					break
				}
			}
		}
	}
	return way
}

// loops gives the loops of g, each with the names it changes: its key and value, and what its body assigns.
func loops(g *fn) map[ast.Node]map[string]bool {
	out := map[ast.Node]map[string]bool{}
	if g.decl.Body == nil {
		return out
	}
	names := func(n ast.Node, set map[string]bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for _, l := range n.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						set[id.Name] = true
					}
				}
			case *ast.IncDecStmt:
				if id, ok := n.X.(*ast.Ident); ok {
					set[id.Name] = true
				}
			case *ast.RangeStmt:
				for _, e := range []ast.Expr{n.Key, n.Value} {
					if id, ok := e.(*ast.Ident); ok {
						set[id.Name] = true
					}
				}
			case *ast.ValueSpec:
				for _, id := range n.Names {
					set[id.Name] = true
				}
			}
			return true
		})
	}
	ast.Inspect(g.decl.Body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			out[n] = map[string]bool{}
			names(n, out[n])
		}
		return true
	})
	return out
}

func within(n, outer ast.Node) bool {
	body := outer
	switch o := outer.(type) { // what the range walks over runs once
	case *ast.ForStmt:
		body = o.Body
	case *ast.RangeStmt:
		body = o.Body
	}
	return n.Pos() >= body.Pos() && n.End() <= body.End()
}

func inner(ls map[ast.Node]map[string]bool, n ast.Node) (loop ast.Node) {
	for l := range ls {
		if within(n, l) && (loop == nil || l.Pos() > loop.Pos()) {
			loop = l
		}
	}
	return loop
}

// batch finds the loops that call an outside service once per item.
func batch(m *model, _ Source) Table {
	if len(m.doors) == 0 {
		return Table{Unchecked: noDoors}
	}
	t := Table{Unchecked: m.unseen()}
	way := m.outside()
	for _, g := range m.order {
		if g.door {
			continue
		}
		ls := loops(g)
		done := map[string]bool{}
		add := func(n *ast.CallExpr, finding string, weight int) {
			l := inner(ls, n)
			if l == nil {
				return
			}
			k := g.file.place(l.Pos()) + finding
			if done[k] {
				return
			}
			done[k] = true
			why := g.file.reason("unbatched", l.Pos(), g.decl)
			if why == "" {
				why = g.file.reason("unbatched", n.Pos(), nil)
			}
			t.Rows = append(t.Rows, Row{g.file.place(l.Pos()), finding, why, weight})
		}
		for _, c := range g.doors {
			if local(c.iface) {
				continue
			}
			finding, weight := "`"+g.short+"` calls "+c.name()+" once per item", 3
			if c.iface == "HubPort" { // the hub is on this machine
				weight = 2
			}
			if b := m.offer(c); b != "" {
				finding, weight = finding+"; "+b, 4
			}
			add(c.node, finding, weight)
		}
		for _, c := range g.calls {
			if w := way[c.key]; w != "" {
				add(c.node, "`"+g.short+"` calls `"+m.funcs[c.key].short+"` once per item, which reaches "+w, 1)
			}
		}
	}
	return t
}

// offer names the batch that the door of c has for it, or "".
func (m *model) offer(c doorCall) string {
	for t, ms := range m.ifaces {
		if t.name != c.iface {
			continue
		}
		g := ms[c.method]
		if g.variadic && len(c.node.Args) == len(g.params) && !c.node.Ellipsis.IsValid() {
			return c.method + " takes many"
		}
		for _, name := range slices.Sorted(maps.Keys(ms)) {
			if name == c.method || !strings.HasPrefix(name, c.method) { // LogAll beside Log, not any list
				continue
			}
			for _, p := range g.params {
				if slices.Contains(ms[name].slices, p) {
					return name + " takes a list"
				}
			}
		}
	}
	return ""
}

// unseen is the unchecked line of the measures that follow door calls.
func (m *model) unseen() string {
	return fmt.Sprintf("%d calls whose receiver type the syntax does not show; doors behind an interface declared outside %s",
		m.unresolved, strings.Join(contracts(m.doors), ", "))
}

// reads are the starts of the names of the door methods that read.
func isRead(name string) bool {
	for _, p := range []string{"Read", "Get", "List", "Log", "Files", "Branch", "Head", "Status", "Version", "Transcripts", "Export"} {
		if name != "BranchDelete" && strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// readOnce finds the repeated reads that are not conditional, and the reads two callers make apart.
func readOnce(m *model, _ Source) Table {
	if len(m.doors) == 0 {
		return Table{Unchecked: noDoors}
	}
	t := Table{Unchecked: m.unseen()}
	reads := map[string]map[string]bool{} // function -> the fixed reads it reaches
	for _, g := range m.order {
		reads[g.key] = map[string]bool{}
		if g.door {
			continue
		}
		ls := loops(g)
		first := map[string]*ast.CallExpr{}
		told := map[string]bool{}
		for _, c := range g.doors {
			if !isRead(c.method) || m.conditional[c.iface] {
				continue
			}
			read := c.name() + "(" + c.args + ")"
			if c.fixed && g.branch(c.node) == nil {
				reads[g.key][read] = true
			}
			finding, weight := "", 2
			if !local(c.iface) {
				weight = 3
			}
			switch l := inner(ls, c.node); {
			case l != nil && !changes(c.node, ls[l]):
				finding = "`" + g.short + "` reads `" + read + "` again on each pass of a loop"
			case first[read] != nil && g.both(first[read], c.node) && !m.writesBetween(g, first[read], c.node):
				finding = "`" + g.short + "` reads `" + read + "` twice"
			}
			if first[read] == nil {
				first[read] = c.node
			}
			if finding != "" && !told[read] {
				told[read] = true
				t.Rows = append(t.Rows, Row{g.file.place(c.node.Pos()), finding, g.file.reason("uncached", c.node.Pos(), g.decl), weight})
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, g := range m.order {
			for _, c := range g.calls {
				for r := range reads[c.key] {
					if c.sure && !g.door && !reads[g.key][r] {
						reads[g.key][r], changed = true, true
					}
				}
			}
		}
	}
	apart := map[string]map[string][]string{} // function -> read -> the callees that reach it
	for _, g := range m.order {
		apart[g.key] = map[string][]string{}
		if g.door {
			continue
		}
		for r := range reads[g.key] {
			var by []string
			for _, c := range g.calls {
				if n := m.funcs[c.key].short; c.sure && c.key != g.key && reads[c.key][r] && !slices.Contains(by, n) {
					by = append(by, n)
				}
			}
			apart[g.key][r] = by
		}
	}
	for _, g := range m.order {
		for _, r := range slices.Sorted(maps.Keys(apart[g.key])) {
			by := apart[g.key][r]
			if len(by) < 2 {
				continue
			}
			weight := 1
			iface, _, _ := strings.Cut(r, ".")
			if !local(iface) {
				weight = 2
			}
			slices.Sort(by)
			t.Rows = append(t.Rows, Row{g.file.place(g.decl.Pos()), "in `" + g.short + "`, `" + r + "` is fetched apart by " + strings.Join(by, ", "),
				g.file.reason("uncached", g.decl.Pos(), g.decl), weight})
		}
	}
	return t
}

// both says whether b runs each time that a ran: the branch of a, if any, holds b too, and b is in no other.
func (g *fn) both(a, b ast.Node) bool { return g.branch(a) == g.branch(b) }

// writesBetween says whether g calls a door method that is no read between a and b: the second read may then see
// something new.
func (m *model) writesBetween(g *fn, a, b ast.Node) bool {
	return slices.ContainsFunc(g.doors, func(c doorCall) bool {
		return !isRead(c.method) && !local(c.iface) && c.node.Pos() > a.Pos() && c.node.Pos() < b.Pos() ||
			c.iface == "Files" && !isRead(c.method) && c.node.Pos() > a.Pos() && c.node.Pos() < b.Pos()
	})
}

// changes says whether an argument or the receiver of n holds a name the loop changes.
func changes(n *ast.CallExpr, set map[string]bool) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && set[id.Name] {
			found = true
		}
		return true
	})
	return found
}

// pure finds the functions outside a door that both compute and do I/O, with their share of the code.
func pure(m *model, _ Source) Table {
	if len(m.doors) == 0 {
		return Table{Unchecked: noDoors}
	}
	t := Table{Unchecked: m.unseen()}
	mixed, all := 0, 0
	for _, g := range m.order {
		if g.door || g.decl.Body == nil {
			continue
		}
		n := g.file.line(g.decl.End()) - g.file.line(g.decl.Pos()) + 1
		all += n
		if len(g.doors) == 0 || !computes(g.decl.Body) {
			continue
		}
		mixed += n
		var by []string
		for _, c := range g.doors {
			if !slices.Contains(by, c.name()) {
				by = append(by, c.name())
			}
		}
		slices.Sort(by)
		more := ""
		if len(by) > 3 {
			by, more = by[:3], fmt.Sprintf(" and %d more", len(by)-3)
		}
		t.Rows = append(t.Rows, Row{g.file.place(g.decl.Pos()), fmt.Sprintf("`%s` (%d lines) computes and calls %s%s", g.short, n, strings.Join(by, ", "), more),
			g.file.reason("impure", g.decl.Pos(), g.decl), n})
	}
	if all > 0 {
		t.Share = fmt.Sprintf("%d of %d lines (%d %%) of the code outside doors are in such functions.", mixed, all, mixed*100/all)
	}
	return t
}

// computes says whether b has a loop, a switch or a branch that is no error check.
func computes(b *ast.BlockStmt) bool {
	found := false
	ast.Inspect(b, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt:
			found = true
		case *ast.IfStmt:
			found = found || !errorCheck(n.Cond)
		}
		return !found
	})
	return found
}

// errorCheck says whether the condition only asks for an error: err != nil, err == nil, errors.Is(err, ...).
func errorCheck(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.BinaryExpr:
		id, ok := e.X.(*ast.Ident)
		return ok && text(e.Y) == "nil" && strings.HasPrefix(strings.ToLower(id.Name), "e")
	case *ast.UnaryExpr:
		return errorCheck(e.X)
	case *ast.CallExpr:
		f := text(e.Fun)
		return f == "errors.Is" || f == "errors.As"
	}
	return false
}
