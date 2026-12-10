import SwiftUI

// MARK: - Calculation & Settlement Sheet ("Vezi calculul")
struct CalculationSheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            ScrollView {
                if let dash = state.dashboard {
                    VStack(spacing: 16) {
                        // Income + Meal Vouchers Summary
                        DoibaniCard {
                            VStack(alignment: .leading, spacing: 12) {
                                Text(state.language == "en" ? "Income & Meal Vouchers" : "Venituri & Bonuri de masă")
                                    .font(.headline)
                                    .foregroundStyle(.white)

                                row(state.language == "en" ? "Planned total" : "Total planificat", MoneyFormatter.format(dash.totalIncomePlanned, currency: state.currency))
                                row(state.language == "en" ? "Realized total" : "Total realizat", MoneyFormatter.format(dash.totalIncomeRealized, currency: state.currency))
                                row(state.language == "en" ? "Meal vouchers included" : "Bonuri de masă incluse", MoneyFormatter.format(dash.mealVouchersRealized, currency: state.currency))
                                Divider().overlay(Color.white.opacity(0.08))
                                row(state.language == "en" ? "Remaining from realized" : "Rămas din realizat", MoneyFormatter.format(dash.remainingRealized, currency: state.currency), highlight: true)
                            }
                        }

                        // 50/30/20 Targets
                        DoibaniCard {
                            VStack(alignment: .leading, spacing: 12) {
                                Text("Regula 50/30/20")
                                    .font(.headline)
                                    .foregroundStyle(.white)

                                ForEach(dash.categoryBreakdown) { cat in
                                    HStack {
                                        Circle()
                                            .fill(AppTheme.categoryColor(cat.category))
                                            .frame(width: 8, height: 8)
                                        Text("\(catName(cat.category)) (\(Int(cat.targetPercent))%)")
                                            .font(.subheadline)
                                            .foregroundStyle(.white)
                                        Spacer()
                                        VStack(alignment: .trailing, spacing: 2) {
                                            Text("\(state.language == "en" ? "Target" : "Țintă"): \(MoneyFormatter.format(cat.targetAmount, currency: state.currency))")
                                                .font(.caption.weight(.semibold))
                                                .foregroundStyle(AppTheme.textSecondary)
                                            Text("\(state.l10n.realized): \(MoneyFormatter.format(cat.realizedAmount, currency: state.currency))")
                                                .font(.caption)
                                                .foregroundStyle(.white)
                                        }
                                    }
                                }
                            }
                        }

                        // Couple Settlement ("Decontarea")
                        DoibaniCard {
                            VStack(alignment: .leading, spacing: 12) {
                                Text(state.language == "en" ? "Shared Expenses Settlement" : "Decontare cheltuieli comune")
                                    .font(.headline)
                                    .foregroundStyle(.white)

                                Text(state.language == "en" ? dash.settlement.summaryEn : dash.settlement.summaryRo)
                                    .font(.subheadline.weight(.semibold))
                                    .foregroundStyle(AppTheme.lavender)

                                row(state.language == "en" ? "Total shared paid" : "Total comune plătite", MoneyFormatter.format(dash.settlement.totalSharedPaid, currency: state.currency))
                                row(state.language == "en" ? "50/50 split per partner" : "Cotă 50/50 per partener", MoneyFormatter.format(dash.settlement.equalSplitPerPartner, currency: state.currency))

                                ForEach(dash.settlement.partnerContributions) { pc in
                                    Divider().overlay(Color.white.opacity(0.06))
                                    HStack {
                                        Text(pc.partnerName)
                                            .font(.subheadline.weight(.medium))
                                            .foregroundStyle(.white)
                                        Spacer()
                                        VStack(alignment: .trailing, spacing: 2) {
                                            Text("\(state.l10n.paid): \(MoneyFormatter.format(pc.sharedPaid, currency: state.currency))")
                                                .font(.caption.weight(.semibold))
                                                .foregroundStyle(.white)
                                            Text("\(state.language == "en" ? "Income share" : "Cotă proporțională"): \(MoneyFormatter.format(pc.proportionalShare, currency: state.currency))")
                                                .font(.caption2)
                                                .foregroundStyle(AppTheme.textSecondary)
                                        }
                                    }
                                }
                            }
                        }
                    }
                    .padding(18)
                }
            }
            .background(AppTheme.background)
            .navigationTitle(state.l10n.viewCalculation)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button("OK") { dismiss() }
                        .foregroundStyle(AppTheme.lavender)
                }
            }
        }
    }

    private func row(_ label: String, _ value: String, highlight: Bool = false) -> some View {
        HStack {
            Text(label)
                .font(.subheadline)
                .foregroundStyle(AppTheme.textSecondary)
            Spacer()
            Text(value)
                .font(.subheadline.weight(.semibold))
                .foregroundStyle(highlight ? AppTheme.emerald : .white)
        }
    }

    private func catName(_ cat: BudgetCategory) -> String {
        switch cat {
        case .needs: return state.l10n.needs
        case .wants: return state.l10n.wants
        case .savings: return state.l10n.savings
        }
    }
}

