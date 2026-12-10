import SwiftUI

struct GlassTabBar: View {
    @Environment(AppState.self) private var state

    private var items: [(tab: MainTab, title: String, icon: String)] {
        let l = state.l10n
        return [
            (.home, l.tabHome, "house"),
            (.balance, l.tabBalance, "chart.bar"),
            (.history, l.tabHistory, "doc.text"),
            (.stats, l.tabStats, "chart.pie")
        ]
    }

    var body: some View {
        HStack(spacing: 4) {
            ForEach(items, id: \.tab) { item in
                let isSelected = state.selectedTab == item.tab
                Button {
                    withAnimation(.spring(response: 0.28, dampingFraction: 0.8)) {
                        state.selectedTab = item.tab
                    }
                } label: {
                    VStack(spacing: 4) {
                        Image(systemName: isSelected ? "\(item.icon).fill" : item.icon)
                            .font(.system(size: 18, weight: .medium))
                        Text(item.title)
                            .font(.system(size: 11, weight: isSelected ? .semibold : .regular))
                    }
                    .foregroundStyle(isSelected ? AppTheme.lavender : AppTheme.textSecondary)
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 8)
                    .background(
                        Group {
                            if isSelected {
                                Capsule()
                                    .fill(Color.white.opacity(0.08))
                            }
                        }
                    )
                }
                .buttonStyle(.plain)
            }
        }
        .padding(.horizontal, 10)
        .padding(.vertical, 6)
        .background(
            Capsule()
                .fill(AppTheme.surfaceElevated.opacity(0.95))
                .overlay(Capsule().stroke(Color.white.opacity(0.10), lineWidth: 1))
                .shadow(color: .black.opacity(0.45), radius: 18, y: 8)
        )
    }
}
