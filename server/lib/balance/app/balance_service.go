package app

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/mineamihai2001/balance/lib/balance/model"
	"github.com/mineamihai2001/balance/lib/balance/repo"
	budgetmodel "github.com/mineamihai2001/balance/lib/budget/model"
	txmodel "github.com/mineamihai2001/balance/lib/transaction/model"
	txrepo "github.com/mineamihai2001/balance/lib/transaction/repo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func EnrichGoal(g *model.Goal) {
	if g.TargetAmount > 0 {
		g.ProgressPercent = round2(math.Min((g.CurrentAmount/g.TargetAmount)*100.0, 100.0))
	}
	remaining := g.TargetAmount - g.CurrentAmount
	if remaining <= 0 || strings.TrimSpace(g.TargetDate) == "" {
		g.MonthlyRequired = 0
		return
	}
	target, err := time.Parse("2006-01", g.TargetDate)
	if err != nil {
		g.MonthlyRequired = 0
		return
	}
	now := time.Now().UTC()
	months := (target.Year()-now.Year())*12 + int(target.Month()-now.Month())
	if months < 1 {
		months = 1
	}
	g.MonthlyRequired = round2(remaining / float64(months))
}

func EnrichLoan(l *model.Loan) {
	if l.OriginalAmount > 0 {
		paid := l.OriginalAmount - l.RemainingBalance
		if paid < 0 {
			paid = 0
		}
		l.ProgressPercent = round2(math.Min((paid/l.OriginalAmount)*100.0, 100.0))
	}
}

func GetBalanceSheet(ctx context.Context, r *repo.BalanceRepository, hhID bson.ObjectID) (*model.BalanceSheet, error) {
	assets, err := r.ListAssets(ctx, hhID)
	if err != nil {
		return nil, err
	}
	goals, err := r.ListGoals(ctx, hhID)
	if err != nil {
		return nil, err
	}
	loans, err := r.ListLoans(ctx, hhID)
	if err != nil {
		return nil, err
	}
	insurances, err := r.ListInsurances(ctx, hhID)
	if err != nil {
		return nil, err
	}

	sheet := &model.BalanceSheet{
		Assets:     assets,
		Goals:      goals,
		Loans:      loans,
		Insurances: insurances,
	}

	for _, a := range assets {
		sheet.TotalAssets += a.Balance
	}
	for i := range sheet.Goals {
		EnrichGoal(&sheet.Goals[i])
		sheet.TotalGoalsSaved += sheet.Goals[i].CurrentAmount
	}
	for i := range sheet.Loans {
		EnrichLoan(&sheet.Loans[i])
		sheet.TotalDebt += sheet.Loans[i].RemainingBalance
		sheet.MonthlyDebtService += sheet.Loans[i].MonthlyInstallment
	}
	for _, ins := range insurances {
		if ins.Frequency == model.InsuranceAnnual {
			sheet.MonthlyInsurance += ins.PremiumAmount / 12.0
		} else {
			sheet.MonthlyInsurance += ins.PremiumAmount
		}
	}

	sheet.TotalAssets = round2(sheet.TotalAssets)
	sheet.TotalGoalsSaved = round2(sheet.TotalGoalsSaved)
	sheet.TotalBaniiMei = round2(sheet.TotalAssets + sheet.TotalGoalsSaved)
	sheet.TotalDebt = round2(sheet.TotalDebt)
	sheet.MonthlyDebtService = round2(sheet.MonthlyDebtService)
	sheet.MonthlyInsurance = round2(sheet.MonthlyInsurance)
	sheet.NetWorth = round2(sheet.TotalBaniiMei - sheet.TotalDebt)

	return sheet, nil
}

func ContributeToGoal(ctx context.Context, r *repo.BalanceRepository, tRepo *txrepo.TransactionRepository, hhID, goalID bson.ObjectID, amount float64) (*model.Goal, error) {
	goal, err := r.GetGoalByID(ctx, hhID, goalID)
	if err != nil {
		return nil, err
	}
	goal.CurrentAmount += amount
	if err := r.UpdateGoal(ctx, goal); err != nil {
		return nil, err
	}
	EnrichGoal(goal)

	now := time.Now().UTC()
	_ = tRepo.Create(ctx, &txmodel.Transaction{
		HouseholdID: hhID,
		Month:       now.Format("2006-01"),
		Date:        now,
		Title:       goal.Name,
		Amount:      amount,
		Type:        txmodel.TypeExpense,
		Category:    budgetmodel.CategorySavings,
		Scope:       budgetmodel.ScopeShared,
		Source:      txmodel.SourceManual,
		Icon:        goal.Icon,
	})

	return goal, nil
}

func PayLoanInstallment(ctx context.Context, r *repo.BalanceRepository, tRepo *txrepo.TransactionRepository, hhID, loanID bson.ObjectID, req model.PayLoanRequest) (*model.Loan, error) {
	loan, err := r.GetLoanByID(ctx, hhID, loanID)
	if err != nil {
		return nil, err
	}

	amt := req.Amount
	if amt <= 0 {
		amt = loan.MonthlyInstallment
	}
	loan.RemainingBalance -= amt
	if loan.RemainingBalance < 0 {
		loan.RemainingBalance = 0
	}
	if loan.RemainingMonths > 0 {
		loan.RemainingMonths--
	}

	if err := r.UpdateLoan(ctx, loan); err != nil {
		return nil, err
	}
	EnrichLoan(loan)

	now := time.Now().UTC()
	month := strings.TrimSpace(req.Month)
	if month == "" {
		month = now.Format("2006-01")
	}
	partnerID := req.PartnerID
	if partnerID == "" {
		partnerID = loan.AssignedPartnerID
	}
	_ = tRepo.Create(ctx, &txmodel.Transaction{
		HouseholdID: hhID,
		Month:       month,
		Date:        now,
		Title:       loan.Name,
		Amount:      amt,
		Type:        txmodel.TypeExpense,
		Category:    budgetmodel.CategoryNeeds,
		PartnerID:   partnerID,
		Scope:       budgetmodel.ScopeShared,
		Source:      txmodel.SourceManual,
		Icon:        "creditcard.fill",
	})

	return loan, nil
}