// MARK: - Income Editor Sheet
struct IncomeEditorSheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss

    @State private var partnerId: String = ""
    @State private var label: String = "Salariu"
    @State private var kind: IncomeKind = .salary
    @State private var planned: String = ""
    @State private var realized: String = ""
    @State private var isRecurring: Bool = true

    var body: some View {
        NavigationStack {
            Form {
                if let incomes = state.dashboard?.incomes, !incomes.isEmpty {
                    Section(state.language == "en" ? "Existing incomes" : "Venituri curente") {
                        ForEach(incomes) { inc in
                            HStack {
                                VStack(alignment: .leading) {
                                    Text(inc.label).font(.subheadline.weight(.semibold))
                                    Text(partnerName(inc.partnerId)).font(.caption).foregroundStyle(.secondary)
                                }
                                Spacer()
                                VStack(alignment: .trailing) {
                                    Text("\(state.l10n.planned): \(MoneyFormatter.format(inc.plannedAmount, currency: state.currency))").font(.caption)
                                    Text("\(state.l10n.realized): \(MoneyFormatter.format(inc.realizedAmount, currency: state.currency))").font(.caption).foregroundStyle(AppTheme.emerald)
                                }
                            }
                            .swipeActions {
                                Button(role: .destructive) {
                                    Task {
                                        try? await APIClient.shared.requestVoid("DELETE", path: "/api/v1/budget/incomes/\(inc.id)")
                                        await state.refreshAll()
                                    }
                                } label: {
                                    Label("Delete", systemImage: "trash")
                                }
                            }
                        }
                    }
                }

                Section(state.language == "en" ? "Add income" : "Adaugă venit") {
                    if let partners = state.household?.partners {
                        Picker(state.language == "en" ? "Partner" : "Partener", selection: $partnerId) {
                            ForEach(partners) { p in
                                Text(p.name).tag(p.id)
                            }
                        }
                    }

                    Picker(state.language == "en" ? "Type" : "Tip venit", selection: $kind) {
                        Text("Salariu").tag(IncomeKind.salary)
                        Text("Avans").tag(IncomeKind.advance)
                        Text("Lichidare").tag(IncomeKind.settlement)
                        Text("Bonuri de masă").tag(IncomeKind.mealVouchers)
                        Text("Bonus").tag(IncomeKind.bonus)
                    }
                    .onChange(of: kind) { _, newKind in
                        switch newKind {
                        case .advance: label = "Avans"
                        case .settlement: label = "Lichidare"
                        case .salary: label = "Salariu"
                        case .mealVouchers: label = "Bonuri de masă"
                        case .bonus: label = "Bonus"
                        case .other: label = "Alt venit"
                        }
                    }

                    TextField("Denumire", text: $label)
                    TextField("\(state.l10n.planned) (\(state.currency))", text: $planned)
                        .keyboardType(.decimalPad)
                    TextField("\(state.l10n.realized) (\(state.currency))", text: $realized)
                        .keyboardType(.decimalPad)
                    Toggle(state.language == "en" ? "Recurring monthly" : "Recurent lunar", isOn: $isRecurring)

                    Button(state.l10n.add) {
                        Task { await saveIncome() }
                    }
                    .disabled(Double(planned) == nil && Double(realized) == nil)
                }
            }
            .navigationTitle(state.l10n.ourIncomes(isCouple: state.isCoupleMode))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button("Done") { dismiss() }
                }
            }
            .onAppear {
                partnerId = state.household?.partners.first?.id ?? ""
            }
        }
    }

    private func partnerName(_ id: String) -> String {
        state.household?.partners.first(where: { $0.id == id })?.name ?? ""
    }

    private func saveIncome() async {
        let pVal = Double(planned.replacingOccurrences(of: ",", with: ".")) ?? 0
        let rVal = Double(realized.replacingOccurrences(of: ",", with: ".")) ?? 0
        let payload = UpsertIncomePayload(
            partnerId: partnerId,
            month: state.currentMonth,
            label: label,
            kind: kind.rawValue,
            plannedAmount: pVal,
            realizedAmount: rVal,
            isRecurring: isRecurring
        )
        let _: IncomeEntry? = try? await APIClient.shared.request("POST", path: "/api/v1/budget/incomes", body: payload)
        await state.refreshAll()
        planned = ""
        realized = ""
    }
}

