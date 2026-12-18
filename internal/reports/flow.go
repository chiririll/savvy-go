package reports

import (
	"cmp"
	"context"
	"slices"

	reportdb "savvy-go/internal/db/reports"
	"savvy-go/internal/money"
)

func (s Service) MoneyFlow(ctx context.Context, f Filter) MoneyFlowReport {
	q := s.open(ctx, f)
	r := f.Range(s.now())
	g := flowGraph{
		zero: q.zero(), nodes: map[flowKey]FlowNode{}, edges: map[flowEdge]money.Money{},
	}
	hasActivity := false
	for _, kind := range []FlowNodeKind{FlowIncome, FlowExpense} {
		for _, tx := range reportdb.FlowRows(ctx, q.DB, q.where(string(kind), r, 0)) {
			hasActivity = true
			for _, row := range q.attribute(kind, tx) {
				category := g.category(kind, row.category)
				account := g.account(row.account)
				edge := flowEdge{category, account}
				if kind == FlowExpense {
					edge = edge.reverse()
				}
				g.add(edge, row.amount)
			}
		}
	}
	where := q.where("", r, 0)
	for _, tx := range reportdb.TransferRows(ctx, q.DB, where, "transfer", "transfer_out", "transfer_in") {
		hasActivity = true
		q.addTransfer(g, tx)
	}
	g.breakCycles()
	transferred := g.balance()
	nodes, links := g.render()
	income, expenses := q.sum("income", r, 0), q.sum("expense", r, 0)
	return MoneyFlowReport{
		Nodes: nodes, Links: links, Currency: q.code(),
		HasActivity: hasActivity,
		Totals:      FlowTotals{Income: income, Expenses: expenses, Savings: income.Sub(expenses), Transferred: transferred},
	}
}

func (q report) addTransfer(g flowGraph, tx reportdb.FlowTransfer) {
	// Cross-space transfers and transfers without exactly two nonzero local
	// payments count as activity but cannot be drawn between local accounts.
	if tx.Type != "transfer" || len(tx.Payments) != 2 {
		return
	}
	source, target := tx.Payments[0], tx.Payments[1]
	if source.Minor > 0 {
		source, target = target, source
	}
	if source.Minor >= 0 || target.Minor <= 0 || source.Account.Service || target.Account.Service {
		return
	}
	// Use the source debit less fees, not the destination credit. Round once.
	principal := source.Base.Neg()
	for _, fee := range tx.LinesBase {
		principal = principal.Sub(fee)
	}
	if amount := money.FromDecimal(principal, q.unit); amount.IsPositive() {
		g.transfer(flowEdge{g.account(source.Account), g.account(target.Account)}, amount)
	}
}

type flowAttribution struct {
	category reportdb.FlowCategory
	account  reportdb.FlowAccount
	amount   money.Money
}

// attribute uses the line total, not the gross debit (which may include change).
// Differences of rounded cumulative portions preserve each line to the minor unit.
func (q report) attribute(kind FlowNodeKind, tx reportdb.FlowTransaction) []flowAttribution {
	type share struct {
		account    reportdb.FlowAccount
		cumulative money.Money
	}
	var shares []share
	whole := q.zero()
	var selected int
	var roundedToZero *reportdb.FlowPayment
	for i := range tx.Payments {
		p := &tx.Payments[i]
		if p.Account.Service || !flowPaymentMatches(kind, p.Minor) {
			continue
		}
		selected++
		amount := money.FromDecimal(p.Base, q.unit)
		if flowPaymentMatches(kind, amount.Minor()) {
			whole = whole.Add(amount.Abs())
			shares = append(shares, share{p.Account, whole})
		} else if amount.IsZero() {
			roundedToZero = p
		}
	}
	if selected == 1 && roundedToZero != nil {
		// The only matching payment rounded to zero; it still owns the line.
		shares = append(shares, share{roundedToZero.Account, whole})
	}
	var out []flowAttribution
	for _, line := range tx.Lines {
		category := line.Category
		if line.CategoryType == "expense" && line.Parent.ID != 0 {
			category = line.Parent
		}
		total := money.FromDecimal(line.AmountBase, q.unit)
		previous := q.zero()
		for i, s := range shares {
			cumulative := total
			if i < len(shares)-1 {
				cumulative = q.portion(total, s.cumulative, whole)
			}
			if amount := cumulative.Sub(previous); amount.IsPositive() {
				out = append(out, flowAttribution{category, s.account, amount})
			}
			previous = cumulative
		}
	}
	return out
}

func flowPaymentMatches(kind FlowNodeKind, minor int64) bool {
	return (kind == FlowIncome && minor > 0) || (kind == FlowExpense && minor < 0)
}

type flowKey struct {
	kind FlowNodeKind
	id   int64
}

func compareFlowKeys(a, b flowKey) int {
	if k := cmp.Compare(a.kind, b.kind); k != 0 {
		return k
	}
	return cmp.Compare(a.id, b.id)
}

type flowEdge struct{ from, to flowKey }

func (e flowEdge) reverse() flowEdge { return flowEdge{e.to, e.from} }
func (e flowEdge) isTransfer() bool  { return e.from.kind == FlowAccount && e.to.kind == FlowAccount }

func compareFlowEdges(a, b flowEdge) int {
	if k := compareFlowKeys(a.from, b.from); k != 0 {
		return k
	}
	return compareFlowKeys(a.to, b.to)
}

