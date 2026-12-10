package app

import (
	"context"
	"sort"
	"strings"
	"time"

	balancerepo "github.com/mineamihai2001/balance/lib/balance/repo"
	"github.com/mineamihai2001/balance/lib/budget/model"
	"github.com/mineamihai2001/balance/lib/budget/repo"
	hhrepo "github.com/mineamihai2001/balance/lib/household/repo"
	"github.com/mineamihai2001/balance/lib/httputil"
	txmodel "github.com/mineamihai2001/balance/lib/transaction/model"
	txrepo "github.com/mineamihai2001/balance/lib/transaction/repo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func normalizeMonth(month string) string {
	m := strings.TrimSpace(month)
	if m == "" {
		return time.Now().UTC().Format("2006-01")
	}
	return m
}

func GetDashboard(ctx context.Context, bRepo *repo.BudgetRepository, hhRepo *hhrepo.HouseholdRepository, hhID bson.ObjectID, month string) (*model.MonthlyDashboard, error) {
	month = normalizeMonth(month)
	hh, err := hhRepo.GetByID(ctx, hhID)
	if err != nil {
		return nil, err
	}
	incomes, err := bRepo.ListIncomesByMonth(ctx, hhID, month)
	if err != nil {
		return nil, err
	}
	expenses, err := bRepo.ListExpensesByMonth(ctx, hhID, month)
	if err != nil {
		return nil, err
	}
	dash := ComputeMonthlyDashboard(month, hh, incomes, expenses)
	return &dash, nil
}

