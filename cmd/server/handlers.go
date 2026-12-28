package main

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	mu.RLock()
	defer mu.RUnlock()

	summaries := make([]GroupSummary, 0, len(store.Groups))
	for _, group := range store.Groups {
		summary := GroupSummary{Group: group}
		for _, member := range store.Members {
			if member.GroupID == group.ID && !member.Archived {
				summary.MemberCount++
			}
		}
		for _, expense := range store.Expenses {
			if expense.GroupID == group.ID {
				summary.TotalExpenses += expense.Amount
			}
		}
		summaries = append(summaries, summary)
	}

	render(w, []string{"templates/layout.html", "templates/index.html"}, DashboardData{
		Title:  "Dashboard",
		Groups: summaries,
	})
}

func groupFormHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		render(w, []string{"templates/layout.html", "templates/group-form.html"}, map[string]string{
			"Title": "Buat Grup Baru",
		})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Error(w, "Nama grup wajib diisi", http.StatusBadRequest)
		return
	}

	mu.Lock()
	store.Groups = append(store.Groups, Group{ID: store.NextGroupID, Name: name, CreatedAt: time.Now()})
	store.NextGroupID++
	err := saveStore()
	mu.Unlock()
	if err != nil {
		http.Error(w, "Gagal menyimpan grup", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func groupPathHandler(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 2 {
		http.NotFound(w, r)
		return
	}

	groupID, err := strconv.Atoi(parts[1])
	if err != nil {
		http.NotFound(w, r)
		return
	}

	switch {
	case len(parts) == 3 && parts[2] == "delete":
		deleteGroupHandler(w, r, groupID)
	case len(parts) == 4 && parts[2] == "expenses":
		expenseID, err := strconv.Atoi(parts[3])
		if err != nil {
			http.NotFound(w, r)
			return
		}
		showExpenseDetailHandler(w, r, groupID, expenseID)
	case len(parts) == 5 && parts[2] == "members" && parts[4] == "delete":
		memberID, err := strconv.Atoi(parts[3])
		if err != nil {
			http.NotFound(w, r)
			return
		}
		deleteMemberHandler(w, r, groupID, memberID)
	case len(parts) == 5 && parts[2] == "expenses" && parts[4] == "delete":
		expenseID, err := strconv.Atoi(parts[3])
		if err != nil {
			http.NotFound(w, r)
			return
		}
		deleteExpenseHandler(w, r, groupID, expenseID)
	case len(parts) == 3 && parts[2] == "members":
		addMemberHandler(w, r, groupID)
	case len(parts) == 3 && parts[2] == "expenses":
		addExpenseHandler(w, r, groupID)
	case len(parts) == 2:
		showGroupHandler(w, r, groupID)
	default:
		http.NotFound(w, r)
	}
}

func showExpenseDetailHandler(w http.ResponseWriter, r *http.Request, groupID, expenseID int) {
	mu.RLock()
	defer mu.RUnlock()

	group, ok := findGroup(groupID)
	if !ok {
		http.NotFound(w, r)
		return
	}

	var selected Expense
	found := false
	for _, expense := range store.Expenses {
		if expense.ID == expenseID && expense.GroupID == groupID {
			selected = expense
			found = true
			break
		}
	}
	if !found {
		http.NotFound(w, r)
		return
	}

	activeMembers := membersForGroup(groupID)
	allMembers := allMembersForGroup(groupID)
	nameByID := make(map[int]string, len(allMembers))
	for _, member := range allMembers {
		nameByID[member.ID] = member.Name
	}

	balances := calculateBalances(activeMembers, []Expense{selected}, groupID)
	render(w, []string{"templates/layout.html", "templates/expense-detail.html"}, ExpenseDetailData{
		Title:       selected.Description,
		Group:       group,
		Expense:     buildExpenseView(selected, nameByID),
		Balances:    balances,
		Settlements: calculateSettlements(balances),
	})
}

func buildExpenseView(expense Expense, nameByID map[int]string) ExpenseView {
	participantNames := []string{}
	shareViews := make([]ShareView, 0, len(expense.ParticipantIDs))
	feeShare := int64(0)
	feeRemainder := int64(0)
	if len(expense.ParticipantIDs) > 0 {
		feeShare = expense.Fee / int64(len(expense.ParticipantIDs))
		feeRemainder = expense.Fee % int64(len(expense.ParticipantIDs))
	}
	for index, id := range expense.ParticipantIDs {
		name, ok := nameByID[id]
		if !ok {
			continue
		}
		participantNames = append(participantNames, name)
		finalAmount := expense.Shares[id]
		baseAmount := expense.BaseAmounts[id]
		memberFee := feeShare
		if int64(index) < feeRemainder {
			memberFee++
		}
		if len(expense.Shares) == 0 {
			finalAmount = expense.Amount / int64(len(expense.ParticipantIDs))
			baseAmount = finalAmount
			memberFee = 0
		}
		shareViews = append(shareViews, ShareView{MemberName: name, BaseAmount: baseAmount, FeeAmount: memberFee, TotalAmount: finalAmount})
	}
	return ExpenseView{ID: expense.ID, Description: expense.Description, Amount: expense.Amount, Fee: expense.Fee, PayerName: nameByID[expense.PaidBy], ParticipantText: strings.Join(participantNames, ", "), Shares: shareViews, CreatedAt: expense.CreatedAt}
}

func deleteGroupHandler(w http.ResponseWriter, r *http.Request, groupID int) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	groups := make([]Group, 0, len(store.Groups))
	found := false
	for _, group := range store.Groups {
		if group.ID == groupID {
			found = true
			continue
		}
		groups = append(groups, group)
	}
	if !found {
		http.NotFound(w, r)
		return
	}

	members := make([]Member, 0, len(store.Members))
	for _, member := range store.Members {
		if member.GroupID != groupID {
			members = append(members, member)
		}
	}

	expenses := make([]Expense, 0, len(store.Expenses))
	for _, expense := range store.Expenses {
		if expense.GroupID != groupID {
			expenses = append(expenses, expense)
		}
	}

	store.Groups = groups
	store.Members = members
	store.Expenses = expenses
	if err := saveStore(); err != nil {
		http.Error(w, "Gagal menghapus grup", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func showGroupHandler(w http.ResponseWriter, r *http.Request, groupID int) {
	mu.RLock()
	defer mu.RUnlock()

	group, ok := findGroup(groupID)
	if !ok {
		http.NotFound(w, r)
		return
	}

	members := membersForGroup(groupID)
	allMembers := allMembersForGroup(groupID)
	nameByID := make(map[int]string, len(allMembers))
	for _, member := range allMembers {
		nameByID[member.ID] = member.Name
	}

	var total int64
	expenses := []ExpenseView{}
	for _, expense := range store.Expenses {
		if expense.GroupID != groupID {
			continue
		}
		total += expense.Amount
		participantNames := []string{}
		shareViews := make([]ShareView, 0, len(expense.ParticipantIDs))
		feeShare := int64(0)
		feeRemainder := int64(0)
		if len(expense.ParticipantIDs) > 0 {
			feeShare = expense.Fee / int64(len(expense.ParticipantIDs))
			feeRemainder = expense.Fee % int64(len(expense.ParticipantIDs))
		}
		for index, id := range expense.ParticipantIDs {
			if name, ok := nameByID[id]; ok {
				participantNames = append(participantNames, name)
				finalAmount := expense.Shares[id]
				baseAmount := expense.BaseAmounts[id]
				memberFee := feeShare
				if int64(index) < feeRemainder {
					memberFee++
				}
				if len(expense.Shares) == 0 {
					finalAmount = expense.Amount / int64(len(expense.ParticipantIDs))
					baseAmount = finalAmount
					memberFee = 0
				}
				shareViews = append(shareViews, ShareView{MemberName: name, BaseAmount: baseAmount, FeeAmount: memberFee, TotalAmount: finalAmount})
			}
		}
		expenses = append(expenses, ExpenseView{
			ID:              expense.ID,
			Description:     expense.Description,
			Amount:          expense.Amount,
			Fee:             expense.Fee,
			PayerName:       nameByID[expense.PaidBy],
			ParticipantText: strings.Join(participantNames, ", "),
			Shares:          shareViews,
			CreatedAt:       expense.CreatedAt,
		})
	}
	sort.Slice(expenses, func(i, j int) bool { return expenses[i].CreatedAt.After(expenses[j].CreatedAt) })

	// Anggota yang diarsipkan tidak lagi ditampilkan pada saldo atau saran pembayaran.
	// Riwayat pengeluarannya tetap bisa dibaca dari tabel sampai transaksi dihapus.
	balances := calculateBalances(members, store.Expenses, groupID)
	render(w, []string{"templates/layout.html", "templates/group-detail.html"}, GroupPageData{
		Title:       group.Name,
		Group:       group,
		Members:     members,
		Expenses:    expenses,
		Balances:    balances,
		Settlements: calculateSettlements(balances),
		Total:       total,
	})
}

func deleteExpenseHandler(w http.ResponseWriter, r *http.Request, groupID, expenseID int) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	filtered := make([]Expense, 0, len(store.Expenses))
	found := false
	for _, expense := range store.Expenses {
		if expense.ID == expenseID && expense.GroupID == groupID {
			found = true
			continue
		}
		filtered = append(filtered, expense)
	}
	if !found {
		http.NotFound(w, r)
		return
	}

	store.Expenses = filtered
	if err := saveStore(); err != nil {
		http.Error(w, "Gagal menghapus pengeluaran", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/groups/"+strconv.Itoa(groupID), http.StatusSeeOther)
}

func addMemberHandler(w http.ResponseWriter, r *http.Request, groupID int) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Error(w, "Nama anggota wajib diisi", http.StatusBadRequest)
		return
	}

	mu.Lock()
	if _, ok := findGroup(groupID); !ok {
		mu.Unlock()
		http.NotFound(w, r)
		return
	}
	store.Members = append(store.Members, Member{ID: store.NextMemberID, GroupID: groupID, Name: name})
	store.NextMemberID++
	err := saveStore()
	mu.Unlock()
	if err != nil {
		http.Error(w, "Gagal menyimpan anggota", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/groups/"+strconv.Itoa(groupID), http.StatusSeeOther)
}

func deleteMemberHandler(w http.ResponseWriter, r *http.Request, groupID, memberID int) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	memberExists := false
	for _, member := range store.Members {
		if member.ID == memberID && member.GroupID == groupID {
			memberExists = true
			break
		}
	}
	if !memberExists {
		http.NotFound(w, r)
		return
	}

	for index, member := range store.Members {
		if member.ID == memberID && member.GroupID == groupID {
			store.Members[index].Archived = true
			break
		}
	}

	if err := saveStore(); err != nil {
		http.Error(w, "Gagal menghapus anggota", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/groups/"+strconv.Itoa(groupID), http.StatusSeeOther)
}

func addExpenseHandler(w http.ResponseWriter, r *http.Request, groupID int) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	description := strings.TrimSpace(r.FormValue("description"))
	fee, feeErr := parseAmount(r.FormValue("fee"))
	paidBy, payerErr := strconv.Atoi(r.FormValue("paid_by"))
	if description == "" || feeErr != nil || fee < 0 || payerErr != nil {
		http.Error(w, "Data pengeluaran tidak valid", http.StatusBadRequest)
		return
	}

	mu.Lock()
	if _, ok := findGroup(groupID); !ok {
		mu.Unlock()
		http.NotFound(w, r)
		return
	}
	activeMembers := membersForGroup(groupID)
	if len(activeMembers) == 0 {
		mu.Unlock()
		http.Error(w, "Tambahkan minimal satu anggota terlebih dahulu", http.StatusBadRequest)
		return
	}
	validMember := make(map[int]bool, len(activeMembers))
	for _, member := range activeMembers {
		validMember[member.ID] = true
	}
	if !validMember[paidBy] {
		mu.Unlock()
		http.Error(w, "Pembayar tidak valid", http.StatusBadRequest)
		return
	}

	participantIDs := make([]int, 0, len(activeMembers))
	shares := make(map[int]int64, len(activeMembers))
	baseAmounts := make(map[int]int64, len(activeMembers))
	var subtotal int64
	for _, member := range activeMembers {
		baseAmount, err := parseAmount(r.FormValue("base_" + strconv.Itoa(member.ID)))
		if err != nil || baseAmount < 0 {
			mu.Unlock()
			http.Error(w, "Rincian nominal anggota tidak valid", http.StatusBadRequest)
			return
		}
		participantIDs = append(participantIDs, member.ID)
		shares[member.ID] = baseAmount
		baseAmounts[member.ID] = baseAmount
		subtotal += baseAmount
	}

	feeShare := fee / int64(len(activeMembers))
	feeRemainder := fee % int64(len(activeMembers))
	for index, member := range activeMembers {
		shares[member.ID] += feeShare
		if int64(index) < feeRemainder {
			shares[member.ID]++
		}
	}
	total := subtotal + fee

	store.Expenses = append(store.Expenses, Expense{
		ID:             store.NextExpenseID,
		GroupID:        groupID,
		Description:    description,
		Amount:         total,
		Fee:            fee,
		PaidBy:         paidBy,
		ParticipantIDs: participantIDs,
		Shares:         shares,
		BaseAmounts:    baseAmounts,
		CreatedAt:      time.Now(),
	})
	store.NextExpenseID++
	err := saveStore()
	mu.Unlock()
	if err != nil {
		http.Error(w, "Gagal menyimpan pengeluaran", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/groups/"+strconv.Itoa(groupID), http.StatusSeeOther)
}

func findGroup(id int) (Group, bool) {
	for _, group := range store.Groups {
		if group.ID == id {
			return group, true
		}
	}
	return Group{}, false
}

func membersForGroup(groupID int) []Member {
	result := []Member{}
	for _, member := range store.Members {
		if member.GroupID == groupID && !member.Archived {
			result = append(result, member)
		}
	}
	return result
}

func allMembersForGroup(groupID int) []Member {
	result := []Member{}
	for _, member := range store.Members {
		if member.GroupID == groupID {
			result = append(result, member)
		}
	}
	return result
}

func parseIDs(values []string) []int {
	result := []int{}
	for _, value := range values {
		if id, err := strconv.Atoi(value); err == nil {
			result = append(result, id)
		}
	}
	return result
}