// MARK: - Add Expense Sheet
struct AddExpenseSheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss

    @State private var title = ""
    @State private var category: BudgetCategory = .needs
    @State private var icon = "cart.fill"
    @State private var plannedAmount = ""
    @State private var partnerId = ""
    @State private var scope: ExpenseScope = .shared
    @State private var fundingSource: FundingSource = .salary
    @State private var isRecurring = true
    @State private var linkedGoalId = ""
    @State private var linkedLoanId = ""

    private let icons = ["cart.fill", "house.fill", "car.fill", "creditcard.fill", "bolt.fill", "fork.knife", "tv.fill", "figure.run", "airplane", "shield.lefthalf.filled", "gift.fill"]

    var body: some View {
        NavigationStack {
            Form {
                TextField(state.language == "en" ? "Expense title" : "Titlu cheltuială (ex. Alimente)", text: $title)
                TextField("\(state.l10n.planned) (\(state.currency))", text: $plannedAmount)
                    .keyboardType(.decimalPad)

                Picker(state.language == "en" ? "Category (50/30/20)" : "Categorie (50/30/20)", selection: $category) {
                    Text("\(state.l10n.needs) (50%)").tag(BudgetCategory.needs)
                    Text("\(state.l10n.wants) (30%)").tag(BudgetCategory.wants)
                    Text("\(state.l10n.savings) (20%)").tag(BudgetCategory.savings)
                }

                if let partners = state.household?.partners {
                    Picker(state.language == "en" ? "Responsible" : "Responsabil", selection: $partnerId) {
                        ForEach(partners) { p in
                            Text(p.name).tag(p.id)
                        }
                    }
                }

                Picker(state.language == "en" ? "Scope" : "Tip", selection: $scope) {
                    Text(state.language == "en" ? "Shared" : "Comună").tag(ExpenseScope.shared)
                    Text(state.language == "en" ? "Personal" : "Individuală").tag(ExpenseScope.personal)
                }
                .pickerStyle(.segmented)

                Picker(state.language == "en" ? "Funding source" : "Sursă plată", selection: $fundingSource) {
                    Text("Salariu").tag(FundingSource.salary)
                    Text("Avans").tag(FundingSource.advance)
                    Text("Lichidare").tag(FundingSource.settlement)
                    Text("Bonuri de masă").tag(FundingSource.mealVouchers)
                }

                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: 12) {
                        ForEach(icons, id: \.self) { ic in
                            Button {
                                icon = ic
                            } label: {
                                Image(systemName: ic)
                                    .font(.title3)
                                    .frame(width: 42, height: 42)
                                    .background(icon == ic ? AppTheme.lavender : Color.white.opacity(0.08), in: RoundedRectangle(cornerRadius: 10))
                                    .foregroundStyle(icon == ic ? AppTheme.background : .white)
                            }
                            .buttonStyle(.plain)
                        }
                    }
                    .padding(.vertical, 4)
                }

                if let goals = state.balanceSheet?.goals, !goals.isEmpty, category == .savings {
                    Picker(state.language == "en" ? "Link to Goal" : "Leagă de Obiectiv", selection: $linkedGoalId) {
                        Text("—").tag("")
                        ForEach(goals) { g in
                            Text(g.name).tag(g.id)
                        }
                    }
                }

                if let loans = state.balanceSheet?.loans, !loans.isEmpty, category == .needs {
                    Picker(state.language == "en" ? "Link to Loan" : "Leagă de Credit", selection: $linkedLoanId) {
                        Text("—").tag("")
                        ForEach(loans) { l in
                            Text(l.name).tag(l.id)
                        }
                    }
                }

                Toggle(state.language == "en" ? "Recurring monthly" : "Recurentă lunar", isOn: $isRecurring)
            }
            .navigationTitle(state.language == "en" ? "Add Expense" : "Adaugă cheltuială")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(state.language == "en" ? "Cancel" : "Anulează") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(state.l10n.add) {
                        Task { await save() }
                    }
                    .disabled(title.isEmpty || (Double(plannedAmount.replacingOccurrences(of: ",", with: ".")) ?? 0) <= 0)
                }
            }
            .onAppear {
                partnerId = state.household?.partners.first?.id ?? ""
            }
        }
    }

    private func save() async {
        let amt = Double(plannedAmount.replacingOccurrences(of: ",", with: ".")) ?? 0
        let payload = CreateExpensePayload(
            month: state.currentMonth,
            title: title,
            category: category.rawValue,
            icon: icon,
            plannedAmount: amt,
            paidAmount: 0,
            assignedPartnerId: partnerId,
            scope: scope.rawValue,
            fundingSource: fundingSource.rawValue,
            isRecurring: isRecurring,
            linkedGoalId: linkedGoalId,
            linkedLoanId: linkedLoanId
        )
        let _: PlannedExpense? = try? await APIClient.shared.request("POST", path: "/api/v1/budget/expenses", body: payload)
        await state.refreshAll()
        dismiss()
    }
}

