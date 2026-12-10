import SwiftUI

struct IncomeCardView: View {
    @Environment(AppState.self) private var state
    let dashboard: MonthlyDashboard
    let onEdit: () -> Void
    let onViewCalculation: () -> Void

    var body: some View {
        DoibaniCard {
            VStack(alignment: .leading, spacing: 16) {
                HStack {
                    Text(state.l10n.ourIncomes(isCouple: state.isCoupleMode))
                        .font(.title3.weight(.semibold))
                        .foregroundStyle(.white)
                    Spacer()
                    Button(action: onEdit) {
                        Image(systemName: "pencil")
                            .font(.system(size: 15, weight: .medium))
                            .foregroundStyle(.white)
                            .frame(width: 38, height: 38)
                            .background(Circle().fill(Color.white.opacity(0.08)))
                    }
                }

                // Partner total headers (Andreea 8.700 lei | Alex 8.800 lei)
                HStack(spacing: 24) {
                    ForEach(dashboard.partnerSummaries) { p in
                        VStack(alignment: .leading, spacing: 4) {
                            Text(p.partnerName)
                                .font(.subheadline)
                                .foregroundStyle(AppTheme.textSecondary)
                            HStack(alignment: .firstTextBaseline, spacing: 3) {
                                Text(MoneyFormatter.numberOnly(p.incomePlanned))
                                    .font(.system(size: 24, weight: .bold))
                                    .foregroundStyle(.white)
                                Text(state.currency)
                                    .font(.caption)
                                    .foregroundStyle(AppTheme.textSecondary)
                            }
                        }
                    }
                    Spacer()
                }

                Divider().overlay(Color.white.opacity(0.08))

                // Planned vs Realized table
                VStack(alignment: .leading, spacing: 10) {
                    HStack {
                        Spacer()
                        Text(state.l10n.planned)
                            .font(.caption.weight(.medium))
                            .foregroundStyle(AppTheme.textSecondary)
                            .frame(width: 92, alignment: .trailing)
                        Text(state.l10n.realized)
                            .font(.caption.weight(.medium))
                            .foregroundStyle(AppTheme.textSecondary)
                            .frame(width: 92, alignment: .trailing)
                    }

                    ForEach(dashboard.partnerSummaries) { partner in
                        let entries = dashboard.incomes.filter { $0.partnerId == partner.partnerId }
                        if !entries.isEmpty {
                            Text(partner.partnerName)
                                .font(.subheadline.weight(.semibold))
                                .foregroundStyle(.white)
                                .padding(.top, 2)

                            ForEach(entries) { entry in
                                HStack {
                                    Text(entry.label)
                                        .font(.subheadline)
                                        .foregroundStyle(AppTheme.textSecondary)
                                    Spacer()
                                    amountCell(entry.plannedAmount)
                                        .frame(width: 92, alignment: .trailing)
                                    amountCell(entry.realizedAmount)
                                        .frame(width: 92, alignment: .trailing)
                                }
                            }
                        }
                    }
                }

                Divider().overlay(Color.white.opacity(0.08))

                Button(action: onViewCalculation) {
                    HStack {
                        Text(state.l10n.viewCalculation)
                            .font(.subheadline.weight(.medium))
                            .foregroundStyle(.white)
                        Spacer()
                        Image(systemName: "chevron.right")
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(AppTheme.lavender)
                    }
                }
            }
        }
    }

    private func amountCell(_ amount: Double) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 2) {
            Text(MoneyFormatter.numberOnly(amount))
                .font(.subheadline.weight(.semibold))
                .foregroundStyle(.white)
            Text(state.currency)
                .font(.caption2)
                .foregroundStyle(AppTheme.textSecondary)
        }
    }
}
