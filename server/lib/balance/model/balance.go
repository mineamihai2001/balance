package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type AssetKind string

const (
	AssetBank       AssetKind = "bank"
	AssetCash       AssetKind = "cash"
	AssetDeposit    AssetKind = "deposit"
	AssetInvestment AssetKind = "investment"
)

type Asset struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	HouseholdID    bson.ObjectID `bson:"household_id" json:"householdId"`
	Name           string        `bson:"name" json:"name"`
	Kind           AssetKind     `bson:"kind" json:"kind"`
	Balance        float64       `bson:"balance" json:"balance"`
	Institution    string        `bson:"institution,omitempty" json:"institution,omitempty"`
	OwnerPartnerID string        `bson:"owner_partner_id,omitempty" json:"ownerPartnerId,omitempty"`
	Icon           string        `bson:"icon" json:"icon"`
	UpdatedAt      time.Time     `bson:"updated_at" json:"updatedAt"`
}

type Goal struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	HouseholdID     bson.ObjectID `bson:"household_id" json:"householdId"`
	Name            string        `bson:"name" json:"name"`
	Icon            string        `bson:"icon" json:"icon"`
	CurrentAmount   float64       `bson:"current_amount" json:"currentAmount"`
	TargetAmount    float64       `bson:"target_amount" json:"targetAmount"`
	TargetDate      string        `bson:"target_date,omitempty" json:"targetDate,omitempty"` // YYYY-MM
	IsEmergencyFund bool          `bson:"is_emergency_fund" json:"isEmergencyFund"`
	MonthlyRequired float64       `bson:"-" json:"monthlyRequired"`
	ProgressPercent float64       `bson:"-" json:"progressPercent"`
	UpdatedAt       time.Time     `bson:"updated_at" json:"updatedAt"`
}

type Loan struct {
	ID                 bson.ObjectID `bson:"_id,omitempty" json:"id"`
	HouseholdID        bson.ObjectID `bson:"household_id" json:"householdId"`
	Name               string        `bson:"name" json:"name"`
	Lender             string        `bson:"lender,omitempty" json:"lender,omitempty"`
	OriginalAmount     float64       `bson:"original_amount" json:"originalAmount"`
	RemainingBalance   float64       `bson:"remaining_balance" json:"remainingBalance"`
	MonthlyInstallment float64       `bson:"monthly_installment" json:"monthlyInstallment"`
	InterestRate       float64       `bson:"interest_rate" json:"interestRate"`
	RemainingMonths    int           `bson:"remaining_months" json:"remainingMonths"`
	AssignedPartnerID  string        `bson:"assigned_partner_id,omitempty" json:"assignedPartnerId,omitempty"`
	DueDay             int           `bson:"due_day" json:"dueDay"`
	ProgressPercent    float64       `bson:"-" json:"progressPercent"`
	UpdatedAt          time.Time     `bson:"updated_at" json:"updatedAt"`
}

type InsuranceFrequency string

const (
	InsuranceMonthly InsuranceFrequency = "monthly"
	InsuranceAnnual  InsuranceFrequency = "annual"
)

type Insurance struct {
	ID             bson.ObjectID      `bson:"_id,omitempty" json:"id"`
	HouseholdID    bson.ObjectID      `bson:"household_id" json:"householdId"`
	Name           string             `bson:"name" json:"name"`
	Kind           string             `bson:"kind" json:"kind"` // life, health, home, auto, travel, other
	Provider       string             `bson:"provider" json:"provider"`
	InsuredPerson  string             `bson:"insured_person" json:"insuredPerson"`
	CoverageAmount float64            `bson:"coverage_amount" json:"coverageAmount"`
	PremiumAmount  float64            `bson:"premium_amount" json:"premiumAmount"`
	Frequency      InsuranceFrequency `bson:"frequency" json:"frequency"`
	RenewalDate    string             `bson:"renewal_date" json:"renewalDate"` // YYYY-MM-DD
	UpdatedAt      time.Time          `bson:"updated_at" json:"updatedAt"`
}

type ContributeGoalRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

type PayLoanRequest struct {
	Amount    float64 `json:"amount"` // defaults to MonthlyInstallment if 0
	PartnerID string  `json:"partnerId"`
	Month     string  `json:"month"`
}

type BalanceSheet struct {
	TotalAssets        float64     `json:"totalAssets"`
	TotalGoalsSaved    float64     `json:"totalGoalsSaved"`
	TotalBaniiMei      float64     `json:"totalBaniiMei"`
	TotalDebt          float64     `json:"totalDebt"`
	MonthlyDebtService float64     `json:"monthlyDebtService"`
	MonthlyInsurance   float64     `json:"monthlyInsurance"`
	NetWorth           float64     `json:"netWorth"`
	Assets             []Asset     `json:"assets"`
	Goals              []Goal      `json:"goals"`
	Loans              []Loan      `json:"loans"`
	Insurances         []Insurance `json:"insurances"`
}
