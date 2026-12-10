package app

import (
	"fmt"
	"math"

	balancemodel "github.com/mineamihai2001/balance/lib/balance/model"
	"github.com/mineamihai2001/balance/lib/budget/model"
	hhmodel "github.com/mineamihai2001/balance/lib/household/model"
)

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// ComputeMonthlyDashboard aggregates incomes, planned/paid expenses, 50/30/20 breakdown, and couple settlement.
func ComputeMonthlyDashboard(month string, hh *hhmodel.Household, incomes []model.IncomeEntry, expenses []model.PlannedExpense) model.MonthlyDashboard {
	dash := model.MonthlyDashboard{
		Month:    month,
		Incomes:  incomes,
		Expenses: expenses,
	}

	partnerIdx := make(map[string]int, len(hh.Partners))
	for i, p := range hh.Partners {
		partnerIdx[p.ID] = i
		dash.PartnerSummaries = append(dash.PartnerSummaries, model.PartnerBudgetSummary{
			PartnerID:   p.ID,
			PartnerName: p.Name,
			AvatarColor: p.AvatarColor,
		})
	}

	for _, inc := range incomes {
		dash.TotalIncomePlanned += inc.PlannedAmount
		dash.TotalIncomeRealized += inc.RealizedAmount
		if inc.Kind == model.IncomeMealVouchers {
			dash.MealVouchersPlanned += inc.PlannedAmount
			dash.MealVouchersRealized += inc.RealizedAmount
		}
		if idx, ok := partnerIdx[inc.PartnerID]; ok {
			dash.PartnerSummaries[idx].IncomePlanned += inc.PlannedAmount
			dash.PartnerSummaries[idx].IncomeRealized += inc.RealizedAmount
			if inc.Kind == model.IncomeMealVouchers {
				dash.PartnerSummaries[idx].MealVouchers += inc.RealizedAmount
			}
		}
	}

	catMap := map[model.Category]*model.CategorySummary{
		model.CategoryNeeds:   {Category: model.CategoryNeeds, TargetPercent: 50},
		model.CategoryWants:   {Category: model.CategoryWants, TargetPercent: 30},
		model.CategorySavings: {Category: model.CategorySavings, TargetPercent: 20},
	}

	var totalSharedPlanned, totalSharedPaid float64
	for _, exp := range expenses {
		dash.TotalExpensesPlanned += exp.PlannedAmount
		dash.TotalExpensesRealized += exp.PaidAmount

		if cs, ok := catMap[exp.Category]; ok {
			cs.PlannedAmount += exp.PlannedAmount
			cs.RealizedAmount += exp.PaidAmount
			if exp.Scope == model.ScopeShared {
				cs.SharedPlanned += exp.PlannedAmount
				cs.SharedRealized += exp.PaidAmount
			}
		}

		if exp.Scope == model.ScopeShared {
			totalSharedPlanned += exp.PlannedAmount
			totalSharedPaid += exp.PaidAmount
		}

		if idx, ok := partnerIdx[exp.AssignedPartnerID]; ok {
			dash.PartnerSummaries[idx].ExpensesPlanned += exp.PlannedAmount
			dash.PartnerSummaries[idx].ExpensesPaid += exp.PaidAmount
			if exp.Scope == model.ScopeShared {
				dash.PartnerSummaries[idx].SharedAllocated += exp.PlannedAmount
				dash.PartnerSummaries[idx].SharedPaid += exp.PaidAmount
			}
		}
	}

	incomeBasis := dash.TotalIncomePlanned
	if incomeBasis <= 0 {
		incomeBasis = dash.TotalIncomeRealized
	}

	orderedCats := []model.Category{model.CategoryNeeds, model.CategoryWants, model.CategorySavings}
	for _, cat := range orderedCats {
		cs := catMap[cat]
		cs.TargetAmount = round2(incomeBasis * (cs.TargetPercent / 100.0))
		if dash.TotalExpensesRealized > 0 {
			cs.PercentOfRealized = round2((cs.RealizedAmount / dash.TotalExpensesRealized) * 100.0)
		}
		if dash.TotalExpensesPlanned > 0 {
			cs.PercentOfPlanned = round2((cs.PlannedAmount / dash.TotalExpensesPlanned) * 100.0)
		}
		dash.CategoryBreakdown = append(dash.CategoryBreakdown, *cs)
	}

	dash.RemainingPlanned = round2(dash.TotalIncomePlanned - dash.TotalExpensesPlanned)
	dash.RemainingRealized = round2(dash.TotalIncomeRealized - dash.TotalExpensesRealized)
	dash.Settlement = ComputeSettlement(dash.PartnerSummaries, totalSharedPlanned, totalSharedPaid, hh.Currency)

	return dash
}

