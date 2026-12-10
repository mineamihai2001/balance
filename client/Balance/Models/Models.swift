import Foundation

enum HouseholdMode: String, Codable, CaseIterable {
    case single
    case couple
}

enum BudgetCategory: String, Codable, CaseIterable, Identifiable {
    case needs
    case wants
    case savings

    var id: String { rawValue }
}

enum ExpenseScope: String, Codable, CaseIterable {
    case shared
    case personal
}

enum FundingSource: String, Codable, CaseIterable {
    case advance
    case settlement
    case salary
    case mealVouchers = "meal_vouchers"
    case any
}

enum IncomeKind: String, Codable, CaseIterable {
    case advance
    case settlement
    case salary
    case mealVouchers = "meal_vouchers"
    case bonus
    case other
}

struct Partner: Codable, Identifiable, Equatable {
    var id: String
    var userId: String?
    var name: String
    var avatarColor: String
    var isPrimary: Bool
}

struct Household: Codable, Identifiable {
    var id: String
    var name: String
    var mode: HouseholdMode
    var currency: String
    var inviteCode: String
    var partners: [Partner]
}

struct User: Codable, Identifiable {
    var id: String
    var email: String
    var name: String
    var avatarColor: String
    var language: String
    var householdId: String
}

struct AuthResponse: Codable {
    var token: String?
    var user: User?
    var household: Household?
}

struct IncomeEntry: Codable, Identifiable {
    var id: String
    var householdId: String
    var partnerId: String
    var month: String
    var label: String
    var kind: IncomeKind
    var plannedAmount: Double
    var realizedAmount: Double
    var isRecurring: Bool
}

struct PlannedExpense: Codable, Identifiable {
    var id: String
    var householdId: String
    var month: String
    var title: String
    var category: BudgetCategory
    var icon: String
    var plannedAmount: Double
    var paidAmount: Double
    var assignedPartnerId: String
    var scope: ExpenseScope
    var fundingSource: FundingSource
    var isRecurring: Bool
    var linkedGoalId: String?
    var linkedLoanId: String?
    var notes: String?

    var progressRatio: Double {
        guard plannedAmount > 0 else { return 0 }
        return min(paidAmount / plannedAmount, 1.0)
    }

    var isFullyPaid: Bool {
        plannedAmount > 0 && paidAmount >= plannedAmount - 0.01
    }

    var isPartiallyPaid: Bool {
        paidAmount > 0 && !isFullyPaid
    }
}

struct CategorySummary: Codable, Identifiable {
    var id: String { category.rawValue }
    var category: BudgetCategory
    var targetPercent: Double
    var targetAmount: Double
    var plannedAmount: Double
    var realizedAmount: Double
    var sharedPlanned: Double
    var sharedRealized: Double
    var percentOfRealized: Double
    var percentOfPlanned: Double
}

struct PartnerBudgetSummary: Codable, Identifiable {
    var id: String { partnerId }
    var partnerId: String
    var partnerName: String
    var avatarColor: String
    var incomePlanned: Double
    var incomeRealized: Double
    var mealVouchers: Double
    var expensesPlanned: Double
    var expensesPaid: Double
    var sharedAllocated: Double
    var sharedPaid: Double
}

struct PartnerContribution: Codable, Identifiable {
    var id: String { partnerId }
    var partnerId: String
    var partnerName: String
    var sharedPaid: Double
    var sharedPlanned: Double
    var equalFairShare: Double
    var incomeShareRatio: Double
    var proportionalShare: Double
    var netBalanceEqual: Double
}

struct CoupleSettlement: Codable {
    var totalSharedPlanned: Double
    var totalSharedPaid: Double
    var equalSplitPerPartner: Double
    var partnerContributions: [PartnerContribution]
    var fromPartnerId: String?
    var fromPartnerName: String?
    var toPartnerId: String?
    var toPartnerName: String?
    var transferAmount: Double
    var summaryRo: String
    var summaryEn: String
}

struct MonthlyDashboard: Codable {
    var month: String
    var incomes: [IncomeEntry]
    var expenses: [PlannedExpense]
    var partnerSummaries: [PartnerBudgetSummary]
    var categoryBreakdown: [CategorySummary]
    var totalIncomePlanned: Double
    var totalIncomeRealized: Double
    var mealVouchersPlanned: Double
    var mealVouchersRealized: Double
    var totalExpensesPlanned: Double
    var totalExpensesRealized: Double
    var remainingPlanned: Double
    var remainingRealized: Double
    var settlement: CoupleSettlement
}

struct MonthStatSummary: Codable, Identifiable {
    var id: String { month }
    var month: String
    var totalIncomePlanned: Double
    var totalIncomeRealized: Double
    var totalExpensesPlanned: Double
    var totalExpensesRealized: Double
    var categoryBreakdown: [CategorySummary]
}

struct CoupleScore: Codable {
    var score: Int
    var labelRo: String
    var labelEn: String
    var savingsRateScore: Int
    var budgetConsistencyScore: Int
    var goalsProgressScore: Int
    var emergencyFundScore: Int
    var actualSavingsRate: Double
    var emergencyMonthsCovered: Double
}

struct StatsResponse: Codable {
    var currentMonth: MonthlyDashboard
    var previousMonths: [MonthStatSummary]
    var coupleScore: CoupleScore
}

// Balance Sheet Models
enum AssetKind: String, Codable, CaseIterable {
    case bank
    case cash
    case deposit
    case investment
}

struct Asset: Codable, Identifiable {
    var id: String
    var householdId: String
    var name: String
    var kind: AssetKind
    var balance: Double
    var institution: String?
    var ownerPartnerId: String?
    var icon: String
}

struct Goal: Codable, Identifiable {
    var id: String
    var householdId: String
    var name: String
    var icon: String
    var currentAmount: Double
    var targetAmount: Double
    var targetDate: String?
    var isEmergencyFund: Bool
    var monthlyRequired: Double
    var progressPercent: Double
}

struct Loan: Codable, Identifiable {
    var id: String
    var householdId: String
    var name: String
    var lender: String?
    var originalAmount: Double
    var remainingBalance: Double
    var monthlyInstallment: Double
    var interestRate: Double
    var remainingMonths: Int
    var assignedPartnerId: String?
    var dueDay: Int
    var progressPercent: Double
}

enum InsuranceFrequency: String, Codable, CaseIterable {
    case monthly
    case annual
}

struct Insurance: Codable, Identifiable {
    var id: String
    var householdId: String
    var name: String
    var kind: String
    var provider: String
    var insuredPerson: String
    var coverageAmount: Double
    var premiumAmount: Double
    var frequency: InsuranceFrequency
    var renewalDate: String
}

struct BalanceSheet: Codable {
    var totalAssets: Double
    var totalGoalsSaved: Double
    var totalBaniiMei: Double
    var totalDebt: Double
    var monthlyDebtService: Double
    var monthlyInsurance: Double
    var netWorth: Double
    var assets: [Asset]
    var goals: [Goal]
    var loans: [Loan]
    var insurances: [Insurance]
}

// Transactions
enum TransactionType: String, Codable {
    case expense
    case income
}

enum TransactionSource: String, Codable {
    case manual
    case csvImport = "csv_import"
    case bankSync = "bank_sync"
}

struct TransactionItem: Codable, Identifiable {
    var id: String
    var householdId: String
    var month: String
    var date: String
    var title: String
    var amount: Double
    var type: TransactionType
    var category: BudgetCategory
    var partnerId: String
    var scope: ExpenseScope
    var plannedExpenseId: String?
    var source: TransactionSource
    var bankName: String?
    var icon: String
    var notes: String?
}
