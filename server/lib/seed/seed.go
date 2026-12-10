package seed

import (
	"context"
	"time"

	balancemodel "github.com/mineamihai2001/balance/lib/balance/model"
	balancerepo "github.com/mineamihai2001/balance/lib/balance/repo"
	budgetmodel "github.com/mineamihai2001/balance/lib/budget/model"
	budgetrepo "github.com/mineamihai2001/balance/lib/budget/repo"
	hhmodel "github.com/mineamihai2001/balance/lib/household/model"
	txmodel "github.com/mineamihai2001/balance/lib/transaction/model"
	txrepo "github.com/mineamihai2001/balance/lib/transaction/repo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// SeedDemoHousehold populates realistic Doibani demo data for the current and previous month.
func SeedDemoHousehold(ctx context.Context, client *mongo.Client, hh *hhmodel.Household) error {
	bRepo := budgetrepo.NewBudgetRepository(client)
	balRepo := balancerepo.NewBalanceRepository(client)
	tRepo := txrepo.NewTransactionRepository(client)

	now := time.Now().UTC()
	curMonth := now.Format("2006-01")
	prevMonth := now.AddDate(0, -1, 0).Format("2006-01")

	p1ID := "partner-1"
	p2ID := "partner-2"
	if len(hh.Partners) > 0 {
		p1ID = hh.Partners[0].ID
	}
	if len(hh.Partners) > 1 {
		p2ID = hh.Partners[1].ID
	} else {
		p2ID = p1ID
	}

	// Goals
	emergencyGoal := &balancemodel.Goal{
		HouseholdID:     hh.ID,
		Name:            "Fond de urgență",
		Icon:            "shield.lefthalf.filled",
		CurrentAmount:   23000,
		TargetAmount:    40000,
		TargetDate:      now.AddDate(0, 8, 0).Format("2006-01"),
		IsEmergencyFund: true,
	}
	aptGoal := &balancemodel.Goal{
		HouseholdID:   hh.ID,
		Name:          "Avans apartament",
		Icon:          "building.2.fill",
		CurrentAmount: 57500,
		TargetAmount:  100000,
		TargetDate:    now.AddDate(1, 2, 0).Format("2006-01"),
	}
	vacGoal := &balancemodel.Goal{
		HouseholdID:   hh.ID,
		Name:          "Vacanță în Grecia",
		Icon:          "airplane",
		CurrentAmount: 4200,
		TargetAmount:  8000,
		TargetDate:    now.AddDate(0, 6, 0).Format("2006-01"),
	}
	for _, g := range []*balancemodel.Goal{emergencyGoal, aptGoal, vacGoal} {
		if err := balRepo.CreateGoal(ctx, g); err != nil {
			return err
		}
	}

	// Assets
	assets := []*balancemodel.Asset{
		{HouseholdID: hh.ID, Name: "Cont economii ING", Kind: balancemodel.AssetDeposit, Balance: 42500, Institution: "ING Bank", OwnerPartnerID: p1ID, Icon: "banknote"},
		{HouseholdID: hh.ID, Name: "Cont curent BT", Kind: balancemodel.AssetBank, Balance: 14800, Institution: "Banca Transilvania", OwnerPartnerID: p2ID, Icon: "creditcard"},
		{HouseholdID: hh.ID, Name: "Portofoliu ETF S&P 500", Kind: balancemodel.AssetInvestment, Balance: 27400, Institution: "XTB", OwnerPartnerID: p1ID, Icon: "chart.line.uptrend.xyaxis"},
	}
	for _, a := range assets {
		if err := balRepo.CreateAsset(ctx, a); err != nil {
			return err
		}
	}

	// Loans
	autoLoan := &balancemodel.Loan{
		HouseholdID:        hh.ID,
		Name:               "Credit Auto",
		Lender:             "BCR",
		OriginalAmount:     65000,
		RemainingBalance:   38400,
		MonthlyInstallment: 1350,
		InterestRate:       6.9,
		RemainingMonths:    31,
		AssignedPartnerID:  p1ID,
		DueDay:             15,
	}
	if err := balRepo.CreateLoan(ctx, autoLoan); err != nil {
		return err
	}

	// Insurances
	insurances := []*balancemodel.Insurance{
		{
			HouseholdID:    hh.ID,
			Name:           "CASCO + RCA",
			Kind:           "auto",
			Provider:       "Allianz-Țiriac",
			InsuredPerson:  "Gospodărie",
			CoverageAmount: 85000,
			PremiumAmount:  3200,
			Frequency:      balancemodel.InsuranceAnnual,
			RenewalDate:    now.AddDate(0, 4, 12).Format("2006-01-02"),
		},
		{
			HouseholdID:    hh.ID,
			Name:           "Asigurare de viață",
			Kind:           "life",
			Provider:       "NN Asigurări",
			InsuredPerson:  "Alex & Andreea",
			CoverageAmount: 250000,
			PremiumAmount:  280,
			Frequency:      balancemodel.InsuranceMonthly,
			RenewalDate:    now.AddDate(0, 1, 5).Format("2006-01-02"),
		},
	}
	for _, ins := range insurances {
		if err := balRepo.CreateInsurance(ctx, ins); err != nil {
			return err
		}
	}

	// Seed Current & Previous Month Incomes
	seedMonth := func(month string, factor float64) error {
		incomes := []*budgetmodel.IncomeEntry{
			{HouseholdID: hh.ID, PartnerID: p2ID, Month: month, Label: "Avans", Kind: budgetmodel.IncomeAdvance, PlannedAmount: 3850, RealizedAmount: 3510 * factor, IsRecurring: true},
			{HouseholdID: hh.ID, PartnerID: p2ID, Month: month, Label: "Lichidare", Kind: budgetmodel.IncomeSettlement, PlannedAmount: 4550, RealizedAmount: 3250 * factor, IsRecurring: true},
			{HouseholdID: hh.ID, PartnerID: p2ID, Month: month, Label: "Bonuri de masă", Kind: budgetmodel.IncomeMealVouchers, PlannedAmount: 600, RealizedAmount: 600, IsRecurring: true},
			{HouseholdID: hh.ID, PartnerID: p1ID, Month: month, Label: "Salariu", Kind: budgetmodel.IncomeSalary, PlannedAmount: 8020, RealizedAmount: 5985 * factor, IsRecurring: true},
			{HouseholdID: hh.ID, PartnerID: p1ID, Month: month, Label: "Bonuri de masă", Kind: budgetmodel.IncomeMealVouchers, PlannedAmount: 780, RealizedAmount: 780, IsRecurring: true},
		}
		for _, inc := range incomes {
			if err := bRepo.CreateIncome(ctx, inc); err != nil {
				return err
			}
		}

		expenses := []*budgetmodel.PlannedExpense{
			{HouseholdID: hh.ID, Month: month, Title: "Chirie apartament", Category: budgetmodel.CategoryNeeds, Icon: "house.fill", PlannedAmount: 2450, PaidAmount: 2450, AssignedPartnerID: p2ID, Scope: budgetmodel.ScopeShared, FundingSource: budgetmodel.FundingSettlement, IsRecurring: true},
			{HouseholdID: hh.ID, Month: month, Title: "Alimente", Category: budgetmodel.CategoryNeeds, Icon: "cart.fill", PlannedAmount: 1650, PaidAmount: 1220, AssignedPartnerID: p1ID, Scope: budgetmodel.ScopeShared, FundingSource: budgetmodel.FundingMealVouchers, IsRecurring: true},
			{HouseholdID: hh.ID, Month: month, Title: "Combustibil", Category: budgetmodel.CategoryNeeds, Icon: "car.fill", PlannedAmount: 650, PaidAmount: 480, AssignedPartnerID: p1ID, Scope: budgetmodel.ScopeShared, FundingSource: budgetmodel.FundingSalary, IsRecurring: true},
			{HouseholdID: hh.ID, Month: month, Title: "Rată auto", Category: budgetmodel.CategoryNeeds, Icon: "creditcard.fill", PlannedAmount: 1350, PaidAmount: 1350, AssignedPartnerID: p1ID, Scope: budgetmodel.ScopeShared, FundingSource: budgetmodel.FundingSalary, IsRecurring: true, LinkedLoanID: autoLoan.ID.Hex()},
			{HouseholdID: hh.ID, Month: month, Title: "Utilități & Internet", Category: budgetmodel.CategoryNeeds, Icon: "bolt.fill", PlannedAmount: 620, PaidAmount: 620, AssignedPartnerID: p2ID, Scope: budgetmodel.ScopeShared, FundingSource: budgetmodel.FundingAdvance, IsRecurring: true},
			{HouseholdID: hh.ID, Month: month, Title: "Ieșiri în oraș", Category: budgetmodel.CategoryWants, Icon: "fork.knife", PlannedAmount: 1200, PaidAmount: 925, AssignedPartnerID: p2ID, Scope: budgetmodel.ScopeShared, FundingSource: budgetmodel.FundingAdvance, IsRecurring: true},
			{HouseholdID: hh.ID, Month: month, Title: "Abonamente & Streaming", Category: budgetmodel.CategoryWants, Icon: "tv.fill", PlannedAmount: 220, PaidAmount: 220, AssignedPartnerID: p1ID, Scope: budgetmodel.ScopeShared, FundingSource: budgetmodel.FundingSalary, IsRecurring: true},
			{HouseholdID: hh.ID, Month: month, Title: "Sală & Hobby", Category: budgetmodel.CategoryWants, Icon: "figure.run", PlannedAmount: 650, PaidAmount: 450, AssignedPartnerID: p1ID, Scope: budgetmodel.ScopePersonal, FundingSource: budgetmodel.FundingSalary, IsRecurring: true},
			{HouseholdID: hh.ID, Month: month, Title: "Fond de urgență", Category: budgetmodel.CategorySavings, Icon: "shield.lefthalf.filled", PlannedAmount: 1500, PaidAmount: 1500, AssignedPartnerID: p2ID, Scope: budgetmodel.ScopeShared, FundingSource: budgetmodel.FundingSettlement, IsRecurring: true, LinkedGoalID: emergencyGoal.ID.Hex()},
			{HouseholdID: hh.ID, Month: month, Title: "Avans apartament", Category: budgetmodel.CategorySavings, Icon: "building.2.fill", PlannedAmount: 1850, PaidAmount: 1150, AssignedPartnerID: p1ID, Scope: budgetmodel.ScopeShared, FundingSource: budgetmodel.FundingSalary, IsRecurring: true, LinkedGoalID: aptGoal.ID.Hex()},
		}
		for _, exp := range expenses {
			if err := bRepo.CreateExpense(ctx, exp); err != nil {
				return err
			}
			if exp.PaidAmount > 0 && month == curMonth {
				_ = tRepo.Create(ctx, &txmodel.Transaction{
					HouseholdID:      hh.ID,
					Month:            month,
					Date:             now.AddDate(0, 0, -2),
					Title:            exp.Title,
					Amount:           exp.PaidAmount,
					Type:             txmodel.TypeExpense,
					Category:         exp.Category,
					PartnerID:        exp.AssignedPartnerID,
					Scope:            exp.Scope,
					PlannedExpenseID: exp.ID.Hex(),
					Source:           txmodel.SourceManual,
					Icon:             exp.Icon,
				})
			}
		}
		return nil
	}

	if err := seedMonth(prevMonth, 1.0); err != nil {
		return err
	}
	if err := seedMonth(curMonth, 1.0); err != nil {
		return err
	}

	_ = bson.NilObjectID
	return nil
}