// ComputeSettlement computes 50/50 and income-proportional shared expense settlement for couples.
func ComputeSettlement(partners []model.PartnerBudgetSummary, totalSharedPlanned, totalSharedPaid float64, currency string) model.CoupleSettlement {
	if currency == "" {
		currency = "lei"
	}
	s := model.CoupleSettlement{
		TotalSharedPlanned: round2(totalSharedPlanned),
		TotalSharedPaid:    round2(totalSharedPaid),
	}

	if len(partners) == 0 {
		s.SummaryRO = "Nicio cheltuială comună încă."
		s.SummaryEN = "No shared expenses yet."
		return s
	}

	if len(partners) == 1 {
		p := partners[0]
		s.EqualSplitPerPartner = round2(totalSharedPaid)
		s.PartnerContributions = []model.PartnerContribution{
			{
				PartnerID:         p.PartnerID,
				PartnerName:       p.PartnerName,
				SharedPaid:        round2(p.SharedPaid),
				SharedPlanned:     round2(p.SharedAllocated),
				EqualFairShare:    round2(totalSharedPaid),
				IncomeShareRatio:  1,
				ProportionalShare: round2(totalSharedPaid),
				NetBalanceEqual:   0,
			},
		}
		s.SummaryRO = "Cont individual — toate cheltuielile îți aparțin."
		s.SummaryEN = "Single account — all expenses belong to you."
		return s
	}

	equalShare := totalSharedPaid / float64(len(partners))
	s.EqualSplitPerPartner = round2(equalShare)

	var totalIncome float64
	for _, p := range partners {
		inc := p.IncomeRealized
		if inc <= 0 {
			inc = p.IncomePlanned
		}
		totalIncome += inc
	}

	for _, p := range partners {
		inc := p.IncomeRealized
		if inc <= 0 {
			inc = p.IncomePlanned
		}
		ratio := 1.0 / float64(len(partners))
		if totalIncome > 0 {
			ratio = inc / totalIncome
		}
		s.PartnerContributions = append(s.PartnerContributions, model.PartnerContribution{
			PartnerID:         p.PartnerID,
			PartnerName:       p.PartnerName,
			SharedPaid:        round2(p.SharedPaid),
			SharedPlanned:     round2(p.SharedAllocated),
			EqualFairShare:    round2(equalShare),
			IncomeShareRatio:  round2(ratio),
			ProportionalShare: round2(totalSharedPaid * ratio),
			NetBalanceEqual:   round2(p.SharedPaid - equalShare),
		})
	}

	// Find largest debtor and creditor (standard 2-partner settlement).
	p0 := s.PartnerContributions[0]
	p1 := s.PartnerContributions[1]
	diff := round2(p0.NetBalanceEqual)

	switch {
	case diff > 0.5:
		s.FromPartnerID = p1.PartnerID
		s.FromPartnerName = p1.PartnerName
		s.ToPartnerID = p0.PartnerID
		s.ToPartnerName = p0.PartnerName
		s.TransferAmount = diff
		s.SummaryRO = fmt.Sprintf("%s îi datorează lui %s %.0f %s", p1.PartnerName, p0.PartnerName, diff, currency)
		s.SummaryEN = fmt.Sprintf("%s owes %s %.0f %s", p1.PartnerName, p0.PartnerName, diff, currency)
	case diff < -0.5:
		amt := round2(-diff)
		s.FromPartnerID = p0.PartnerID
		s.FromPartnerName = p0.PartnerName
		s.ToPartnerID = p1.PartnerID
		s.ToPartnerName = p1.PartnerName
		s.TransferAmount = amt
		s.SummaryRO = fmt.Sprintf("%s îi datorează lui %s %.0f %s", p0.PartnerName, p1.PartnerName, amt, currency)
		s.SummaryEN = fmt.Sprintf("%s owes %s %.0f %s", p0.PartnerName, p1.PartnerName, amt, currency)
	default:
		s.TransferAmount = 0
		s.SummaryRO = "Sunteți la zi cu cheltuielile comune."
		s.SummaryEN = "You are settled up on shared expenses."
	}

	return s
}