type flowGraph struct {
	zero  money.Money
	nodes map[flowKey]FlowNode
	edges map[flowEdge]money.Money
}

func (g flowGraph) category(kind FlowNodeKind, c reportdb.FlowCategory) flowKey {
	k := flowKey{kind, c.ID}
	g.nodes[k] = FlowNode{Name: c.Name, Kind: kind, Entity: FlowCategoryRef{ID: c.ID}}
	return k
}

func (g flowGraph) account(a reportdb.FlowAccount) flowKey {
	k := flowKey{FlowAccount, a.ID}
	g.nodes[k] = FlowNode{Name: a.Name, Kind: FlowAccount, Entity: FlowAccountRef{ID: a.ID, CurrencyCode: a.CurrencyCode}}
	return k
}

func (g flowGraph) add(e flowEdge, amount money.Money) {
	if v, ok := g.edges[e]; ok {
		amount = v.Add(amount)
	}
	g.edges[e] = amount
}

func (g flowGraph) transfer(e flowEdge, amount money.Money) {
	if e.from == e.to {
		return
	}
	reverse := e.reverse()
	if v, ok := g.edges[reverse]; ok {
		delete(g.edges, reverse)
		amount = amount.Sub(v)
	}
	switch {
	case amount.IsPositive():
		g.add(e, amount)
	case amount.IsNegative():
		g.add(reverse, amount.Neg())
	}
}

// Removing a back-edge's smallest cycle edge makes the result acyclic. The
// missing transfer is reflected by balancing the source and destination later.
func (g flowGraph) breakCycles() {
	outgoing := map[flowKey][]flowKey{}
	var starts []flowKey
	for edge := range g.edges {
		if edge.isTransfer() {
			if len(outgoing[edge.from]) == 0 {
				starts = append(starts, edge.from)
			}
			outgoing[edge.from] = append(outgoing[edge.from], edge.to)
		}
	}
	slices.SortFunc(starts, compareFlowKeys)
	for _, targets := range outgoing {
		slices.SortFunc(targets, compareFlowKeys)
	}
	for {
		state := map[flowKey]uint8{}
		parent := map[flowKey]flowKey{}
		var visit func(flowKey) bool
		visit = func(from flowKey) bool {
			state[from] = 1
			for _, to := range outgoing[from] {
				edge := flowEdge{from, to}
				if _, exists := g.edges[edge]; !exists {
					continue
				}
				switch state[to] {
				case 0:
					parent[to] = from
					if visit(to) {
						return true
					}
				case 1:
					smallest := edge
					for at := from; at != to; at = parent[at] {
						step := flowEdge{parent[at], at}
						order := g.edges[step].Cmp(g.edges[smallest])
						if order < 0 || (order == 0 && compareFlowEdges(step, smallest) < 0) {
							smallest = step
						}
					}
					delete(g.edges, smallest)
					return true
				}
			}
			state[from] = 2
			return false
		}
		removed := false
		for _, start := range starts {
			if state[start] == 0 && visit(start) {
				removed = true
				break
			}
		}
		if !removed {
			return
		}
	}
}

func (g flowGraph) balance() money.Money {
	transferred := g.zero
	net := lookup[flowKey, money.Money]{m: map[flowKey]money.Money{}, none: g.zero}
	for edge, amount := range g.edges {
		if edge.isTransfer() {
			transferred = transferred.Add(amount)
		}
		if edge.from.kind == FlowAccount {
			net.m[edge.from] = net.at(edge.from).Sub(amount)
		}
		if edge.to.kind == FlowAccount {
			net.m[edge.to] = net.at(edge.to).Add(amount)
		}
	}
	for account, amount := range net.m {
		switch {
		case amount.IsPositive():
			g.add(flowEdge{account, flowKey{kind: FlowKept}}, amount)
		case amount.IsNegative():
			g.add(flowEdge{flowKey{kind: FlowFromBalance}, account}, amount.Neg())
		}
	}
	return transferred
}

func (g flowGraph) render() ([]FlowNode, []FlowLink) {
	active := map[flowKey]bool{}
	edges := make([]flowEdge, 0, len(g.edges))
	for edge := range g.edges {
		active[edge.from], active[edge.to] = true, true
		edges = append(edges, edge)
	}
	slices.SortFunc(edges, compareFlowEdges)
	keys := make([]flowKey, 0, len(active))
	for k := range active {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, compareFlowKeys)
	nodes := make([]FlowNode, 0, len(keys))
	names := map[flowKey]string{}
	used := map[string]bool{"__kept__": true, "__from_balance__": true}
	for _, k := range keys {
		n := g.nodes[k]
		switch k.kind {
		case FlowKept:
			n = FlowNode{Name: "__kept__", Kind: k.kind}
		case FlowFromBalance:
			n = FlowNode{Name: "__from_balance__", Kind: k.kind}
		default:
			if k.id == 0 {
				n.Name = "__uncategorised__"
			}
			for used[n.Name] {
				n.Name += "\u200b"
			}
			used[n.Name] = true
		}
		names[k] = n.Name
		nodes = append(nodes, n)
	}
	links := make([]FlowLink, 0, len(edges))
	for _, e := range edges {
		links = append(links, FlowLink{Source: names[e.from], Target: names[e.to], Value: g.edges[e]})
	}
	return nodes, links
}
