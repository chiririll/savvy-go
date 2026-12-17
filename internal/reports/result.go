package reports

import "savvy-go/internal/money"

// The results below are what each report computes. They carry no wire format:
// internal/httpserver/httpx/dto turns them into response bodies. Every amount
// is in the base currency; Currency is its code, empty while there is none.

// Metric is one figure of the overview with the same figure for the comparison
// period (nil without one) and for the last few periods.
type Metric[T any] struct {
	Value     T
	Previous  *T
	Sparkline []T
}

type OverviewReport struct {
	Income, Expenses, NetCashFlow Metric[money.Money]
	SavingsRate                   Metric[float64]
	Currency                      string
}

type FlowNodeKind string

const (
	FlowIncome        FlowNodeKind = "income"
	FlowAccount       FlowNodeKind = "account"
	FlowExpense       FlowNodeKind = "expense"
	FlowKept          FlowNodeKind = "kept"
	FlowFromBalance   FlowNodeKind = "fromBalance"
	FlowTransferSpace FlowNodeKind = "transfer-space"
)

// FlowNode is one node of the money-flow graph. Synthetic nodes have no entity.
type FlowNode struct {
	Name   string
	Kind   FlowNodeKind
	Entity FlowEntity
}

type FlowEntity interface{ flowEntity() }

type FlowAccountRef struct {
	ID           int64
	CurrencyCode string
}

// A zero ID represents uncategorised income or expenses.
type FlowCategoryRef struct{ ID int64 }

func (FlowAccountRef) flowEntity()  {}
func (FlowCategoryRef) flowEntity() {}

type FlowLink struct {
	Source, Target string
	Value          money.Money
}

type FlowTotals struct {
	Income, Expenses, Savings, Transferred money.Money
}

type MoneyFlowReport struct {
	Nodes       []FlowNode
	Links       []FlowLink
	Totals      FlowTotals
	Currency    string
	HasActivity bool
}

// PaceMonth is the spending of one month, cumulated per day.
type PaceMonth struct {
	Budget                     *money.Money // nil without a monthly budget
	DailyExpenses              []money.Money
	PreviousMonthDailyExpenses []money.Money // nil when not comparing with the previous period
	CurrentDay                 *int          // day of the month today is; nil for another month
	DaysInMonth                int
	TotalSpent                 money.Money
	MonthStart                 string
	MonthEnd                   string
}

type ExpensePaceReport struct {
	Months   []PaceMonth
	Currency string
}

// CategoryExpense is a top-level category's spending with its group's
// subcategories folded in. Children are the parts, the parent's own lines
// among them under its id; empty for a category without subcategories.
type CategoryExpense struct {
	ID                int64
	ParentID          int64
	Name, Icon        string
	Color             *string
	Current, Previous money.Money
	Children          []CategoryExpense
}

type ExpensesByCategoryReport struct {
	Categories []CategoryExpense
	Currency   string
}

// CashFlowPoint is one period. The Prev fields are nil without a comparison
// period, or when it has no matching period.
type CashFlowPoint struct {
	Date                      string
	Income, Expenses, Balance money.Money
	PrevIncome, PrevExpenses  *money.Money
	PrevBalance               *money.Money
}

type CashFlowReport struct {
	Items    []CashFlowPoint
	Currency string
}

type HeatmapDay struct {
	Date  string
	Value money.Money
	Count int
}

type HeatmapWindow struct {
	Start         string
	End           string
	SelectedStart string
	SelectedEnd   string
}

type HeatmapReport struct {
	Items    []HeatmapDay
	Max      money.Money
	Currency string
	Window   *HeatmapWindow
}

// TxSummaryReport is the total of one transaction type with its averages. The
// Prev fields are nil without a comparison period.
type TxSummaryReport struct {
	Total                 money.Money
	Previous              *money.Money
	AvgPerDay, AvgPerWeek money.Money
	PrevAvgPerDay         *money.Money
	PrevAvgPerWeek        *money.Money
	DaysInPeriod          int
	Currency              string
}

// CategoryShare is one category's part of a total. ParentID is its parent,
// 0 for a top-level category; the share is the category's own lines, never its
// children's.
type CategoryShare struct {
	ID         int64
	ParentID   int64
	Name, Icon string
	Color      *string
	Value      money.Money
	Percentage float64
}

// CategoryRef names a parent category that Items point to, whether or not it
// has lines of its own.
type CategoryRef struct {
	ID         int64
	Name, Icon string
	Color      *string
}

type TxByCategoryReport struct {
	Items    []CategoryShare
	Parents  []CategoryRef
	Total    money.Money
	Currency string
}

// DynamicsSeries is one line of the dynamics chart, a value per period. ID 0 is
// the total over every category.
type DynamicsSeries struct {
	ID    int64
	Name  string
	Color *string
	Data  []money.Money
}

type TxDynamicsReport struct {
	Dates    []string
	Datasets []DynamicsSeries
	Currency string
}

type TopCategory struct {
	ID         int64
	Name, Icon string
	Color      *string
}

type TopAccount struct {
	ID   int64
	Name string
}

type TopTransaction struct {
	ID          int64
	Description *string
	Amount      money.Money
	Date        string
	Category    *TopCategory // the largest line's; nil for an uncategorised transaction
	Account     TopAccount   // the account that moved the most
	// CategoryCount and AccountCount are how many categories the lines and
	// how many accounts the payments span.
	CategoryCount int
	AccountCount  int
}

type TxTopReport struct {
	Items    []TopTransaction
	Currency string
}

type NetWorthAccount struct {
	ID         int64
	Name, Type string
	Balance    money.Money
	Percentage float64
}

type NetWorthReport struct {
	Current       money.Money
	Previous      *money.Money // nil without a comparison period
	Change        money.Money
	ChangePercent float64
	Accounts      []NetWorthAccount
	Currency      string
}

type NetWorthHistoryReport struct {
	Dates    []string
	Values   []money.Money
	Currency string
}