// MARK: - Expense Detail & Partial Payment Sheet
struct ExpenseDetailSheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss
    let expense: PlannedExpense

    @State private var paymentAmount = ""

    var body: some View {
        NavigationStack {
            Form {
                Section(expense.title) {
                    HStack {
                        Text(state.l10n.planned)
                        Spacer()
                        Text(MoneyFormatter.format(expense.plannedAmount, currency: state.currency))
                    }
                    HStack {
                        Text(state.l10n.paid)
                        Spacer()
                        Text(MoneyFormatter.format(expense.paidAmount, currency: state.currency))
                            .foregroundStyle(AppTheme.emerald)
                    }
                }

                Section(state.language == "en" ? "Record partial or full payment" : "Înregistrează plată parțială / integrală") {
                    TextField("Sumă (\(state.currency))", text: $paymentAmount)
                        .keyboardType(.decimalPad)

                    Button(state.language == "en" ? "Add payment" : "Adaugă plată") {
                        Task {
                            if let amt = Double(paymentAmount.replacingOccurrences(of: ",", with: ".")), amt > 0 {
                                await state.payExpense(expense, amount: amt, mode: "add")
                                dismiss()
                            }
                        }
                    }

                    Button(state.language == "en" ? "Mark remaining paid" : "Marchează achitat integral") {
                        Task {
                            await state.toggleExpensePaid(expense)
                            dismiss()
                        }
                    }
                }

                Section {
                    Button(role: .destructive) {
                        Task {
                            await state.deleteExpense(expense)
                            dismiss()
                        }
                    } label: {
                        Text(state.language == "en" ? "Delete expense" : "Șterge cheltuiala")
                    }
                }
            }
            .navigationTitle(expense.title)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button("OK") { dismiss() }
                }
            }
        }
    }
}
