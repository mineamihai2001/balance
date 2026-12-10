import SwiftUI

struct StatsView: View {
    @Environment(AppState.self) private var state
    @State private var expandedMonths: Set<String> = []

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                VStack(alignment: .leading, spacing: 8) {
                    Text(state.l10n.tabStats)
                        .font(.system(size: 30, weight: .bold))
                        .foregroundStyle(.white)

                    HStack(spacing: 12) {
                        legendDot(AppTheme.lavender, "\(state.l10n.needs) · 50%")
                        legendDot(AppTheme.amber, "\(state.l10n.wants) · 30%")
                        legendDot(AppTheme.emerald, "\(state.l10n.savings) · 20%")
                    }
                    .font(.caption)
                }
                .padding(.top, 14)

                if let stats = state.stats {
                    // CoupleScore card
                    coupleScoreCard(stats.coupleScore)

                    Text(state.l10n.currentMonth)
                        .font(.title3.weight(.semibold))
                        .foregroundStyle(.white)

                    currentMonthCard(stats.currentMonth)

                    if !stats.previousMonths.isEmpty {
                        Text(state.l10n.previousMonths)
                            .font(.title3.weight(.semibold))
                            .foregroundStyle(.white)

                        ForEach(stats.previousMonths) { prev in
                            previousMonthRow(prev)
                        }
                    }
                } else {
                    ProgressView().tint(AppTheme.lavender).frame(maxWidth: .infinity, minHeight: 220)
                }
            }
            .padding(.horizontal, 18)
            .padding(.bottom, 105)
        }
        .refreshable {
            await state.refreshStats()
        }
    }

    private func legendDot(_ color: Color, _ text: String) -> some View {
        HStack(spacing: 5) {
            Circle().fill(color).frame(width: 7, height: 7)
            Text(text).foregroundStyle(AppTheme.textSecondary)
        }
    }

    private func coupleScoreCard(_ cs: CoupleScore) -> some View {
        DoibaniCard {
            HStack(spacing: 18) {
                ZStack {
                    Circle()
                        .stroke(Color.white.opacity(0.08), lineWidth: 9)
                    Circle()
                        .trim(from: 0, to: Double(cs.score) / 100.0)
                        .stroke(AppTheme.emerald, style: StrokeStyle(lineWidth: 9, lineCap: .round))
                        .rotationEffect(.degrees(-90))
                    VStack(spacing: 0) {
                        Text("\(cs.score)")
                            .font(.title2.weight(.bold))
                            .foregroundStyle(.white)
                        Text("/100")
                            .font(.caption2)
                            .foregroundStyle(AppTheme.textSecondary)
                    }
                }
                .frame(width: 74, height: 74)

                VStack(alignment: .leading, spacing: 5) {
                    HStack {
                        Text(state.l10n.coupleScore)
                            .font(.headline)
                            .foregroundStyle(.white)
                        Spacer()
                        Text(state.language == "en" ? cs.labelEn : cs.labelRo)
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(AppTheme.emerald)
                    }
                    Text("\(state.language == "en" ? "Savings rate" : "Rată economisire"): \(Int(cs.actualSavingsRate.rounded()))% · \(String(format: "%.1f", cs.emergencyMonthsCovered)) \(state.language == "en" ? "mo emergency" : "luni fond urgență")")
                        .font(.caption)
                        .foregroundStyle(AppTheme.textSecondary)
                }
            }
        }
    }

    private func currentMonthCard(_ dash: MonthlyDashboard) -> some View {
        let plannedSegments = dash.categoryBreakdown.map {
            DonutSegment(value: $0.plannedAmount, color: AppTheme.categoryColor($0.category))
        }
        let realSegments = dash.categoryBreakdown.map {
            DonutSegment(value: $0.realizedAmount, color: AppTheme.categoryColor($0.category))
        }

        return DoibaniCard {
            VStack(alignment: .leading, spacing: 18) {
                Text(MonthHelper.displayName(dash.month, language: state.language))
                    .font(.headline)
                    .foregroundStyle(.white)

                HStack(spacing: 24) {
                    VStack(spacing: 8) {
                        DonutChartView(segments: plannedSegments, lineWidth: 18)
                            .frame(width: 112, height: 112)
                        Text(state.l10n.planned)
                            .font(.caption)
                            .foregroundStyle(AppTheme.textSecondary)
                        Text(MoneyFormatter.format(dash.totalExpensesPlanned, currency: state.currency))
                            .font(.headline.weight(.bold))
                            .foregroundStyle(.white)
                    }
                    .frame(maxWidth: .infinity)

                    VStack(spacing: 8) {
                        DonutChartView(segments: realSegments, lineWidth: 18)
                            .frame(width: 112, height: 112)
                        Text(state.l10n.real)
                            .font(.caption)
                            .foregroundStyle(AppTheme.textSecondary)
                        Text(MoneyFormatter.format(dash.totalExpensesRealized, currency: state.currency))
                            .font(.headline.weight(.bold))
                            .foregroundStyle(.white)
                    }
                    .frame(maxWidth: .infinity)
                }

                VStack(spacing: 14) {
                    ForEach(dash.categoryBreakdown) { cat in
                        let color = AppTheme.categoryColor(cat.category)
                        let ratio = cat.plannedAmount > 0 ? cat.realizedAmount / cat.plannedAmount : 0

                        VStack(spacing: 6) {
                            HStack {
                                Circle().fill(color).frame(width: 7, height: 7)
                                Text("\(catLabel(cat.category)) · \(Int(cat.targetPercent))%")
                                    .font(.subheadline.weight(.medium))
                                    .foregroundStyle(.white)
                                Spacer()
                                VStack(alignment: .trailing, spacing: 2) {
                                    Text(MoneyFormatter.format(cat.realizedAmount, currency: state.currency))
                                        .font(.subheadline.weight(.bold))
                                        .foregroundStyle(.white)
                                    Text("\(state.language == "en" ? "of" : "din") \(MoneyFormatter.format(cat.plannedAmount, currency: state.currency)) \(state.language == "en" ? "planned" : "planificați")")
                                        .font(.caption2)
                                        .foregroundStyle(AppTheme.textSecondary)
                                }
                            }
                            DoibaniProgressBar(progress: ratio, color: color, height: 6)
                        }
                    }
                }
            }
        }
    }

    private func previousMonthRow(_ prev: MonthStatSummary) -> some View {
        let expanded = expandedMonths.contains(prev.month)
        return DoibaniCard {
            VStack(spacing: 12) {
                Button {
                    withAnimation(.easeInOut(duration: 0.2)) {
                        if expanded { expandedMonths.remove(prev.month) } else { expandedMonths.insert(prev.month) }
                    }
                } label: {
                    HStack {
                        Text(MonthHelper.displayName(prev.month, language: state.language))
                            .font(.headline)
                            .foregroundStyle(.white)
                        Spacer()
                        Text(MoneyFormatter.format(prev.totalExpensesRealized, currency: state.currency))
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(AppTheme.textSecondary)
                        Image(systemName: expanded ? "chevron.up" : "chevron.down")
                            .font(.caption)
                            .foregroundStyle(AppTheme.textSecondary)
                    }
                }
                .buttonStyle(.plain)

                if expanded {
                    ForEach(prev.categoryBreakdown) { cat in
                        HStack {
                            Circle().fill(AppTheme.categoryColor(cat.category)).frame(width: 7, height: 7)
                            Text(catLabel(cat.category)).font(.caption).foregroundStyle(AppTheme.textSecondary)
                            Spacer()
                            Text("\(MoneyFormatter.format(cat.realizedAmount, currency: state.currency)) / \(MoneyFormatter.format(cat.plannedAmount, currency: state.currency))")
                                .font(.caption.weight(.semibold))
                                .foregroundStyle(.white)
                        }
                    }
                }
            }
        }
    }

    private func catLabel(_ cat: BudgetCategory) -> String {
        switch cat {
        case .needs: return state.l10n.needs
        case .wants: return state.l10n.wants
        case .savings: return state.l10n.savings
        }
    }
}
