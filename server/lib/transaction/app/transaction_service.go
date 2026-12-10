package app

import (
	"context"
	"encoding/csv"
	"strconv"
	"strings"
	"time"

	budgetmodel "github.com/mineamihai2001/balance/lib/budget/model"
	budgetrepo "github.com/mineamihai2001/balance/lib/budget/repo"
	"github.com/mineamihai2001/balance/lib/httputil"
	"github.com/mineamihai2001/balance/lib/transaction/model"
	"github.com/mineamihai2001/balance/lib/transaction/repo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func CreateTransaction(ctx context.Context, tRepo *repo.TransactionRepository, bRepo *budgetrepo.BudgetRepository, hhID bson.ObjectID, req model.CreateTransactionRequest) (*model.Transaction, error) {
	now := time.Now().UTC()
	txDate := now
	if strings.TrimSpace(req.Date) != "" {
		if parsed, err := time.Parse(time.RFC3339, req.Date); err == nil {
			txDate = parsed
		} else if parsed, err := time.Parse("2006-01-02", req.Date); err == nil {
			txDate = parsed
		}
	}

	month := strings.TrimSpace(req.Month)
	if month == "" {
		month = txDate.Format("2006-01")
	}

	txType := req.Type
	if txType == "" {
		txType = model.TypeExpense
	}
	scope := req.Scope
	if scope == "" {
		scope = budgetmodel.ScopeShared
	}
	source := req.Source
	if source == "" {
		source = model.SourceManual
	}
	icon := strings.TrimSpace(req.Icon)
	if icon == "" {
		icon = "banknote"
	}

	tx := &model.Transaction{
		HouseholdID:      hhID,
		Month:            month,
		Date:             txDate,
		Title:            strings.TrimSpace(req.Title),
		Amount:           req.Amount,
		Type:             txType,
		Category:         req.Category,
		PartnerID:        req.PartnerID,
		Scope:            scope,
		PlannedExpenseID: req.PlannedExpenseID,
		Source:           source,
		BankName:         req.BankName,
		Icon:             icon,
		Notes:            req.Notes,
	}
	if err := tRepo.Create(ctx, tx); err != nil {
		return nil, err
	}

	if req.PlannedExpenseID != "" && txType == model.TypeExpense {
		if expID, err := httputil.ParseObjectID(req.PlannedExpenseID); err == nil {
			if exp, err := bRepo.GetExpenseByID(ctx, hhID, expID); err == nil {
				exp.PaidAmount += req.Amount
				_ = bRepo.UpdateExpense(ctx, exp)
			}
		}
	}

	return tx, nil
}

func ImportCSV(ctx context.Context, tRepo *repo.TransactionRepository, hhID bson.ObjectID, req model.ImportCSVRequest) ([]model.Transaction, error) {
	reader := csv.NewReader(strings.NewReader(req.CSV))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, httputil.ErrValidation
	}

	imported := make([]model.Transaction, 0)
	now := time.Now().UTC()
	defaultMonth := strings.TrimSpace(req.Month)
	if defaultMonth == "" {
		defaultMonth = now.Format("2006-01")
	}

	for i, row := range rows {
		if len(row) < 3 {
			continue
		}
		// Skip header row if detected.
		if i == 0 && (strings.Contains(strings.ToLower(row[0]), "date") || strings.Contains(strings.ToLower(row[1]), "title")) {
			continue
		}

		dt := now
		if parsed, err := time.Parse("2006-01-02", strings.TrimSpace(row[0])); err == nil {
			dt = parsed
		}
		title := strings.TrimSpace(row[1])
		amtStr := strings.ReplaceAll(strings.TrimSpace(row[2]), ",", ".")
		amt, err := strconv.ParseFloat(amtStr, 64)
		if err != nil || amt == 0 || title == "" {
			continue
		}
		if amt < 0 {
			amt = -amt
		}

		cat := budgetmodel.CategoryNeeds
		if len(row) > 3 {
			switch strings.ToLower(strings.TrimSpace(row[3])) {
			case "wants", "dorinte", "dorințe":
				cat = budgetmodel.CategoryWants
			case "savings", "economii":
				cat = budgetmodel.CategorySavings
			}
		}

		tx := model.Transaction{
			HouseholdID: hhID,
			Month:       dt.Format("2006-01"),
			Date:        dt,
			Title:       title,
			Amount:      amt,
			Type:        model.TypeExpense,
			Category:    cat,
			PartnerID:   req.PartnerID,
			Scope:       budgetmodel.ScopeShared,
			Source:      model.SourceCSVImport,
			BankName:    req.BankName,
			Icon:        "doc.text.fill",
		}
		if req.Month != "" {
			tx.Month = defaultMonth
		}
		if err := tRepo.Create(ctx, &tx); err == nil {
			imported = append(imported, tx)
		}
	}

	return imported, nil
}

// SyncBankMock simulates read-only Open Banking transaction import for Romanian banks.
func SyncBankMock(ctx context.Context, tRepo *repo.TransactionRepository, hhID bson.ObjectID, req model.SyncBankMockRequest) ([]model.Transaction, error) {
	now := time.Now().UTC()
	month := strings.TrimSpace(req.Month)
	if month == "" {
		month = now.Format("2006-01")
	}

	samples := []struct {
		Title    string
		Amount   float64
		Category budgetmodel.Category
		Icon     string
	}{
		{Title: "Mega Image (" + req.BankName + ")", Amount: 148.50, Category: budgetmodel.CategoryNeeds, Icon: "cart.fill"},
		{Title: "OMV Petrom (" + req.BankName + ")", Amount: 260.00, Category: budgetmodel.CategoryNeeds, Icon: "car.fill"},
		{Title: "Cafenea 5 to go (" + req.BankName + ")", Amount: 32.00, Category: budgetmodel.CategoryWants, Icon: "cup.and.saucer.fill"},
	}

	created := make([]model.Transaction, 0, len(samples))
	for idx, s := range samples {
		tx := model.Transaction{
			HouseholdID: hhID,
			Month:       month,
			Date:        now.Add(time.Duration(-idx*12) * time.Hour),
			Title:       s.Title,
			Amount:      s.Amount,
			Type:        model.TypeExpense,
			Category:    s.Category,
			PartnerID:   req.PartnerID,
			Scope:       budgetmodel.ScopeShared,
			Source:      model.SourceBankSync,
			BankName:    req.BankName,
			Icon:        s.Icon,
		}
		if err := tRepo.Create(ctx, &tx); err == nil {
			created = append(created, tx)
		}
	}
	return created, nil
}
