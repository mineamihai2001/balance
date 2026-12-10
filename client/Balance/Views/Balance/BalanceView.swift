import SwiftUI

enum BalanceSegment: Int, CaseIterable {
    case myMoney = 0
    case loans = 1
    case insurances = 2
}

struct BalanceView: View {
    @Environment(AppState.self) private var state

    @State private var segment: BalanceSegment = .myMoney
    @State private var showAddGoal = false
    @State private var showAddAsset = false
    @State private var showAddLoan = false
    @State private var showAddInsurance = false
    @State private var selectedGoal: Goal?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                Text(state.l10n.tabBalance)
                    .font(.system(size: 30, weight: .bold))
                    .foregroundStyle(.white)
                    .padding(.top, 14)

                // Segmented Pill Bar: Banii mei | Credite | Asigurări
                HStack(spacing: 6) {
                    segmentButton(.myMoney, title: state.l10n.myMoney)
                    segmentButton(.loans, title: state.l10n.loans)
                    segmentButton(.insurances, title: state.l10n.insurances)
                }
                .padding(5)
                .background(
                    Capsule()
                        .fill(AppTheme.surface)
                        .overlay(Capsule().stroke(AppTheme.cardBorder, lineWidth: 1))
                )

                if let sheet = state.balanceSheet {
                    switch segment {
                    case .myMoney:
                        myMoneySection(sheet)
                    case .loans:
                        loansSection(sheet)
                    case .insurances:
                        insurancesSection(sheet)
                    }
                } else {
                    ProgressView().tint(AppTheme.lavender).frame(maxWidth: .infinity, minHeight: 220)
                }
            }
            .padding(.horizontal, 18)
            .padding(.bottom, 105)
        }
        .refreshable {
            await state.refreshBalance()
        }
        .sheet(isPresented: $showAddGoal) { AddGoalSheet() }
        .sheet(isPresented: $showAddAsset) { AddAssetSheet() }
        .sheet(isPresented: $showAddLoan) { AddLoanSheet() }
        .sheet(isPresented: $showAddInsurance) { AddInsuranceSheet() }
        .sheet(item: $selectedGoal) { goal in ContributeGoalSheet(goal: goal) }
    }

    private func segmentButton(_ seg: BalanceSegment, title: String) -> some View {
        let active = segment == seg
        return Button {
            withAnimation(.easeInOut(duration: 0.2)) { segment = seg }
        } label: {
            Text(title)
                .font(.subheadline.weight(active ? .semibold : .regular))
                .foregroundStyle(active ? AppTheme.lavender : AppTheme.textSecondary)
                .frame(maxWidth: .infinity)
                .padding(.vertical, 10)
                .background(
                    Group {
                        if active {
                            Capsule()
                                .fill(AppTheme.surfaceElevated)
                                .overlay(Capsule().stroke(AppTheme.lavender.opacity(0.45), lineWidth: 1))
                        }
                    }
                )
        }
        .buttonStyle(.plain)
    }

    // MARK: - Banii mei (Assets & Goals)
    private func myMoneySection(_ sheet: BalanceSheet) -> some View {
        VStack(alignment: .leading, spacing: 14) {
            DoibaniCard {
                VStack(alignment: .leading, spacing: 6) {
                    Text(state.l10n.totalAssets)
                        .font(.subheadline)
                        .foregroundStyle(AppTheme.textSecondary)
                    HStack(alignment: .firstTextBaseline, spacing: 4) {
                        Text(MoneyFormatter.numberOnly(sheet.totalBaniiMei))
                            .font(.system(size: 32, weight: .bold))
                            .foregroundStyle(.white)
                        Text(state.currency)
                            .font(.subheadline)
                            .foregroundStyle(AppTheme.textSecondary)
                    }
                    Text("\(state.language == "en" ? "Net worth" : "Avere netă"): \(MoneyFormatter.format(sheet.netWorth, currency: state.currency))")
                        .font(.caption)
                        .foregroundStyle(AppTheme.emerald)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }

            ForEach(sheet.goals) { goal in
                DoibaniCard {
                    VStack(spacing: 12) {
                        HStack(spacing: 12) {
                            RoundedRectangle(cornerRadius: 12, style: .continuous)
                                .fill(Color.white.opacity(0.06))
                                .frame(width: 40, height: 40)
                                .overlay(
                                    Image(systemName: goal.icon)
                                        .foregroundStyle(AppTheme.emerald)
                                )
                            VStack(alignment: .leading, spacing: 2) {
                                Text(goal.name)
                                    .font(.headline.weight(.medium))
                                    .foregroundStyle(.white)
                                if goal.monthlyRequired > 0 {
                                    Text("\(MoneyFormatter.format(goal.monthlyRequired, currency: state.currency))/\(state.language == "en" ? "mo needed" : "lună necesar")")
                                        .font(.caption2)
                                        .foregroundStyle(AppTheme.textSecondary)
                                }
                            }
                            Spacer()
                            HStack(alignment: .firstTextBaseline, spacing: 3) {
                                Text(MoneyFormatter.numberOnly(goal.currentAmount))
                                    .font(.title3.weight(.bold))
                                    .foregroundStyle(.white)
                                Text(state.currency)
                                    .font(.caption)
                                    .foregroundStyle(AppTheme.textSecondary)
                            }
                        }

                        DoibaniProgressBar(progress: goal.progressPercent / 100.0, color: AppTheme.emerald, height: 6)

                        HStack {
                            Text("\(state.language == "en" ? "Target" : "Țintă"): \(MoneyFormatter.format(goal.targetAmount, currency: state.currency))")
                                .font(.caption)
                                .foregroundStyle(AppTheme.textMuted)
                            Spacer()
                            Text("\(Int(goal.progressPercent.rounded()))% \(state.l10n.savedSuffix)")
                                .font(.caption.weight(.medium))
                                .foregroundStyle(AppTheme.textSecondary)
                        }
                    }
                }
                .onTapGesture {
                    selectedGoal = goal
                }
            }

            if !sheet.assets.isEmpty {
                Text(state.language == "en" ? "Accounts & Investments" : "Conturi & Investiții")
                    .font(.headline)
                    .foregroundStyle(.white)
                    .padding(.top, 6)

                ForEach(sheet.assets) { asset in
                    DoibaniCard {
                        HStack(spacing: 12) {
                            RoundedRectangle(cornerRadius: 12, style: .continuous)
                                .fill(Color.white.opacity(0.06))
                                .frame(width: 40, height: 40)
                                .overlay(Image(systemName: asset.icon).foregroundStyle(AppTheme.lavender))
                            VStack(alignment: .leading, spacing: 2) {
                                Text(asset.name)
                                    .font(.subheadline.weight(.semibold))
                                    .foregroundStyle(.white)
                                if let inst = asset.institution, !inst.isEmpty {
                                    Text(inst)
                                        .font(.caption)
                                        .foregroundStyle(AppTheme.textSecondary)
                                }
                            }
                            Spacer()
                            Text(MoneyFormatter.format(asset.balance, currency: state.currency))
                                .font(.headline.weight(.bold))
                                .foregroundStyle(.white)
                        }
                    }
                }
            }

            Button {
                showAddGoal = true
            } label: {
                Label(state.l10n.addGoal, systemImage: "plus")
                    .font(.headline.weight(.semibold))
                    .foregroundStyle(AppTheme.background)
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 15)
                    .background(AppTheme.lavender, in: Capsule())
            }
            .padding(.top, 4)

            Button {
                showAddAsset = true
            } label: {
                Label(state.l10n.addAsset, systemImage: "plus")
                    .font(.headline.weight(.semibold))
                    .foregroundStyle(.white)
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 15)
                    .background(AppTheme.surfaceElevated, in: Capsule())
                    .overlay(Capsule().stroke(AppTheme.cardBorder, lineWidth: 1))
            }
        }
    }

    // MARK: - Credite (Loans)
    private func loansSection(_ sheet: BalanceSheet) -> some View {
        VStack(alignment: .leading, spacing: 14) {
            DoibaniCard {
                VStack(alignment: .leading, spacing: 6) {
                    Text(state.l10n.totalDebt)
                        .font(.subheadline)
                        .foregroundStyle(AppTheme.textSecondary)
                    Text(MoneyFormatter.format(sheet.totalDebt, currency: state.currency))
                        .font(.system(size: 32, weight: .bold))
                        .foregroundStyle(.white)
                    Text("\(state.language == "en" ? "Monthly installments" : "Rate lunare"): \(MoneyFormatter.format(sheet.monthlyDebtService, currency: state.currency))")
                        .font(.caption)
                        .foregroundStyle(AppTheme.amber)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }

            ForEach(sheet.loans) { loan in
                DoibaniCard {
                    VStack(spacing: 12) {
                        HStack {
                            VStack(alignment: .leading, spacing: 3) {
                                Text(loan.name)
                                    .font(.headline)
                                    .foregroundStyle(.white)
                                Text("\(loan.lender ?? "") · \(loan.remainingMonths) \(state.language == "en" ? "months left" : "luni rămase")")
                                    .font(.caption)
                                    .foregroundStyle(AppTheme.textSecondary)
                            }
                            Spacer()
                            VStack(alignment: .trailing, spacing: 2) {
                                Text(MoneyFormatter.format(loan.remainingBalance, currency: state.currency))
                                    .font(.headline.weight(.bold))
                                    .foregroundStyle(.white)
                                Text("\(state.language == "en" ? "Installment" : "Rată"): \(MoneyFormatter.format(loan.monthlyInstallment, currency: state.currency))")
                                    .font(.caption2)
                                    .foregroundStyle(AppTheme.amber)
                            }
                        }

                        DoibaniProgressBar(progress: loan.progressPercent / 100.0, color: AppTheme.amber, height: 6)

                        HStack {
                            Text("\(Int(loan.progressPercent.rounded()))% \(state.language == "en" ? "repaid" : "rambursat")")
                                .font(.caption)
                                .foregroundStyle(AppTheme.textSecondary)
                            Spacer()
                            Button {
                                Task {
                                    let _: Loan? = try? await APIClient.shared.request(
                                        "POST",
                                        path: "/api/v1/balance/loans/\(loan.id)/pay",
                                        body: PayLoanPayload(
                                            amount: loan.monthlyInstallment,
                                            partnerId: loan.assignedPartnerId ?? state.household?.partners.first?.id ?? "",
                                            month: state.currentMonth
                                        )
                                    )
                                    await state.refreshAll()
                                    state.showToast(state.language == "en" ? "Installment recorded" : "Rată înregistrată")
                                }
                            } label: {
                                Text(state.l10n.payInstallment)
                                    .font(.caption.weight(.semibold))
                                    .foregroundStyle(AppTheme.background)
                                    .padding(.horizontal, 12)
                                    .padding(.vertical, 6)
                                    .background(AppTheme.lavender, in: Capsule())
                            }
                        }
                    }
                }
            }

            Button {
                showAddLoan = true
            } label: {
                Label(state.l10n.addLoan, systemImage: "plus")
                    .font(.headline.weight(.semibold))
                    .foregroundStyle(AppTheme.background)
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 15)
                    .background(AppTheme.lavender, in: Capsule())
            }
        }
    }

    // MARK: - Asigurări (Insurances)
    private func insurancesSection(_ sheet: BalanceSheet) -> some View {
        VStack(alignment: .leading, spacing: 14) {
            DoibaniCard {
                VStack(alignment: .leading, spacing: 6) {
                    Text(state.language == "en" ? "Monthly insurance cost" : "Cost lunar asigurări")
                        .font(.subheadline)
                        .foregroundStyle(AppTheme.textSecondary)
                    Text(MoneyFormatter.format(sheet.monthlyInsurance, currency: state.currency))
                        .font(.system(size: 30, weight: .bold))
                        .foregroundStyle(.white)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }

            ForEach(sheet.insurances) { ins in
                DoibaniCard {
                    HStack {
                        VStack(alignment: .leading, spacing: 4) {
                            Text(ins.name)
                                .font(.headline)
                                .foregroundStyle(.white)
                            Text("\(ins.provider) · \(ins.insuredPerson)")
                                .font(.caption)
                                .foregroundStyle(AppTheme.textSecondary)
                            Text("\(state.language == "en" ? "Renewal" : "Reînnoire"): \(ins.renewalDate)")
                                .font(.caption2)
                                .foregroundStyle(AppTheme.lavender)
                        }
                        Spacer()
                        VStack(alignment: .trailing, spacing: 3) {
                            Text(MoneyFormatter.format(ins.premiumAmount, currency: state.currency))
                                .font(.headline.weight(.bold))
                                .foregroundStyle(.white)
                            Text(ins.frequency == .annual ? (state.language == "en" ? "Annual" : "Anual") : (state.language == "en" ? "Monthly" : "Lunar"))
                                .font(.caption2)
                                .foregroundStyle(AppTheme.textSecondary)
                        }
                    }
                }
            }

            Button {
                showAddInsurance = true
            } label: {
                Label(state.l10n.addInsurance, systemImage: "plus")
                    .font(.headline.weight(.semibold))
                    .foregroundStyle(AppTheme.background)
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 15)
                    .background(AppTheme.lavender, in: Capsule())
            }
        }
    }
}
