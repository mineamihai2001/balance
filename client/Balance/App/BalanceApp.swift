import SwiftUI

@main
struct BalanceApp: App {
    @State private var appState = AppState()

    var body: some Scene {
        WindowGroup {
            RootView()
                .environment(appState)
                .preferredColorScheme(.dark)
        }
    }
}

struct RootView: View {
    @Environment(AppState.self) private var state

    var body: some View {
        ZStack {
            AppTheme.background.ignoresSafeArea()

            if state.isAuthenticated {
                MainTabShell()
            } else {
                AuthView()
            }

            if let toast = state.toastMessage {
                VStack {
                    Spacer()
                    Text(toast)
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(.white)
                        .padding(.horizontal, 18)
                        .padding(.vertical, 10)
                        .background(AppTheme.surfaceElevated, in: Capsule())
                        .overlay(Capsule().stroke(AppTheme.lavender.opacity(0.4), lineWidth: 1))
                        .padding(.bottom, 96)
                }
                .transition(.move(edge: .bottom).combined(with: .opacity))
            }
        }
        .animation(.easeInOut(duration: 0.25), value: state.toastMessage)
    }
}

struct MainTabShell: View {
    @Environment(AppState.self) private var state

    var body: some View {
        ZStack(alignment: .bottom) {
            AppTheme.background.ignoresSafeArea()

            // Subtle Doibani aurora glow in top-right
            RadialGradient(
                colors: [AppTheme.lavender.opacity(0.22), Color.clear],
                center: .topTrailing,
                startRadius: 20,
                endRadius: 340
            )
            .ignoresSafeArea()

            Group {
                switch state.selectedTab {
                case .home:
                    HomeView()
                case .balance:
                    BalanceView()
                case .history:
                    HistoryView()
                case .stats:
                    StatsView()
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)

            GlassTabBar()
                .padding(.horizontal, 20)
                .padding(.bottom, 8)
        }
    }
}
