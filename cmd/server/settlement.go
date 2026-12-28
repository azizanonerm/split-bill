package main

import (
	"strconv"
	"strings"
)

type balance struct {
	Name   string
	Amount int64
}

func parseAmount(value string) (int64, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, ".", ""))
	value = strings.ReplaceAll(value, ",", "")
	return strconv.ParseInt(value, 10, 64)
}

func formatRupiah(value int64) string {
	sign := ""
	if value < 0 {
		sign = "-"
		value = -value
	}

	text := strconv.FormatInt(value, 10)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "." + text[i:]
	}
	return "Rp " + sign + text
}

func calculateBalances(members []Member, expenses []Expense, groupID int) []BalanceView {
	values := map[int]*balance{}
	for _, member := range members {
		values[member.ID] = &balance{Name: member.Name}
	}

	for _, expense := range expenses {
		if expense.GroupID != groupID || len(expense.ParticipantIDs) == 0 {
			continue
		}
		if values[expense.PaidBy] != nil {
			values[expense.PaidBy].Amount += expense.Amount
		}
		if len(expense.Shares) > 0 {
			for id, share := range expense.Shares {
				if values[id] != nil {
					values[id].Amount -= share
				}
			}
			continue
		}
		share := expense.Amount / int64(len(expense.ParticipantIDs))
		for _, id := range expense.ParticipantIDs {
			if values[id] != nil {
				values[id].Amount -= share
			}
		}
	}

	result := []BalanceView{}
	for _, member := range members {
		value := values[member.ID].Amount
		memberName := member.Name
		if member.Archived {
			memberName += " (diarsipkan)"
		}
		label, positive := "Seimbang", true
		if value > 0 {
			label = "Menerima"
		}
		if value < 0 {
			label, positive = "Membayar", false
		}
		result = append(result, BalanceView{MemberName: memberName, Amount: value, Positive: positive, Label: label})
	}
	return result
}

func calculateSettlements(balances []BalanceView) []SettlementView {
	creditors, debtors := []balance{}, []balance{}
	for _, item := range balances {
		if item.Amount > 0 {
			creditors = append(creditors, balance{Name: item.MemberName, Amount: item.Amount})
		}
		if item.Amount < 0 {
			debtors = append(debtors, balance{Name: item.MemberName, Amount: -item.Amount})
		}
	}

	settlements := []SettlementView{}
	for i, debtor := range debtors {
		for j := range creditors {
			if debtor.Amount == 0 {
				break
			}
			if creditors[j].Amount == 0 {
				continue
			}
			amount := debtor.Amount
			if creditors[j].Amount < amount {
				amount = creditors[j].Amount
			}
			settlements = append(settlements, SettlementView{From: debtor.Name, To: creditors[j].Name, Amount: amount})
			debtor.Amount -= amount
			creditors[j].Amount -= amount
		}
		debtors[i] = debtor
	}
	return settlements
}
