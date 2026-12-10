import Foundation
import Observation

enum MainTab: Int, CaseIterable {
    case home = 0
    case balance = 1
    case history = 2
    case stats = 3
}

@MainActor
@Observable
final class AppState {
    var selectedTab: MainTab = .home
    var currentMonth: String = MonthHelper.currentMonthKey()

    var isAuthenticated: Bool = false
    var isLoading: Bool = false
    var errorMessage: String?
    var toastMessage: String?

    var user: User?
    var household: Household?
    var dashboard: MonthlyDashboard?
    var balanceSheet: BalanceSheet?
    var transactions: [TransactionItem] = []
    var stats: StatsResponse?

    var serverURL: String {
        get { APIClient.shared.baseURL }
        set { APIClient.shared.baseURL = newValue }
    }

    var language: String {
        user?.language ?? "ro"
    }

    var currency: String {
        household?.currency ?? "lei"
    }

    var isCoupleMode: Bool {
        household?.mode == .couple
    }

    var l10n: L10n {
        L10n(lang: language)
    }

    init() {
        if APIClient.shared.authToken != nil {
            Task { await restoreSession() }
        }
    }

    func restoreSession() async {
        isLoading = true
        defer { isLoading = false }
        do {
            let res: AuthResponse = try await APIClient.shared.request("GET", path: "/api/v1/auth/me")
            self.user = res.user
            self.household = res.household
            self.isAuthenticated = true
            await refreshAll()
        } catch {
            APIClient.shared.authToken = nil
            self.isAuthenticated = false
        }
    }

    func login(email: String, password: String) async {
        isLoading = true
        errorMessage = nil
        defer { isLoading = false }
        do {
            let res: AuthResponse = try await APIClient.shared.request(
                "POST",
                path: "/api/v1/auth/login",
                body: LoginPayload(email: email, password: password),
                requiresAuth: false
            )
            applyAuth(res)
            await refreshAll()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    func register(email: String, password: String, name: String, mode: HouseholdMode, partnerName: String, seedDemo: Bool) async {
        isLoading = true
        errorMessage = nil
        defer { isLoading = false }
        do {
            let res: AuthResponse = try await APIClient.shared.request(
                "POST",
                path: "/api/v1/auth/register",
                body: RegisterPayload(
                    email: email,
                    password: password,
                    name: name,
                    mode: mode.rawValue,
                    partnerName: partnerName,
                    language: "ro",
                    seedDemo: seedDemo
                ),
                requiresAuth: false
            )
            applyAuth(res)
            await refreshAll()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    func startDemoSession() async {
        isLoading = true
        errorMessage = nil
        defer { isLoading = false }
        do {
            let res: AuthResponse = try await APIClient.shared.request(
                "POST",
                path: "/api/v1/auth/demo",
                requiresAuth: false
            )
            applyAuth(res)
            await refreshAll()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    private func applyAuth(_ res: AuthResponse) {
        if let token = res.token {
            APIClient.shared.authToken = token
        }
        self.user = res.user
        self.household = res.household
        self.isAuthenticated = true
    }

    func logout() {
        APIClient.shared.authToken = nil
        isAuthenticated = false
        user = nil
        household = nil
        dashboard = nil
        balanceSheet = nil
        transactions = []
        stats = nil
    }

    func refreshAll() async {
        async let d: () = refreshDashboard()
        async let b: () = refreshBalance()
        async let t: () = refreshTransactions()
        async let s: () = refreshStats()
        _ = await (d, b, t, s)
    }

    func refreshDashboard() async {
        do {
            let dash: MonthlyDashboard = try await APIClient.shared.request(
                "GET",
                path: "/api/v1/budget/dashboard?month=\(currentMonth)"
            )
            self.dashboard = dash
        } catch {
            self.errorMessage = error.localizedDescription
        }
    }

    func refreshBalance() async {
        do {
            let sheet: BalanceSheet = try await APIClient.shared.request("GET", path: "/api/v1/balance")
            self.balanceSheet = sheet
        } catch {
            self.errorMessage = error.localizedDescription
        }
    }

    func refreshTransactions() async {
        do {
            let items: [TransactionItem] = try await APIClient.shared.request(
                "GET",
                path: "/api/v1/transactions?month=\(currentMonth)"
            )
            self.transactions = items
        } catch {
            self.errorMessage = error.localizedDescription
        }
    }

    func refreshStats() async {
        do {
            let s: StatsResponse = try await APIClient.shared.request(
                "GET",
                path: "/api/v1/budget/stats?month=\(currentMonth)"
            )
            self.stats = s
        } catch {
            self.errorMessage = error.localizedDescription
        }
    }

    func changeMonth(by delta: Int) async {
        currentMonth = MonthHelper.shift(currentMonth, by: delta)
        await refreshAll()
    }

    func rolloverFromPreviousMonth() async {
        let prev = MonthHelper.shift(currentMonth, by: -1)
        do {
            let _: [String: Int] = try await APIClient.shared.request(
                "POST",
                path: "/api/v1/budget/rollover",
                body: RolloverPayload(fromMonth: prev, toMonth: currentMonth)
            )
            await refreshAll()
            showToast(language == "en" ? "Recurring items copied from previous month" : "Cheltuielile recurente au fost copiate")
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    func payExpense(_ expense: PlannedExpense, amount: Double, mode: String = "add") async {
        do {
            let _: PlannedExpense = try await APIClient.shared.request(
                "POST",
                path: "/api/v1/budget/expenses/\(expense.id)/pay",
                body: PayExpensePayload(amount: amount, mode: mode)
            )
            await refreshAll()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    func toggleExpensePaid(_ expense: PlannedExpense) async {
        if expense.isFullyPaid {
            await payExpense(expense, amount: 0, mode: "set")
        } else {
            let remaining = max(expense.plannedAmount - expense.paidAmount, 0)
            if remaining > 0 {
                await payExpense(expense, amount: remaining, mode: "add")
            }
        }
    }

    func deleteExpense(_ expense: PlannedExpense) async {
        do {
            try await APIClient.shared.requestVoid("DELETE", path: "/api/v1/budget/expenses/\(expense.id)")
            await refreshAll()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    func updateLanguage(_ newLang: String) async {
        guard let u = user else { return }
        do {
            let res: AuthResponse = try await APIClient.shared.request(
                "PUT",
                path: "/api/v1/auth/me",
                body: UpdateProfilePayload(name: u.name, avatarColor: u.avatarColor, language: newLang)
            )
            self.user = res.user
            self.household = res.household
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    func showToast(_ message: String) {
        toastMessage = message
        Task {
            try? await Task.sleep(for: .seconds(2.5))
            if toastMessage == message {
                toastMessage = nil
            }
        }
    }
}
