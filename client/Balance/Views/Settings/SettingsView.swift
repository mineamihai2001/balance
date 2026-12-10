import SwiftUI

struct SettingsView: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss

    @State private var inviteCodeInput = ""
    @State private var serverURLInput = APIClient.shared.baseURL
    @State private var partner2Name = ""

    var body: some View {
        NavigationStack {
            Form {
                if let hh = state.household {
                    Section(state.language == "en" ? "Household Mode" : "Mod gospodărie") {
                        Picker(state.language == "en" ? "Account type" : "Tip cont", selection: Binding(
                            get: { hh.mode },
                            set: { newMode in
                                Task { await updateMode(newMode) }
                            }
                        )) {
                            Text(state.l10n.coupleMode).tag(HouseholdMode.couple)
                            Text(state.l10n.singleMode).tag(HouseholdMode.single)
                        }
                        .pickerStyle(.segmented)

                        if hh.mode == .couple {
                            HStack {
                                Text(state.language == "en" ? "Partner Invite Code" : "Cod invitație partener")
                                Spacer()
                                Text(hh.inviteCode)
                                    .font(.headline.monospaced())
                                    .foregroundStyle(AppTheme.lavender)
                            }

                            if hh.partners.count >= 2 {
                                HStack {
                                    TextField("Nume partener", text: $partner2Name)
                                    Button("Salvează") {
                                        Task { await savePartnerName() }
                                    }
                                    .foregroundStyle(AppTheme.lavender)
                                }
                            }
                        }
                    }

                    Section(state.language == "en" ? "Join a Partner's Household" : "Alătură-te unui partener") {
                        TextField(state.language == "en" ? "Invite code" : "Cod invitație", text: $inviteCodeInput)
                            .textInputAutocapitalization(.characters)
                        Button(state.language == "en" ? "Join Household" : "Intră în gospodărie") {
                            Task { await joinHousehold() }
                        }
                        .disabled(inviteCodeInput.trimmingCharacters(in: .whitespaces).isEmpty)
                    }
                }

                Section(state.l10n.languageLabel) {
                    Picker(state.l10n.languageLabel, selection: Binding(
                        get: { state.language },
                        set: { newLang in
                            Task { await state.updateLanguage(newLang) }
                        }
                    )) {
                        Text("Română").tag("ro")
                        Text("English").tag("en")
                    }
                    .pickerStyle(.segmented)
                }

                Section("Server Backend URL") {
                    TextField("http://localhost:8080", text: $serverURLInput)
                        .textInputAutocapitalization(.never)
                        .autocorrectionDisabled()
                    Button(state.language == "en" ? "Save Server URL" : "Salvează URL Server") {
                        state.serverURL = serverURLInput
                        state.showToast("URL salvat")
                    }
                }

                Section {
                    Button(role: .destructive) {
                        state.logout()
                        dismiss()
                    } label: {
                        Text(state.l10n.logout)
                    }
                }
            }
            .navigationTitle(state.l10n.settings)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button("Done") { dismiss() }
                }
            }
            .onAppear {
                if let partners = state.household?.partners, partners.count >= 2 {
                    partner2Name = partners[1].name
                }
            }
        }
    }

    private func updateMode(_ mode: HouseholdMode) async {
        guard let hh = state.household else { return }
        let res: Household? = try? await APIClient.shared.request(
            "PUT",
            path: "/api/v1/household",
            body: UpdateHouseholdPayload(name: hh.name, mode: mode.rawValue, currency: hh.currency, partners: hh.partners)
        )
        if let res {
            state.household = res
            await state.refreshAll()
        }
    }

    private func savePartnerName() async {
        guard var hh = state.household, hh.partners.count >= 2 else { return }
        hh.partners[1].name = partner2Name
        let res: Household? = try? await APIClient.shared.request(
            "PUT",
            path: "/api/v1/household",
            body: UpdateHouseholdPayload(name: hh.name, mode: hh.mode.rawValue, currency: hh.currency, partners: hh.partners)
        )
        if let res {
            state.household = res
            await state.refreshAll()
            state.showToast("Partener actualizat")
        }
    }

    private func joinHousehold() async {
        let res: AuthResponse? = try? await APIClient.shared.request(
            "POST",
            path: "/api/v1/auth/join-household",
            body: JoinHouseholdPayload(inviteCode: inviteCodeInput)
        )
        if let res, let token = res.token {
            APIClient.shared.authToken = token
            state.user = res.user
            state.household = res.household
            await state.refreshAll()
            dismiss()
        }
    }
}
