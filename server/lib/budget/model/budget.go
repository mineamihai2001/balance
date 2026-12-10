package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Category string

const (
	CategoryNeeds   Category = "needs"
	CategoryWants   Category = "wants"
	CategorySavings Category = "savings"
)

type Scope string

const (
	ScopeShared   Scope = "shared"
	ScopePersonal Scope = "personal"
)

type FundingSource string

const (
	FundingAdvance      FundingSource = "advance"
	FundingSettlement   FundingSource = "settlement"
	FundingSalary       FundingSource = "salary"
	FundingMealVouchers FundingSource = "meal_vouchers"
	FundingAny          FundingSource = "any"
)

type IncomeKind string

const (
	IncomeAdvance      IncomeKind = "advance"
	IncomeSettlement   IncomeKind = "settlement"
	IncomeSalary       IncomeKind = "salary"
	IncomeMealVouchers IncomeKind = "meal_vouchers"
	IncomeBonus        IncomeKind = "bonus"
	IncomeOther        IncomeKind = "other"
)

type IncomeEntry struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	HouseholdID    bson.ObjectID `bson:"household_id" json:"householdId"`
	PartnerID      string        `bson:"partner_id" json:"partnerId"`
	Month          string        `bson:"month" json:"month"`
	Label          string        `bson:"label" json:"label"`
	Kind           IncomeKind    `bson:"kind" json:"kind"`
	PlannedAmount  float64       `bson:"planned_amount" json:"plannedAmount"`
	RealizedAmount float64       `bson:"realized_amount" json:"realizedAmount"`
	IsRecurring    bool          `bson:"is_recurring" json:"isRecurring"`
	CreatedAt      time.Time     `bson:"created_at" json:"createdAt"`
	UpdatedAt      time.Time     `bson:"updated_at" json:"updatedAt"`
}

type PlannedExpense struct {
	ID                bson.ObjectID `bson:"_id,omitempty" json:"id"`
	HouseholdID       bson.ObjectID `bson:"household_id" json:"householdId"`
	Month             string        `bson:"month" json:"month"`
	Title             string        `bson:"title" json:"title"`
	Category          Category      `bson:"category" json:"category"`
	Icon              string        `bson:"icon" json:"icon"`
	PlannedAmount     float64       `bson:"planned_amount" json:"plannedAmount"`
	PaidAmount        float64       `bson:"paid_amount" json:"paidAmount"`
	AssignedPartnerID string        `bson:"assigned_partner_id" json:"assignedPartnerId"`
	Scope             Scope         `bson:"scope" json:"scope"`
	FundingSource     FundingSource `bson:"funding_source" json:"fundingSource"`
	IsRecurring       bool          `bson:"is_recurring" json:"isRecurring"`
	LinkedGoalID      string        `bson:"linked_goal_id,omitempty" json:"linkedGoalId,omitempty"`
	LinkedLoanID      string        `bson:"linked_loan_id,omitempty" json:"linkedLoanId,omitempty"`
	Notes             string        `bson:"notes,omitempty" json:"notes,omitempty"`
	CreatedAt         time.Time     `bson:"created_at" json:"createdAt"`
	UpdatedAt         time.Time     `bson:"updated_at" json:"updatedAt"`
}

type UpsertIncomeRequest struct {
	PartnerID      string     `json:"partnerId" binding:"required"`
	Month          string     `json:"month" binding:"required"`
	Label          string     `json:"label" binding:"required"`
	Kind           IncomeKind `json:"kind"`
	PlannedAmount  float64    `json:"plannedAmount"`
	RealizedAmount float64    `json:"realizedAmount"`
	IsRecurring    bool       `json:"isRecurring"`
}

type CreateExpenseRequest struct {
	Month             string        `json:"month" binding:"required"`
	Title             string        `json:"title" binding:"required"`
	Category          Category      `json:"category" binding:"required"`
	Icon              string        `json:"icon"`
	PlannedAmount     float64       `json:"plannedAmount" binding:"required,gt=0"`
	PaidAmount        float64       `json:"paidAmount"`
	AssignedPartnerID string        `json:"assignedPartnerId" binding:"required"`
	Scope             Scope         `json:"scope"`
	FundingSource     FundingSource `json:"fundingSource"`
	IsRecurring       bool          `json:"isRecurring"`
	LinkedGoalID      string        `json:"linkedGoalId"`
	LinkedLoanID      string        `json:"linkedLoanId"`
	Notes             string        `json:"notes"`
}

type UpdateExpenseRequest struct {
	Title             string        `json:"title"`
	Category          Category      `json:"category"`
	Icon              string        `json:"icon"`
	PlannedAmount     float64       `json:"plannedAmount"`
	PaidAmount        float64       `json:"paidAmount"`
	AssignedPartnerID string        `json:"assignedPartnerId"`
	Scope             Scope         `json:"scope"`
	FundingSource     FundingSource `json:"fundingSource"`
	IsRecurring       *bool         `json:"isRecurring"`
	LinkedGoalID      string        `json:"linkedGoalId"`
	LinkedLoanID      string        `json:"linkedLoanId"`
	Notes             string        `json:"notes"`
}

