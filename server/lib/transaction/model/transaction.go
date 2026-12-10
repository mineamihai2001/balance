package model

import (
	"time"

	budgetmodel "github.com/mineamihai2001/balance/lib/budget/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type TransactionType string

const (
	TypeExpense TransactionType = "expense"
	TypeIncome  TransactionType = "income"
)

type TransactionSource string

const (
	SourceManual    TransactionSource = "manual"
	SourceCSVImport TransactionSource = "csv_import"
	SourceBankSync  TransactionSource = "bank_sync"
)

type Transaction struct {
	ID               bson.ObjectID        `bson:"_id,omitempty" json:"id"`
	HouseholdID      bson.ObjectID        `bson:"household_id" json:"householdId"`
	Month            string               `bson:"month" json:"month"`
	Date             time.Time            `bson:"date" json:"date"`
	Title            string               `bson:"title" json:"title"`
	Amount           float64              `bson:"amount" json:"amount"`
	Type             TransactionType      `bson:"type" json:"type"`
	Category         budgetmodel.Category `bson:"category" json:"category"`
	PartnerID        string               `bson:"partner_id" json:"partnerId"`
	Scope            budgetmodel.Scope    `bson:"scope" json:"scope"`
	PlannedExpenseID string               `bson:"planned_expense_id,omitempty" json:"plannedExpenseId,omitempty"`
	Source           TransactionSource    `bson:"source" json:"source"`
	BankName         string               `bson:"bank_name,omitempty" json:"bankName,omitempty"`
	Icon             string               `bson:"icon" json:"icon"`
	Notes            string               `bson:"notes,omitempty" json:"notes,omitempty"`
	CreatedAt        time.Time            `bson:"created_at" json:"createdAt"`
}

type CreateTransactionRequest struct {
	Month            string               `json:"month"`
	Date             string               `json:"date"` // RFC3339 or YYYY-MM-DD
	Title            string               `json:"title" binding:"required"`
	Amount           float64              `json:"amount" binding:"required,gt=0"`
	Type             TransactionType      `json:"type"`
	Category         budgetmodel.Category `json:"category" binding:"required"`
	PartnerID        string               `json:"partnerId"`
	Scope            budgetmodel.Scope    `json:"scope"`
	PlannedExpenseID string               `json:"plannedExpenseId"`
	Source           TransactionSource    `json:"source"`
	BankName         string               `json:"bankName"`
	Icon             string               `json:"icon"`
	Notes            string               `json:"notes"`
}

type ImportCSVRequest struct {
	CSV       string `json:"csv" binding:"required"`
	PartnerID string `json:"partnerId"`
	BankName  string `json:"bankName"`
	Month     string `json:"month"`
}

type SyncBankMockRequest struct {
	BankName  string `json:"bankName" binding:"required"`
	PartnerID string `json:"partnerId"`
	Month     string `json:"month"`
}
