import SwiftUI

struct HistoryView: View {
    @Environment(AppState.self) private var state

    @State private var searchText = ""
    @State private var selectedCategory: BudgetCategory?
    @State private var showAddTx = false
    @State private var showBankSync = false

    private var filtered: [TransactionItem] {
        state.transactions.filter { tx in
            let matchesCat = selectedCategory == nil || tx.category == selectedCategory
            let matchesQuery = searchText.isEmpty || tx.title.localizedCaseInsensitiveContains(searchText)
            return matchesCat && matchesQuery
        }
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                HStack {
                    Text(state.l10n.tabHistory)
                        .font(.system(size: 30, weight: .bold))
                        .foregroundStyle(.white)
                    Spacer()
                    Button {
                        showBankSync = true
                    } label: {
                        Image(systemName: "building.columns.fill")
                            .foregroundStyle(.white)
                            .frame(width: 38, height: 38)
                            .background(Circle().fill(Color.white.opacity(0.08)))
                    }
                    Button {
                        showAddTx = true
                    } label: {
                        Image(systemName: "plus")
                            .font(.subheadline.weight(.bold))
                            .foregroundStyle(AppTheme.background)
                            .frame(width: 38, height: 38)
                            .background(Circle().fill(AppTheme.lavender))
                    }
                }
                .padding(.top, 14)

                // Search
                HStack(spacing: 10) {
                    Image(systemName: "magnifyingglass")
                        .foregroundStyle(AppTheme.textSecondary)
                    TextField(state.language == "en" ? "Search transactions..." : "Caută tranzacții...", text: $searchText)
                        .foregroundStyle(.white)
                }
                .padding(12)
                .background(AppTheme.surface, in: RoundedRectangle(cornerRadius: 14))
                .overlay(RoundedRectangle(cornerRadius: 14).stroke(AppTheme.cardBorder, lineWidth: 1))

                // Category filter chips
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: 8) {
                        filterChip(nil, title: state.language == "en" ? "All" : "Toate")
                        filterChip(.needs, title: state.l10n.needs)
                        filterChip(.wants, title: state.l10n.wants)
                        filterChip(.savings, title: state.l10n.savings)
                    }
                }

                if filtered.isEmpty {
                    DoibaniCard {
                        VStack(spacing: 8) {
                            Image(systemName: "doc.text.magnifyingglass")
                                .font(.title)
                                .foregroundStyle(AppTheme.textMuted)
                            Text(state.language == "en" ? "No transactions this month." : "Nicio tranzacție în această lună.")
                                .font(.subheadline)
                                .foregroundStyle(AppTheme.textSecondary)
                        }
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 24)
                    }
                } else {
                    ForEach(filtered) { tx in
                        DoibaniCard {
                            HStack(spacing: 12) {
                                RoundedRectangle(cornerRadius: 12, style: .continuous)
                                    .fill(Color.white.opacity(0.06))
                                    .frame(width: 40, height: 40)
                                    .overlay(
                                        Image(systemName: tx.icon)
                                            .foregroundStyle(AppTheme.categoryColor(tx.category))
                                    )

                                VStack(alignment: .leading, spacing: 3) {
                                    Text(tx.title)
                                        .font(.headline.weight(.medium))
                                        .foregroundStyle(.white)
                                    HStack(spacing: 6) {
                                        Text(partnerName(tx.partnerId))
                                        if let bank = tx.bankName, !bank.isEmpty {
                                            Text("· \(bank)")
                                        }
                                    }
                                    .font(.caption)
                                    .foregroundStyle(AppTheme.textSecondary)
                                }

                                Spacer()

                                Text("-\(MoneyFormatter.format(tx.amount, currency: state.currency))")
                                    .font(.headline.weight(.bold))
                                    .foregroundStyle(.white)
                            }
                        }
                        .contextMenu {
                            Button(role: .destructive) {
                                Task {
                                    try? await APIClient.shared.requestVoid("DELETE", path: "/api/v1/transactions/\(tx.id)")
                                    await state.refreshTransactions()
                                }
                            } label: {
                                Label(state.language == "en" ? "Delete" : "Șterge", systemImage: "trash")
                            }
                        }
                    }
                }
            }
            .padding(.horizontal, 18)
            .padding(.bottom, 105)
        }
        .refreshable {
            await state.refreshTransactions()
        }
        .sheet(isPresented: $showAddTx) { AddTransactionSheet() }
        .sheet(isPresented: $showBankSync) { BankSyncSheet() }
    }

    private func partnerName(_ id: String) -> String {
        state.household?.partners.first(where: { $0.id == id })?.name ?? ""
    }

    private func filterChip(_ cat: BudgetCategory?, title: String) -> some View {
        let active = selectedCategory == cat
        return Button {
            selectedCategory = cat
        } label: {
            Text(title)
                .font(.caption.weight(.semibold))
                .foregroundStyle(active ? AppTheme.background : .white)
                .padding(.horizontal, 14)
                .padding(.vertical, 8)
                .background(active ? AppTheme.lavender : AppTheme.surface, in: Capsule())
                .overlay(Capsule().stroke(AppTheme.cardBorder, lineWidth: 1))
        }
        .buttonStyle(.plain)
    }
}

