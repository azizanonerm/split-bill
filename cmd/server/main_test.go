package main

import "testing"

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
