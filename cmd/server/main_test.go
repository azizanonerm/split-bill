package main

import (
	"html/template"
	"testing"
	"time"
)

func TestCalculateBalances(t *testing.T) {
	members := []Member{{ID: 1, Name: "Andi"}, {ID: 2, Name: "Budi"}, {ID: 3, Name: "Citra"}}
	expenses := []Expense{{GroupID: 7, Amount: 900000, PaidBy: 1, ParticipantIDs: []int{1, 2, 3}}}

	balances := calculateBalances(members, expenses, 7)
	if balances[0].Amount != 600000 || balances[1].Amount != -300000 || balances[2].Amount != -300000 {
		t.Fatalf("saldo tidak sesuai: %#v", balances)
	}
}

func TestCalculateSettlements(t *testing.T) {
	balances := []BalanceView{{MemberName: "Andi", Amount: 600000}, {MemberName: "Budi", Amount: -300000}, {MemberName: "Citra", Amount: -300000}}
	settlements := calculateSettlements(balances)
	if len(settlements) != 2 || settlements[0].To != "Andi" || settlements[1].To != "Andi" {
		t.Fatalf("settlement tidak sesuai: %#v", settlements)
	}
}

func TestCalculateBalancesWithCustomShares(t *testing.T) {
	members := []Member{{ID: 1, Name: "A"}, {ID: 2, Name: "B"}, {ID: 3, Name: "C"}}
	expenses := []Expense{{
		GroupID:        9,
		Amount:         145000,
		PaidBy:         1,
		ParticipantIDs: []int{1, 2, 3},
		Shares:         map[int]int64{1: 46000, 2: 48000, 3: 51000},
	}}

	balances := calculateBalances(members, expenses, 9)
	if balances[0].Amount != 99000 || balances[1].Amount != -48000 || balances[2].Amount != -51000 {
		t.Fatalf("custom split tidak sesuai: %#v", balances)
	}
}

func TestTemplatesParse(t *testing.T) {
	funcs := template.FuncMap{
		"rupiah": formatRupiah,
		"date":   func(value time.Time) string { return value.Format("02 Jan 2006") },
		"initial": func(value string) string {
			if value == "" {
				return "?"
			}
			return string([]rune(value)[0])
		},
	}

	pages := [][]string{
		{"../../templates/layout.html", "../../templates/index.html"},
		{"../../templates/layout.html", "../../templates/group-form.html"},
		{"../../templates/layout.html", "../../templates/group-detail.html"},
		{"../../templates/layout.html", "../../templates/expense-detail.html"},
	}
	for _, files := range pages {
		if _, err := template.New("layout.html").Funcs(funcs).ParseFiles(files...); err != nil {
			t.Fatalf("template %v tidak valid: %v", files, err)
		}
	}
}