struct AddTransactionSheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss

    @State private var title = ""
    @State private var amount = ""
    @State private var category: BudgetCategory = .needs
    @State private var partnerId = ""
    @State private var plannedExpenseId = ""

    var body: some View {
        NavigationStack {
            Form {
                TextField("Descriere tranzacție", text: $title)
                TextField("Sumă (\(state.currency))", text: $amount).keyboardType(.decimalPad)
                Picker("Categorie", selection: $category) {
                    Text(state.l10n.needs).tag(BudgetCategory.needs)
                    Text(state.l10n.wants).tag(BudgetCategory.wants)
                    Text(state.l10n.savings).tag(BudgetCategory.savings)
                }
                if let partners = state.household?.partners {
                    Picker("Partener", selection: $partnerId) {
                        ForEach(partners) { p in Text(p.name).tag(p.id) }
                    }
                }
                if let expenses = state.dashboard?.expenses, !expenses.isEmpty {
                    Picker(state.language == "en" ? "Link to planned item" : "Asociază cheltuială planificată", selection: $plannedExpenseId) {
                        Text("—").tag("")
                        ForEach(expenses) { exp in Text(exp.title).tag(exp.id) }
                    }
                }
            }
            .navigationTitle(state.l10n.addTransaction)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Anulează") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button(state.l10n.add) {
                        Task {
                            let val = Double(amount.replacingOccurrences(of: ",", with: ".")) ?? 0
                            let _: TransactionItem? = try? await APIClient.shared.request(
                                "POST",
                                path: "/api/v1/transactions",
                                body: CreateTransactionPayload(
                                    month: state.currentMonth,
                                    date: ISO8601DateFormatter().string(from: Date()),
                                    title: title,
                                    amount: val,
                                    type: "expense",
                                    category: category.rawValue,
                                    partnerId: partnerId,
                                    scope: "shared",
                                    plannedExpenseId: plannedExpenseId,
                                    icon: "banknote"
                                )
                            )
                            await state.refreshAll()
                            dismiss()
                        }
                    }
                    .disabled(title.isEmpty || (Double(amount.replacingOccurrences(of: ",", with: ".")) ?? 0) <= 0)
                }
            }
            .onAppear {
                partnerId = state.household?.partners.first?.id ?? ""
            }
        }
    }
}

struct BankSyncSheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss

    @State private var selectedBank = "ING Bank"
    @State private var csvText = "2026-11-10,Kaufland,185.50,needs\n2026-11-11,Cinema City,95.00,wants"
    private let banks = ["ING Bank", "Banca Transilvania", "BCR", "Revolut"]

    var body: some View {
        NavigationStack {
            Form {
                Section(state.language == "en" ? "Open Banking (Read-Only Sandbox)" : "Conectare bancară (Sandbox citire)") {
                    Picker("Bancă", selection: $selectedBank) {
                        ForEach(banks, id: \.self) { b in Text(b).tag(b) }
                    }
                    Button(state.language == "en" ? "Sync sample transactions" : "Importă tranzacții de test") {
                        Task {
                            let _: [TransactionItem]? = try? await APIClient.shared.request(
                                "POST",
                                path: "/api/v1/transactions/bank-sync",
                                body: BankSyncPayload(
                                    bankName: selectedBank,
                                    partnerId: state.household?.partners.first?.id ?? "",
                                    month: state.currentMonth
                                )
                            )
                            await state.refreshAll()
                            state.showToast(state.language == "en" ? "Bank transactions synced" : "Tranzacții bancare importate")
                            dismiss()
                        }
                    }
                }

                Section(state.l10n.importCSV) {
                    TextEditor(text: $csvText)
                        .frame(minHeight: 110)
                        .font(.caption.monospaced())
                    Button(state.l10n.importCSV) {
                        Task {
                            let _: [TransactionItem]? = try? await APIClient.shared.request(
                                "POST",
                                path: "/api/v1/transactions/import-csv",
                                body: ImportCSVPayload(
                                    csv: csvText,
                                    partnerId: state.household?.partners.first?.id ?? "",
                                    bankName: "CSV",
                                    month: state.currentMonth
                                )
                            )
                            await state.refreshAll()
                            dismiss()
                        }
                    }
                }
            }
            .navigationTitle(state.l10n.bankSync)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) { Button("Done") { dismiss() } }
            }
        }
    }
}