func CreateIncome(ctx context.Context, bRepo *repo.BudgetRepository, hhID bson.ObjectID, req model.UpsertIncomeRequest) (*model.IncomeEntry, error) {
	kind := req.Kind
	if kind == "" {
		kind = model.IncomeSalary
	}
	item := &model.IncomeEntry{
		HouseholdID:    hhID,
		PartnerID:      req.PartnerID,
		Month:          normalizeMonth(req.Month),
		Label:          strings.TrimSpace(req.Label),
		Kind:           kind,
		PlannedAmount:  req.PlannedAmount,
		RealizedAmount: req.RealizedAmount,
		IsRecurring:    req.IsRecurring,
	}
	if err := bRepo.CreateIncome(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func UpdateIncome(ctx context.Context, bRepo *repo.BudgetRepository, hhID, id bson.ObjectID, req model.UpsertIncomeRequest) (*model.IncomeEntry, error) {
	existing, err := bRepo.GetIncomeByID(ctx, hhID, id)
	if err != nil {
		return nil, err
	}
	if req.PartnerID != "" {
		existing.PartnerID = req.PartnerID
	}
	if req.Month != "" {
		existing.Month = req.Month
	}
	if strings.TrimSpace(req.Label) != "" {
		existing.Label = strings.TrimSpace(req.Label)
	}
	if req.Kind != "" {
		existing.Kind = req.Kind
	}
	existing.PlannedAmount = req.PlannedAmount
	existing.RealizedAmount = req.RealizedAmount
	existing.IsRecurring = req.IsRecurring

	if err := bRepo.UpdateIncome(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func DeleteIncome(ctx context.Context, bRepo *repo.BudgetRepository, hhID, id bson.ObjectID) error {
	return bRepo.DeleteIncome(ctx, hhID, id)
}

func CreateExpense(ctx context.Context, bRepo *repo.BudgetRepository, hhID bson.ObjectID, req model.CreateExpenseRequest) (*model.PlannedExpense, error) {
	scope := req.Scope
	if scope != model.ScopePersonal && scope != model.ScopeShared {
		scope = model.ScopeShared
	}
	source := req.FundingSource
	if source == "" {
		source = model.FundingAny
	}
	icon := strings.TrimSpace(req.Icon)
	if icon == "" {
		icon = "cart.fill"
	}
	item := &model.PlannedExpense{
		HouseholdID:       hhID,
		Month:             normalizeMonth(req.Month),
		Title:             strings.TrimSpace(req.Title),
		Category:          req.Category,
		Icon:              icon,
		PlannedAmount:     req.PlannedAmount,
		PaidAmount:        req.PaidAmount,
		AssignedPartnerID: req.AssignedPartnerID,
		Scope:             scope,
		FundingSource:     source,
		IsRecurring:       req.IsRecurring,
		LinkedGoalID:      req.LinkedGoalID,
		LinkedLoanID:      req.LinkedLoanID,
		Notes:             req.Notes,
	}
	if err := bRepo.CreateExpense(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func UpdateExpense(ctx context.Context, bRepo *repo.BudgetRepository, hhID, id bson.ObjectID, req model.UpdateExpenseRequest) (*model.PlannedExpense, error) {
	existing, err := bRepo.GetExpenseByID(ctx, hhID, id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Title) != "" {
		existing.Title = strings.TrimSpace(req.Title)
	}
	if req.Category != "" {
		existing.Category = req.Category
	}
	if strings.TrimSpace(req.Icon) != "" {
		existing.Icon = strings.TrimSpace(req.Icon)
	}
	if req.PlannedAmount > 0 {
		existing.PlannedAmount = req.PlannedAmount
	}
	if req.PaidAmount >= 0 {
		existing.PaidAmount = req.PaidAmount
	}
	if req.AssignedPartnerID != "" {
		existing.AssignedPartnerID = req.AssignedPartnerID
	}
	if req.Scope != "" {
		existing.Scope = req.Scope
	}
	if req.FundingSource != "" {
		existing.FundingSource = req.FundingSource
	}
	if req.IsRecurring != nil {
		existing.IsRecurring = *req.IsRecurring
	}
	if req.LinkedGoalID != "" {
		existing.LinkedGoalID = req.LinkedGoalID
	}
	if req.LinkedLoanID != "" {
		existing.LinkedLoanID = req.LinkedLoanID
	}
	if req.Notes != "" {
		existing.Notes = req.Notes
	}

	if err := bRepo.UpdateExpense(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func DeleteExpense(ctx context.Context, bRepo *repo.BudgetRepository, hhID, id bson.ObjectID) error {
	return bRepo.DeleteExpense(ctx, hhID, id)
}

// PayExpense records a partial or full payment, logs a transaction, and updates any linked goal or loan.
func PayExpense(
	ctx context.Context,
	bRepo *repo.BudgetRepository,
	tRepo *txrepo.TransactionRepository,
	balRepo *balancerepo.BalanceRepository,
	hhID, id bson.ObjectID,
	req model.PayExpenseRequest,
) (*model.PlannedExpense, error) {
	exp, err := bRepo.GetExpenseByID(ctx, hhID, id)
	if err != nil {
		return nil, err
	}

	prevPaid := exp.PaidAmount
	if req.Mode == "set" {
		exp.PaidAmount = req.Amount
	} else {
		exp.PaidAmount += req.Amount
	}
	if err := bRepo.UpdateExpense(ctx, exp); err != nil {
		return nil, err
	}

	delta := exp.PaidAmount - prevPaid
	if delta > 0 {
		_ = tRepo.Create(ctx, &txmodel.Transaction{
			HouseholdID:      hhID,
			Month:            exp.Month,
			Date:             time.Now().UTC(),
			Title:            exp.Title,
			Amount:           delta,
			Type:             txmodel.TypeExpense,
			Category:         exp.Category,
			PartnerID:        exp.AssignedPartnerID,
			Scope:            exp.Scope,
			PlannedExpenseID: exp.ID.Hex(),
			Source:           txmodel.SourceManual,
			Icon:             exp.Icon,
		})

		if exp.LinkedGoalID != "" {
			if goalID, err := httputil.ParseObjectID(exp.LinkedGoalID); err == nil {
				if goal, err := balRepo.GetGoalByID(ctx, hhID, goalID); err == nil {
					goal.CurrentAmount += delta
					_ = balRepo.UpdateGoal(ctx, goal)
				}
			}
		}

		if exp.LinkedLoanID != "" {
			if loanID, err := httputil.ParseObjectID(exp.LinkedLoanID); err == nil {
				if loan, err := balRepo.GetLoanByID(ctx, hhID, loanID); err == nil {
					loan.RemainingBalance -= delta
					if loan.RemainingBalance < 0 {
						loan.RemainingBalance = 0
					}
					if loan.RemainingMonths > 0 && delta >= loan.MonthlyInstallment*0.9 {
						loan.RemainingMonths--
					}
					_ = balRepo.UpdateLoan(ctx, loan)
				}
			}
		}
	}

	return exp, nil
}

// RolloverMonth copies recurring incomes and planned expenses from fromMonth into toMonth.
func RolloverMonth(ctx context.Context, bRepo *repo.BudgetRepository, hhID bson.ObjectID, req model.RolloverRequest) (int, error) {
	toMonth := normalizeMonth(req.ToMonth)
	fromMonth := strings.TrimSpace(req.FromMonth)
	if fromMonth == "" {
		t, err := time.Parse("2006-01", toMonth)
		if err != nil {
			return 0, httputil.ErrValidation
		}
		fromMonth = t.AddDate(0, -1, 0).Format("2006-01")
	}

	srcIncomes, err := bRepo.ListIncomesByMonth(ctx, hhID, fromMonth)
	if err != nil {
		return 0, err
	}
	dstIncomes, err := bRepo.ListIncomesByMonth(ctx, hhID, toMonth)
	if err != nil {
		return 0, err
	}
	existingInc := map[string]bool{}
	for _, inc := range dstIncomes {
		existingInc[inc.PartnerID+":"+strings.ToLower(inc.Label)] = true
	}

	copied := 0
	for _, inc := range srcIncomes {
		if !inc.IsRecurring {
			continue
		}
		key := inc.PartnerID + ":" + strings.ToLower(inc.Label)
		if existingInc[key] {
			continue
		}
		err := bRepo.CreateIncome(ctx, &model.IncomeEntry{
			HouseholdID:    hhID,
			PartnerID:      inc.PartnerID,
			Month:          toMonth,
			Label:          inc.Label,
			Kind:           inc.Kind,
			PlannedAmount:  inc.PlannedAmount,
			RealizedAmount: 0,
			IsRecurring:    true,
		})
		if err == nil {
			copied++
		}
	}

	srcExpenses, err := bRepo.ListExpensesByMonth(ctx, hhID, fromMonth)
	if err != nil {
		return 0, err
	}
	dstExpenses, err := bRepo.ListExpensesByMonth(ctx, hhID, toMonth)
	if err != nil {
		return 0, err
	}
	existingExp := map[string]bool{}
	for _, exp := range dstExpenses {
		existingExp[exp.AssignedPartnerID+":"+strings.ToLower(exp.Title)] = true
	}

	for _, exp := range srcExpenses {
		if !exp.IsRecurring {
			continue
		}
		key := exp.AssignedPartnerID + ":" + strings.ToLower(exp.Title)
		if existingExp[key] {
			continue
		}
		err := bRepo.CreateExpense(ctx, &model.PlannedExpense{
			HouseholdID:       hhID,
			Month:             toMonth,
			Title:             exp.Title,
			Category:          exp.Category,
			Icon:              exp.Icon,
			PlannedAmount:     exp.PlannedAmount,
			PaidAmount:        0,
			AssignedPartnerID: exp.AssignedPartnerID,
			Scope:             exp.Scope,
			FundingSource:     exp.FundingSource,
			IsRecurring:       true,
			LinkedGoalID:      exp.LinkedGoalID,
			LinkedLoanID:      exp.LinkedLoanID,
		})
		if err == nil {
			copied++
		}
	}

	return copied, nil
}

func GetStats(ctx context.Context, bRepo *repo.BudgetRepository, hhRepo *hhrepo.HouseholdRepository, balRepo *balancerepo.BalanceRepository, hhID bson.ObjectID, currentMonth string) (*model.StatsResponse, error) {
	currentMonth = normalizeMonth(currentMonth)
	hh, err := hhRepo.GetByID(ctx, hhID)
	if err != nil {
		return nil, err
	}

	currentDash, err := GetDashboard(ctx, bRepo, hhRepo, hhID, currentMonth)
	if err != nil {
		return nil, err
	}

	months, err := bRepo.ListDistinctMonths(ctx, hhID)
	if err != nil {
		return nil, err
	}
	sort.Sort(sort.Reverse(sort.StringSlice(months)))

	prevSummaries := make([]model.MonthStatSummary, 0)
	for _, m := range months {
		if m == currentMonth {
			continue
		}
		incomes, _ := bRepo.ListIncomesByMonth(ctx, hhID, m)
		expenses, _ := bRepo.ListExpensesByMonth(ctx, hhID, m)
		d := ComputeMonthlyDashboard(m, hh, incomes, expenses)
		prevSummaries = append(prevSummaries, model.MonthStatSummary{
			Month:                 m,
			TotalIncomePlanned:    d.TotalIncomePlanned,
			TotalIncomeRealized:   d.TotalIncomeRealized,
			TotalExpensesPlanned:  d.TotalExpensesPlanned,
			TotalExpensesRealized: d.TotalExpensesRealized,
			CategoryBreakdown:     d.CategoryBreakdown,
		})
	}

	goals, err := balRepo.ListGoals(ctx, hhID)
	if err != nil {
		return nil, err
	}

	score := ComputeCoupleScore(*currentDash, goals)
	return &model.StatsResponse{
		CurrentMonth:   *currentDash,
		PreviousMonths: prevSummaries,
		CoupleScore:    score,
	}, nil
}
