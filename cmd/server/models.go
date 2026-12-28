package main

import "time"

type Group struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Member struct {
	ID       int    `json:"id"`
	GroupID  int    `json:"group_id"`
	Name     string `json:"name"`
	Archived bool   `json:"archived"`
}

type Expense struct {
	ID             int           `json:"id"`
	GroupID        int           `json:"group_id"`
	Description    string        `json:"description"`
	Amount         int64         `json:"amount"`
	Fee            int64         `json:"fee,omitempty"`
	PaidBy         int           `json:"paid_by"`
	ParticipantIDs []int         `json:"participant_ids"`
	Shares         map[int]int64 `json:"shares,omitempty"`
	BaseAmounts    map[int]int64 `json:"base_amounts,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
}

type Store struct {
	Groups        []Group   `json:"groups"`
	Members       []Member  `json:"members"`
	Expenses      []Expense `json:"expenses"`
	NextGroupID   int       `json:"next_group_id"`
	NextMemberID  int       `json:"next_member_id"`
	NextExpenseID int       `json:"next_expense_id"`
}

type DashboardData struct {
	Title  string
	Groups []GroupSummary
}

type GroupSummary struct {
	Group         Group
	MemberCount   int
	TotalExpenses int64
}

type ExpenseView struct {
	ID              int
	Description     string
	Amount          int64
	Fee             int64
	PayerName       string
	ParticipantText string
	Shares          []ShareView
	CreatedAt       time.Time
}

type ShareView struct {
	MemberName  string
	BaseAmount  int64
	FeeAmount   int64
	TotalAmount int64
}

type BalanceView struct {
	MemberName string
	Amount     int64
	Positive   bool
	Label      string
}

type SettlementView struct {
	From   string
	To     string
	Amount int64
}

type GroupPageData struct {
	Title       string
	Group       Group
	Members     []Member
	Expenses    []ExpenseView
	Balances    []BalanceView
	Settlements []SettlementView
	Total       int64
}

type ExpenseDetailData struct {
	Title       string
	Group       Group
	Expense     ExpenseView
	Balances    []BalanceView
	Settlements []SettlementView
}