// ComputeCoupleScore evaluates 0-100 financial health across savings rate, budget consistency, goals, and emergency fund.
func ComputeCoupleScore(current model.MonthlyDashboard, goals []balancemodel.Goal) model.CoupleScore {
	score := model.CoupleScore{}

	// 1. Savings rate score (0..30) — target 20% of income.
	var savingsRealized float64
	var needsPlanned float64
	for _, c := range current.CategoryBreakdown {
		if c.Category == model.CategorySavings {
			savingsRealized = c.RealizedAmount
		}
		if c.Category == model.CategoryNeeds {
			needsPlanned = c.PlannedAmount
		}
	}
	incomeBasis := current.TotalIncomeRealized
	if incomeBasis <= 0 {
		incomeBasis = current.TotalIncomePlanned
	}
	if incomeBasis > 0 {
		rate := (savingsRealized / incomeBasis) * 100.0
		score.ActualSavingsRate = round2(rate)
		pts := int(math.Round(math.Min(rate/20.0, 1.0) * 30.0))
		score.SavingsRateScore = pts
	}

	// 2. Budget consistency score (0..25) — realized expenses <= planned expenses.
	if current.TotalExpensesPlanned > 0 {
		ratio := current.TotalExpensesRealized / current.TotalExpensesPlanned
		switch {
		case ratio <= 1.0 && ratio >= 0.4:
			score.BudgetConsistencyScore = 25
		case ratio < 0.4:
			score.BudgetConsistencyScore = 18
		case ratio <= 1.15:
			score.BudgetConsistencyScore = 15
		default:
			score.BudgetConsistencyScore = 8
		}
	} else {
		score.BudgetConsistencyScore = 12
	}

	// 3. Goals progress score (0..25).
	if len(goals) > 0 {
		var sumPct float64
		for _, g := range goals {
			if g.TargetAmount > 0 {
				sumPct += math.Min(g.CurrentAmount/g.TargetAmount, 1.0)
			}
		}
		avg := sumPct / float64(len(goals))
		score.GoalsProgressScore = int(math.Round(avg * 25.0))
	}

	// 4. Emergency fund coverage score (0..20) — target 6 months of Needs.
	var emergencySaved float64
	for _, g := range goals {
		if g.IsEmergencyFund {
			emergencySaved += g.CurrentAmount
		}
	}
	if needsPlanned > 0 {
		months := emergencySaved / needsPlanned
		score.EmergencyMonthsCovered = round2(months)
		score.EmergencyFundScore = int(math.Round(math.Min(months/6.0, 1.0) * 20.0))
	} else if emergencySaved > 0 {
		score.EmergencyFundScore = 10
	}

	score.Score = score.SavingsRateScore + score.BudgetConsistencyScore + score.GoalsProgressScore + score.EmergencyFundScore
	switch {
	case score.Score >= 80:
		score.LabelRO = "Excelent"
		score.LabelEN = "Excellent"
	case score.Score >= 60:
		score.LabelRO = "Foarte bine"
		score.LabelEN = "Very Good"
	case score.Score >= 40:
		score.LabelRO = "În creștere"
		score.LabelEN = "Growing"
	default:
		score.LabelRO = "La început"
		score.LabelEN = "Getting Started"
	}

	return score
}
