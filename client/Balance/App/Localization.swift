import Foundation

struct L10n {
    let lang: String

    private var isRO: Bool { lang != "en" }

    // Tabs
    var tabHome: String { isRO ? "Acasă" : "Home" }
    var tabBalance: String { isRO ? "Bilanț" : "Balance" }
    var tabHistory: String { isRO ? "Istoric" : "History" }
    var tabStats: String { isRO ? "Statistici" : "Stats" }

    // Greetings & Headers
    func hello(_ name: String) -> String {
        isRO ? "Bună, \(name)" : "Hello, \(name)"
    }

    func ourIncomes(isCouple: Bool) -> String {
        if isCouple { return isRO ? "Veniturile noastre" : "Our Incomes" }
        return isRO ? "Veniturile mele" : "My Incomes"
    }

    func ourBudget(isCouple: Bool) -> String {
        if isCouple { return isRO ? "Bugetul nostru" : "Our Budget" }
        return isRO ? "Bugetul meu" : "My Budget"
    }

    // Budget labels
    var planned: String { isRO ? "Planificat" : "Planned" }
    var realized: String { isRO ? "Realizat" : "Realized" }
    var real: String { isRO ? "Real" : "Actual" }
    var paid: String { isRO ? "Plătit" : "Paid" }
    var viewCalculation: String { isRO ? "Vezi calculul" : "View calculation" }
    var monthlyPlanning: String { isRO ? "Planificarea lunii" : "Monthly Planning" }
    var add: String { isRO ? "Adaugă" : "Add" }
    var paidFull: String { isRO ? "Plătită" : "Paid" }
    var paidPartial: String { isRO ? "Plătită parțial" : "Partially paid" }
    var unpaid: String { isRO ? "Neplătită" : "Unpaid" }

    // 50/30/20
    var needs: String { isRO ? "Nevoi" : "Needs" }
    var wants: String { isRO ? "Dorințe" : "Wants" }
    var savings: String { isRO ? "Economii" : "Savings" }

    func sharedSuffix(_ cat: BudgetCategory) -> String {
        switch cat {
        case .needs: return isRO ? "Nevoi comune" : "Shared Needs"
        case .wants: return isRO ? "Dorințe comune" : "Shared Wants"
        case .savings: return isRO ? "Economii comune" : "Shared Savings"
        }
    }

    // Balance sheet
    var myMoney: String { isRO ? "Banii mei" : "My Money" }
    var loans: String { isRO ? "Credite" : "Loans" }
    var insurances: String { isRO ? "Asigurări" : "Insurances" }
    var totalAssets: String { isRO ? "Total active" : "Total assets" }
    var totalDebt: String { isRO ? "Total datorii" : "Total debt" }
    var savedSuffix: String { isRO ? "economisit" : "saved" }
    var addGoal: String { isRO ? "Adaugă obiectiv" : "Add goal" }
    var addAsset: String { isRO ? "Adaugă activ" : "Add asset" }
    var addLoan: String { isRO ? "Adaugă credit" : "Add loan" }
    var addInsurance: String { isRO ? "Adaugă asigurare" : "Add insurance" }
    var payInstallment: String { isRO ? "Plătește rată" : "Pay installment" }

    // Stats
    var currentMonth: String { isRO ? "Luna în curs" : "Current month" }
    var previousMonths: String { isRO ? "Luni anterioare" : "Previous months" }
    var coupleScore: String { isRO ? "CoupleScore" : "CoupleScore" }

    // History
    var addTransaction: String { isRO ? "Adaugă tranzacție" : "Add transaction" }
    var bankSync: String { isRO ? "Sincronizare bancă" : "Bank sync" }
    var importCSV: String { isRO ? "Importă CSV" : "Import CSV" }

    // Settings
    var settings: String { isRO ? "Setări" : "Settings" }
    var languageLabel: String { isRO ? "Limbă" : "Language" }
    var coupleMode: String { isRO ? "Cont de cuplu" : "Couple Account" }
    var singleMode: String { isRO ? "Cont Single" : "Single Account" }
    var logout: String { isRO ? "Deconectare" : "Log Out" }
}
