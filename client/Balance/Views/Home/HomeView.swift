import SwiftUI

struct HomeView: View {
    @Environment(AppState.self) private var state

    @State private var showSettings = false
    @State private var showIncomeEditor = false
    @State private var showCalculation = false
    @State private var showAddExpense = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                headerBar

                if let dash = state.dashboard {
                    IncomeCardView(
                        dashboard: dash,
                        onEdit: { showIncomeEditor = true },
                        onViewCalculation: { showCalculation = true }
                    )

                    BudgetDonutCard(dashboard: dash)

                    MonthlyPlanningSection(
                        dashboard: dash,
                        onAddExpense: { showAddExpense = true }
                    )
                } else if state.isLoading {
                    ProgressView()
                        .tint(AppTheme.lavender)
                        .frame(maxWidth: .infinity, minHeight: 260)
                }
            }
            .padding(.horizontal, 18)
            .padding(.top, 10)
            .padding(.bottom, 105)
        }
        .refreshable {
            await state.refreshAll()
        }
        .sheet(isPresented: $showSettings) {
            SettingsView()
        }
        .sheet(isPresented: $showIncomeEditor) {
            IncomeEditorSheet()
        }
        .sheet(isPresented: $showCalculation) {
            CalculationSheet()
        }
        .sheet(isPresented: $showAddExpense) {
            AddExpenseSheet()
        }
    }

    private var headerBar: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                HStack(spacing: 12) {
                    PartnerAvatar(
                        name: state.user?.name ?? "A",
                        colorHex: state.user?.avatarColor ?? "5B9BD5",
                        size: 38
                    )
                    Text(state.l10n.hello(state.user?.name ?? "Alex"))
                        .font(.headline.weight(.medium))
                        .foregroundStyle(.white)
                }

                Spacer()

                Button {
                    showSettings = true
                } label: {
                    Image(systemName: "gearshape")
                        .font(.system(size: 16, weight: .medium))
                        .foregroundStyle(.white)
                        .frame(width: 40, height: 40)
                        .background(Circle().fill(Color.white.opacity(0.08)))
                        .overlay(Circle().stroke(AppTheme.cardBorder, lineWidth: 1))
                }
            }

            HStack {
                HStack(spacing: 10) {
                    Button {
                        Task { await state.changeMonth(by: -1) }
                    } label: {
                        Image(systemName: "chevron.left")
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(AppTheme.textSecondary)
                            .padding(6)
                    }

                    Text(MonthHelper.displayName(state.currentMonth, language: state.language))
                        .font(.system(size: 24, weight: .bold))
                        .foregroundStyle(.white)

                    Button {
                        Task { await state.changeMonth(by: 1) }
                    } label: {
                        Image(systemName: "chevron.right")
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(AppTheme.textSecondary)
                            .padding(6)
                    }
                }

                Spacer()

                Button {
                    Task { await state.rolloverFromPreviousMonth() }
                } label: {
                    Image(systemName: "calendar.badge.clock")
                        .font(.system(size: 16, weight: .medium))
                        .foregroundStyle(.white)
                        .frame(width: 40, height: 40)
                        .background(Circle().fill(Color.white.opacity(0.08)))
                        .overlay(Circle().stroke(AppTheme.cardBorder, lineWidth: 1))
                }
                .accessibilityLabel("Copiază recurențele din luna anterioară")
            }
        }
    }
}