type PayExpenseRequest struct {
	Amount float64 `json:"amount"`
	Mode   string  `json:"mode"` // "add" (default) or "set"
}

type RolloverRequest struct {
	FromMonth string `json:"fromMonth"`
	ToMonth   string `json:"toMonth" binding:"required"`
}

type CategorySummary struct {
	Category          Category `json:"category"`
	TargetPercent     float64  `json:"targetPercent"`
	TargetAmount      float64  `json:"targetAmount"`
	PlannedAmount     float64  `json:"plannedAmount"`
	RealizedAmount    float64  `json:"realizedAmount"`
	SharedPlanned     float64  `json:"sharedPlanned"`
	SharedRealized    float64  `json:"sharedRealized"`
	PercentOfRealized float64  `json:"percentOfRealized"`
	PercentOfPlanned  float64  `json:"percentOfPlanned"`
}

type PartnerBudgetSummary struct {
	PartnerID       string  `json:"partnerId"`
	PartnerName     string  `json:"partnerName"`
	AvatarColor     string  `json:"avatarColor"`
	IncomePlanned   float64 `json:"incomePlanned"`
	IncomeRealized  float64 `json:"incomeRealized"`
	MealVouchers    float64 `json:"mealVouchers"`
	ExpensesPlanned float64 `json:"expensesPlanned"`
	ExpensesPaid    float64 `json:"expensesPaid"`
	SharedAllocated float64 `json:"sharedAllocated"`
	SharedPaid      float64 `json:"sharedPaid"`
}

type PartnerContribution struct {
	PartnerID         string  `json:"partnerId"`
	PartnerName       string  `json:"partnerName"`
	SharedPaid        float64 `json:"sharedPaid"`
	SharedPlanned     float64 `json:"sharedPlanned"`
	EqualFairShare    float64 `json:"equalFairShare"`
	IncomeShareRatio  float64 `json:"incomeShareRatio"`
	ProportionalShare float64 `json:"proportionalShare"`
	NetBalanceEqual   float64 `json:"netBalanceEqual"`
}

type CoupleSettlement struct {
	TotalSharedPlanned   float64               `json:"totalSharedPlanned"`
	TotalSharedPaid      float64               `json:"totalSharedPaid"`
	EqualSplitPerPartner float64               `json:"equalSplitPerPartner"`
	PartnerContributions []PartnerContribution `json:"partnerContributions"`
	FromPartnerID        string                `json:"fromPartnerId,omitempty"`
	FromPartnerName      string                `json:"fromPartnerName,omitempty"`
	ToPartnerID          string                `json:"toPartnerId,omitempty"`
	ToPartnerName        string                `json:"toPartnerName,omitempty"`
	TransferAmount       float64               `json:"transferAmount"`
	SummaryRO            string                `json:"summaryRo"`
	SummaryEN            string                `json:"summaryEn"`
}

type MonthlyDashboard struct {
	Month                 string                 `json:"month"`
	Incomes               []IncomeEntry          `json:"incomes"`
	Expenses              []PlannedExpense       `json:"expenses"`
	PartnerSummaries      []PartnerBudgetSummary `json:"partnerSummaries"`
	CategoryBreakdown     []CategorySummary      `json:"categoryBreakdown"`
	TotalIncomePlanned    float64                `json:"totalIncomePlanned"`
	TotalIncomeRealized   float64                `json:"totalIncomeRealized"`
	MealVouchersPlanned   float64                `json:"mealVouchersPlanned"`
	MealVouchersRealized  float64                `json:"mealVouchersRealized"`
	TotalExpensesPlanned  float64                `json:"totalExpensesPlanned"`
	TotalExpensesRealized float64                `json:"totalExpensesRealized"`
	RemainingPlanned      float64                `json:"remainingPlanned"`
	RemainingRealized     float64                `json:"remainingRealized"`
	Settlement            CoupleSettlement       `json:"settlement"`
}

type MonthStatSummary struct {
	Month                 string            `json:"month"`
	TotalIncomePlanned    float64           `json:"totalIncomePlanned"`
	TotalIncomeRealized   float64           `json:"totalIncomeRealized"`
	TotalExpensesPlanned  float64           `json:"totalExpensesPlanned"`
	TotalExpensesRealized float64           `json:"totalExpensesRealized"`
	CategoryBreakdown     []CategorySummary `json:"categoryBreakdown"`
}

type CoupleScore struct {
	Score                  int     `json:"score"`
	LabelRO                string  `json:"labelRo"`
	LabelEN                string  `json:"labelEn"`
	SavingsRateScore       int     `json:"savingsRateScore"`
	BudgetConsistencyScore int     `json:"budgetConsistencyScore"`
	GoalsProgressScore     int     `json:"goalsProgressScore"`
	EmergencyFundScore     int     `json:"emergencyFundScore"`
	ActualSavingsRate      float64 `json:"actualSavingsRate"`
	EmergencyMonthsCovered float64 `json:"emergencyMonthsCovered"`
}

type StatsResponse struct {
	CurrentMonth   MonthlyDashboard   `json:"currentMonth"`
	PreviousMonths []MonthStatSummary `json:"previousMonths"`
	CoupleScore    CoupleScore        `json:"coupleScore"`
}
