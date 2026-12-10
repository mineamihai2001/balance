package app

import (
	"testing"

	balancemodel "github.com/mineamihai2001/balance/lib/balance/model"
	"github.com/mineamihai2001/balance/lib/budget/model"
	hhmodel "github.com/mineamihai2001/balance/lib/household/model"
)

func TestComputeMonthlyDashboardAndSettlement(t *testing.T) {
	hh := &hhmodel.Household{
		Mode:     hhmodel.ModeCouple,
		Currency: "lei",
		Partners: []hhmodel.Partner{
			{ID: "p1", Name: "Alex", IsPrimary: true},
			{ID: "p2", Name: "Andreea", IsPrimary: false},
		},
	}

	incomes := []model.IncomeEntry{
		{PartnerID: "p1", Label: "Salariu", Kind: model.IncomeSalary, PlannedAmount: 8000, RealizedAmount: 8000},
		{PartnerID: "p1", Label: "Bonuri", Kind: model.IncomeMealVouchers, PlannedAmount: 800, RealizedAmount: 800},
		{PartnerID: "p2", Label: "Avans", Kind: model.IncomeAdvance, PlannedAmount: 4000, RealizedAmount: 4000},
		{PartnerID: "p2", Label: "Lichidare", Kind: model.IncomeSettlement, PlannedAmount: 4200, RealizedAmount: 4200},
	}

	expenses := []model.PlannedExpense{
		{Title: "Chirie", Category: model.CategoryNeeds, PlannedAmount: 2500, PaidAmount: 2500, AssignedPartnerID: "p2", Scope: model.ScopeShared},
		{Title: "Alimente", Category: model.CategoryNeeds, PlannedAmount: 1500, PaidAmount: 1500, AssignedPartnerID: "p1", Scope: model.ScopeShared},
		{Title: "Vacanta", Category: model.CategoryWants, PlannedAmount: 1000, PaidAmount: 1000, AssignedPartnerID: "p1", Scope: model.ScopePersonal},
		{Title: "Fond de urgenta", Category: model.CategorySavings, PlannedAmount: 3400, PaidAmount: 3400, AssignedPartnerID: "p2", Scope: model.ScopeShared},
	}

	dash := ComputeMonthlyDashboard("2026-11", hh, incomes, expenses)

	if dash.TotalIncomePlanned != 17000 {
		t.Fatalf("expected planned income 17000, got %.2f", dash.TotalIncomePlanned)
	}
	if dash.MealVouchersRealized != 800 {
		t.Fatalf("expected meal vouchers 800, got %.2f", dash.MealVouchersRealized)
	}
	if dash.TotalExpensesRealized != 8400 {
		t.Fatalf("expected realized expenses 8400, got %.2f", dash.TotalExpensesRealized)
	}

	// Shared paid: p2 paid 2500 + 3400 = 5900; p1 paid 1500. Total shared = 7400, equal split = 3700.
	// Alex (p1) owes Andreea (p2) 2200 lei.
	if dash.Settlement.TotalSharedPaid != 7400 {
		t.Fatalf("expected total shared paid 7400, got %.2f", dash.Settlement.TotalSharedPaid)
	}
	if dash.Settlement.FromPartnerID != "p1" || dash.Settlement.ToPartnerID != "p2" || dash.Settlement.TransferAmount != 2200 {
		t.Fatalf("unexpected settlement: %+v", dash.Settlement)
	}

	if len(dash.CategoryBreakdown) != 3 {
		t.Fatalf("expected 3 categories, got %d", len(dash.CategoryBreakdown))
	}
	// 50% of 17000 = 8500 target for Needs.
	if dash.CategoryBreakdown[0].TargetAmount != 8500 {
		t.Fatalf("expected Needs target 8500, got %.2f", dash.CategoryBreakdown[0].TargetAmount)
	}
}

func TestComputeCoupleScore(t *testing.T) {
	dash := model.MonthlyDashboard{
		TotalIncomeRealized:   10000,
		TotalExpensesPlanned:  8000,
		TotalExpensesRealized: 7500,
		CategoryBreakdown: []model.CategorySummary{
			{Category: model.CategoryNeeds, PlannedAmount: 4000},
			{Category: model.CategoryWants, PlannedAmount: 2000},
			{Category: model.CategorySavings, PlannedAmount: 2000, RealizedAmount: 2000},
		},
	}
	goals := []balancemodel.Goal{
		{Name: "Fond de urgență", CurrentAmount: 24000, TargetAmount: 24000, IsEmergencyFund: true},
	}

	score := ComputeCoupleScore(dash, goals)
	// Savings rate 20% -> 30pts, consistency <= 1.0 -> 25pts, goals 100% -> 25pts, emergency 24000/4000 = 6 months -> 20pts => 100
	if score.Score != 100 {
		t.Fatalf("expected perfect score 100, got %d (%+v)", score.Score, score)
	}
}
