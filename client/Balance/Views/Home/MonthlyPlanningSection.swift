import SwiftUI

struct MonthlyPlanningSection: View {
    @Environment(AppState.self) private var state
    let dashboard: MonthlyDashboard
    let onAddExpense: () -> Void

    @State private var expandedPartners: Set<String> = []
    @State private var selectedExpense: PlannedExpense?

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Text(state.l10n.monthlyPlanning)
                    .font(.title3.weight(.bold))
                    .foregroundStyle(.white)
                Spacer()
                Button(action: onAddExpense) {
                    HStack(spacing: 6) {
                        Image(systemName: "plus")
                            .font(.subheadline.weight(.bold))
                        Text(state.l10n.add)
                            .font(.subheadline.weight(.semibold))
                    }
                    .foregroundStyle(AppTheme.background)
                    .padding(.horizontal, 16)
                    .padding(.vertical, 10)
                    .background(AppTheme.lavender, in: Capsule())
                }
            }

            ForEach(dashboard.partnerSummaries) { partner in
                let isExpanded = expandedPartners.contains(partner.partnerId) ||
                    (expandedPartners.isEmpty && partner.partnerId == dashboard.partnerSummaries.first?.partnerId)
                let partnerExpenses = dashboard.expenses.filter { $0.assignedPartnerId == partner.partnerId }

                VStack(spacing: 12) {
                    Button {
                        withAnimation(.easeInOut(duration: 0.2)) {
                            if expandedPartners.contains(partner.partnerId) {
                                expandedPartners.remove(partner.partnerId)
                            } else {
                                expandedPartners.insert(partner.partnerId)
                            }
                        }
                    } label: {
                        HStack(spacing: 12) {
                            PartnerAvatar(name: partner.partnerName, colorHex: partner.avatarColor, size: 36)
                            VStack(alignment: .leading, spacing: 2) {
                                Text(partner.partnerName)
                                    .font(.headline)
                                    .foregroundStyle(.white)
                                Text(state.l10n.planned)
                                    .font(.caption)
                                    .foregroundStyle(AppTheme.textSecondary)
                            }
                            Spacer()
                            HStack(alignment: .firstTextBaseline, spacing: 3) {
                                Text(MoneyFormatter.numberOnly(partner.expensesPlanned))
                                    .font(.headline.weight(.bold))
                                    .foregroundStyle(.white)
                                Text(state.currency)
                                    .font(.caption)
                                    .foregroundStyle(AppTheme.textSecondary)
                            }
                            Image(systemName: isExpanded ? "chevron.up" : "chevron.down")
                                .font(.caption.weight(.semibold))
                                .foregroundStyle(AppTheme.textSecondary)
                        }
                        .padding(.vertical, 6)
                    }
                    .buttonStyle(.plain)

                    if isExpanded {
                        ForEach(BudgetCategory.allCases) { category in
                            let items = partnerExpenses.filter { $0.category == category }
                            if !items.isEmpty {
                                categoryBlock(category: category, items: items)
                            }
                        }

                        if partnerExpenses.isEmpty {
                            Text(state.language == "en" ? "No planned expenses yet." : "Nicio cheltuială planificată încă.")
                                .font(.caption)
                                .foregroundStyle(AppTheme.textMuted)
                                .padding(.vertical, 8)
                        }
                    }
                }
            }
        }
        .onAppear {
            if expandedPartners.isEmpty {
                for p in dashboard.partnerSummaries {
                    expandedPartners.insert(p.partnerId)
                }
            }
        }
        .sheet(item: $selectedExpense) { exp in
            ExpenseDetailSheet(expense: exp)
        }
    }

    private func categoryBlock(category: BudgetCategory, items: [PlannedExpense]) -> some View {
        let catPlanned = items.reduce(0) { $0 + $1.plannedAmount }
        return VStack(alignment: .leading, spacing: 10) {
            HStack {
                Circle()
                    .fill(AppTheme.categoryColor(category))
                    .frame(width: 7, height: 7)
                Text(categoryTitle(category))
                    .font(.subheadline.weight(.medium))
                    .foregroundStyle(.white)
                Spacer()
                Text(MoneyFormatter.format(catPlanned, currency: state.currency))
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(AppTheme.textSecondary)
            }
            .padding(.top, 4)

            ForEach(items) { item in
                expenseCard(item)
            }
        }
    }

    private func expenseCard(_ item: PlannedExpense) -> some View {
        let color = AppTheme.categoryColor(item.category)
        let statusText: String = {
            if item.isFullyPaid { return state.l10n.paidFull }
            if item.isPartiallyPaid { return state.l10n.paidPartial }
            return state.l10n.unpaid
        }()

        return DoibaniCard {
            VStack(spacing: 12) {
                HStack(spacing: 12) {
                    RoundedRectangle(cornerRadius: 12, style: .continuous)
                        .fill(Color.white.opacity(0.06))
                        .frame(width: 42, height: 42)
                        .overlay(
                            Image(systemName: item.icon)
                                .font(.system(size: 16))
                                .foregroundStyle(color)
                        )

                    VStack(alignment: .leading, spacing: 3) {
                        Text(item.title)
                            .font(.headline.weight(.medium))
                            .foregroundStyle(.white)
                        if item.scope == .personal {
                            Text(state.language == "en" ? "Personal" : "Individuală")
                                .font(.caption2)
                                .foregroundStyle(AppTheme.textMuted)
                        }
                    }

                    Spacer()

                    VStack(alignment: .trailing, spacing: 2) {
                        Text(state.l10n.planned)
                            .font(.caption2)
                            .foregroundStyle(AppTheme.textSecondary)
                        HStack(alignment: .firstTextBaseline, spacing: 2) {
                            Text(MoneyFormatter.numberOnly(item.plannedAmount))
                                .font(.headline.weight(.bold))
                                .foregroundStyle(.white)
                            Text(state.currency)
                                .font(.caption2)
                                .foregroundStyle(AppTheme.textSecondary)
                        }
                    }
                }

                HStack {
                    Text(statusText)
                        .font(.caption)
                        .foregroundStyle(AppTheme.textSecondary)

                    Spacer()

                    Text("\(state.l10n.paid): \(MoneyFormatter.format(item.paidAmount, currency: state.currency))")
                        .font(.caption)
                        .foregroundStyle(AppTheme.textSecondary)

                    Button {
                        Task { await state.toggleExpensePaid(item) }
                    } label: {
                        ZStack {
                            Circle()
                                .fill(item.isFullyPaid ? color : Color.clear)
                                .frame(width: 24, height: 24)
                            Circle()
                                .stroke(item.isFullyPaid ? color : Color.white.opacity(0.25), lineWidth: 1.5)
                                .frame(width: 24, height: 24)
                            if item.isFullyPaid {
                                Image(systemName: "checkmark")
                                    .font(.system(size: 11, weight: .bold))
                                    .foregroundStyle(AppTheme.background)
                            }
                        }
                    }
                    .buttonStyle(.plain)
                }

                DoibaniProgressBar(progress: item.progressRatio, color: color, height: 5)
            }
        }
        .onTapGesture {
            selectedExpense = item
        }
    }

    private func categoryTitle(_ cat: BudgetCategory) -> String {
        switch cat {
        case .needs: return state.l10n.needs
        case .wants: return state.l10n.wants
        case .savings: return state.l10n.savings
        }
    }
}
