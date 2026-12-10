import SwiftUI

struct AddGoalSheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss

    @State private var name = ""
    @State private var currentAmount = ""
    @State private var targetAmount = ""
    @State private var targetDate = "2027-06"
    @State private var isEmergency = false
    @State private var icon = "shield.lefthalf.filled"

    var body: some View {
        NavigationStack {
            Form {
                TextField(state.language == "en" ? "Goal name" : "Nume obiectiv (ex. Fond de urgență)", text: $name)
                TextField("\(state.language == "en" ? "Current saved" : "Sumă curentă") (\(state.currency))", text: $currentAmount)
                    .keyboardType(.decimalPad)
                TextField("\(state.language == "en" ? "Target amount" : "Sumă țintă") (\(state.currency))", text: $targetAmount)
                    .keyboardType(.decimalPad)
                TextField("Data țintă (YYYY-MM)", text: $targetDate)
                Toggle(state.language == "en" ? "Emergency fund" : "Este fond de urgență", isOn: $isEmergency)
            }
            .navigationTitle(state.l10n.addGoal)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Anulează") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button(state.l10n.add) {
                        Task {
                            let cur = Double(currentAmount.replacingOccurrences(of: ",", with: ".")) ?? 0
                            let tgt = Double(targetAmount.replacingOccurrences(of: ",", with: ".")) ?? 0
                            let _: Goal? = try? await APIClient.shared.request(
                                "POST",
                                path: "/api/v1/balance/goals",
                                body: CreateGoalPayload(
                                    name: name,
                                    icon: icon,
                                    currentAmount: cur,
                                    targetAmount: tgt,
                                    targetDate: targetDate,
                                    isEmergencyFund: isEmergency
                                )
                            )
                            await state.refreshAll()
                            dismiss()
                        }
                    }
                    .disabled(name.isEmpty || (Double(targetAmount.replacingOccurrences(of: ",", with: ".")) ?? 0) <= 0)
                }
            }
        }
    }
}

struct ContributeGoalSheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss
    let goal: Goal

    @State private var amount = ""

    var body: some View {
        NavigationStack {
            Form {
                Section(goal.name) {
                    Text("\(MoneyFormatter.format(goal.currentAmount, currency: state.currency)) / \(MoneyFormatter.format(goal.targetAmount, currency: state.currency))")
                    TextField("Adaugă sumă (\(state.currency))", text: $amount)
                        .keyboardType(.decimalPad)
                    Button(state.language == "en" ? "Contribute" : "Depune în obiectiv") {
                        Task {
                            if let val = Double(amount.replacingOccurrences(of: ",", with: ".")), val > 0 {
                                let _: Goal? = try? await APIClient.shared.request(
                                    "POST",
                                    path: "/api/v1/balance/goals/\(goal.id)/contribute",
                                    body: ContributeGoalPayload(amount: val)
                                )
                                await state.refreshAll()
                                dismiss()
                            }
                        }
                    }
                }
            }
            .navigationTitle(goal.name)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) { Button("OK") { dismiss() } }
            }
        }
    }
}

struct AddAssetSheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss

    @State private var name = ""
    @State private var kind: AssetKind = .bank
    @State private var balance = ""
    @State private var institution = ""

    var body: some View {
        NavigationStack {
            Form {
                TextField(state.language == "en" ? "Asset name" : "Nume activ (ex. Cont ING)", text: $name)
                Picker("Tip", selection: $kind) {
                    Text("Cont bancar").tag(AssetKind.bank)
                    Text("Depozit").tag(AssetKind.deposit)
                    Text("Investiții").tag(AssetKind.investment)
                    Text("Numerar").tag(AssetKind.cash)
                }
                TextField("Sold (\(state.currency))", text: $balance).keyboardType(.decimalPad)
                TextField("Instituție (ex. ING, XTB)", text: $institution)
            }
            .navigationTitle(state.l10n.addAsset)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Anulează") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button(state.l10n.add) {
                        Task {
                            let val = Double(balance.replacingOccurrences(of: ",", with: ".")) ?? 0
                            let _: Asset? = try? await APIClient.shared.request(
                                "POST",
                                path: "/api/v1/balance/assets",
                                body: CreateAssetPayload(
                                    name: name,
                                    kind: kind.rawValue,
                                    balance: val,
                                    institution: institution,
                                    ownerPartnerId: state.household?.partners.first?.id ?? "",
                                    icon: "banknote"
                                )
                            )
                            await state.refreshBalance()
                            dismiss()
                        }
                    }
                    .disabled(name.isEmpty)
                }
            }
        }
    }
}

