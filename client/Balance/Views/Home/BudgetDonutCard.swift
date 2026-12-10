import SwiftUI

struct BudgetDonutCard: View {
    @Environment(AppState.self) private var state
    let dashboard: MonthlyDashboard

    private var segments: [DonutSegment] {
        dashboard.categoryBreakdown.map {
            DonutSegment(value: $0.realizedAmount, color: AppTheme.categoryColor($0.category))
        }
    }

    var body: some View {
        DoibaniCard {
            VStack(alignment: .leading, spacing: 18) {
                Text(state.l10n.ourBudget(isCouple: state.isCoupleMode))
                    .font(.title3.weight(.semibold))
                    .foregroundStyle(.white)

                HStack(spacing: 24) {
                    DonutChartView(segments: segments, lineWidth: 20)
                        .frame(width: 118, height: 118)

                    VStack(alignment: .leading, spacing: 4) {
                        Text(state.l10n.realized)
                            .font(.caption)
                            .foregroundStyle(AppTheme.textSecondary)
                        Text(MoneyFormatter.numberOnly(dashboard.totalExpensesRealized))
                            .font(.system(size: 30, weight: .bold))
                            .foregroundStyle(.white)
                        Text(state.currency)
                            .font(.subheadline)
                            .foregroundStyle(AppTheme.textSecondary)
                    }
                    Spacer()
                }
                .padding(.vertical, 4)

                VStack(spacing: 10) {
                    ForEach(dashboard.categoryBreakdown) { cat in
                        HStack {
                            Circle()
                                .fill(AppTheme.categoryColor(cat.category))
                                .frame(width: 8, height: 8)
                            Text(state.l10n.sharedSuffix(cat.category))
                                .font(.subheadline)
                                .foregroundStyle(.white)
                            Spacer()
                            Text(MoneyFormatter.format(cat.realizedAmount, currency: state.currency))
                                .font(.subheadline.weight(.semibold))
                                .foregroundStyle(.white)
                            Text("\(Int(cat.percentOfRealized.rounded()))%")
                                .font(.subheadline)
                                .foregroundStyle(AppTheme.textSecondary)
                                .frame(width: 42, alignment: .trailing)
                        }
                    }
                }
            }
        }
    }
}