struct AddLoanSheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss

    @State private var name = ""
    @State private var lender = ""
    @State private var remaining = ""
    @State private var installment = ""
    @State private var months = "36"

    var body: some View {
        NavigationStack {
            Form {
                TextField("Nume credit (ex. Credit Ipotecar)", text: $name)
                TextField("Bancă (ex. BCR)", text: $lender)
                TextField("Sold rămas (\(state.currency))", text: $remaining).keyboardType(.decimalPad)
                TextField("Rată lunară (\(state.currency))", text: $installment).keyboardType(.decimalPad)
                TextField("Luni rămase", text: $months).keyboardType(.numberPad)
            }
            .navigationTitle(state.l10n.addLoan)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Anulează") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button(state.l10n.add) {
                        Task {
                            let rem = Double(remaining.replacingOccurrences(of: ",", with: ".")) ?? 0
                            let inst = Double(installment.replacingOccurrences(of: ",", with: ".")) ?? 0
                            let m = Int(months) ?? 12
                            let _: Loan? = try? await APIClient.shared.request(
                                "POST",
                                path: "/api/v1/balance/loans",
                                body: CreateLoanPayload(
                                    name: name,
                                    lender: lender,
                                    originalAmount: rem,
                                    remainingBalance: rem,
                                    monthlyInstallment: inst,
                                    interestRate: 6.5,
                                    remainingMonths: m,
                                    assignedPartnerId: state.household?.partners.first?.id ?? "",
                                    dueDay: 15
                                )
                            )
                            await state.refreshBalance()
                            dismiss()
                        }
                    }
                    .disabled(name.isEmpty)
                }
            }
        }
    }
}

struct AddInsuranceSheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss

    @State private var name = ""
    @State private var provider = ""
    @State private var insured = ""
    @State private var premium = ""
    @State private var frequency: InsuranceFrequency = .annual
    @State private var renewalDate = "2027-03-01"

    var body: some View {
        NavigationStack {
            Form {
                TextField("Nume poliță (ex. CASCO)", text: $name)
                TextField("Asigurător", text: $provider)
                TextField("Persoană / bun asigurat", text: $insured)
                TextField("Primă (\(state.currency))", text: $premium).keyboardType(.decimalPad)
                Picker("Frecvență", selection: $frequency) {
                    Text("Lunar").tag(InsuranceFrequency.monthly)
                    Text("Anual").tag(InsuranceFrequency.annual)
                }
                TextField("Data reînnoirii (YYYY-MM-DD)", text: $renewalDate)
            }
            .navigationTitle(state.l10n.addInsurance)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Anulează") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button(state.l10n.add) {
                        Task {
                            let prem = Double(premium.replacingOccurrences(of: ",", with: ".")) ?? 0
                            let _: Insurance? = try? await APIClient.shared.request(
                                "POST",
                                path: "/api/v1/balance/insurances",
                                body: CreateInsurancePayload(
                                    name: name,
                                    kind: "other",
                                    provider: provider,
                                    insuredPerson: insured.isEmpty ? (state.user?.name ?? "") : insured,
                                    coverageAmount: prem * 50,
                                    premiumAmount: prem,
                                    frequency: frequency.rawValue,
                                    renewalDate: renewalDate
                                )
                            )
                            await state.refreshBalance()
                            dismiss()
                        }
                    }
                    .disabled(name.isEmpty)
                }
            }
        }
    }
}
