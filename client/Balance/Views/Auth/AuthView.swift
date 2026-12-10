import SwiftUI

struct AuthView: View {
    @Environment(AppState.self) private var state

    @State private var isRegisterMode = false
    @State private var email = ""
    @State private var password = ""
    @State private var name = ""
    @State private var partnerName = "Andreea"
    @State private var mode: HouseholdMode = .couple
    @State private var seedDemoOnRegister = true
    @State private var showServerConfig = false
    @State private var serverInput = APIClient.shared.baseURL

    var body: some View {
        ScrollView {
            VStack(spacing: 24) {
                // Hero header matching Doibani branding
                VStack(spacing: 10) {
                    Text("doibani")
                        .font(.system(size: 32, weight: .bold, design: .rounded))
                        .foregroundStyle(.white)
                    Text("Cine ce plătește,\nclar pentru amândoi.")
                        .font(.system(size: 26, weight: .bold))
                        .multilineTextAlignment(.center)
                        .foregroundStyle(AppTheme.lavender)
                    Text("Buget 50/30/20, obiective și decontare automată.")
                        .font(.subheadline)
                        .foregroundStyle(AppTheme.textSecondary)
                }
                .padding(.top, 36)

                // Instant Demo Button (for immediate local sandbox testing)
                Button {
                    Task { await state.startDemoSession() }
                } label: {
                    HStack(spacing: 10) {
                        Image(systemName: "sparkles")
                        Text("Intră instant în Cont Demo (Alex & Andreea)")
                            .fontWeight(.semibold)
                    }
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 15)
                    .background(AppTheme.lavender, in: Capsule())
                    .foregroundStyle(AppTheme.background)
                }
                .disabled(state.isLoading)

                // Segmented Login / Register
                DoibaniCard {
                    VStack(spacing: 16) {
                        Picker("", selection: $isRegisterMode) {
                            Text("Autentificare").tag(false)
                            Text("Cont nou").tag(true)
                        }
                        .pickerStyle(.segmented)

                        if isRegisterMode {
                            TextField("Numele tău (ex. Alex)", text: $name)
                                .textFieldStyle(DoibaniTextFieldStyle())

                            Picker("Tip cont", selection: $mode) {
                                Text("Cont de cuplu").tag(HouseholdMode.couple)
                                Text("Cont Single").tag(HouseholdMode.single)
                            }
                            .pickerStyle(.segmented)

                            if mode == .couple {
                                TextField("Nume partener (ex. Andreea)", text: $partnerName)
                                    .textFieldStyle(DoibaniTextFieldStyle())
                            }
                        }

                        TextField("Email", text: $email)
                            .keyboardType(.emailAddress)
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled()
                            .textFieldStyle(DoibaniTextFieldStyle())

                        SecureField("Parolă (min. 6 caractere)", text: $password)
                            .textFieldStyle(DoibaniTextFieldStyle())

                        if isRegisterMode {
                            Toggle("Adaugă date inițiale exemplu", isOn: $seedDemoOnRegister)
                                .font(.subheadline)
                                .tint(AppTheme.lavender)
                        }

                        if let err = state.errorMessage {
                            Text(err)
                                .font(.caption)
                                .foregroundStyle(AppTheme.coral)
                                .frame(maxWidth: .infinity, alignment: .leading)
                        }

                        Button {
                            Task {
                                if isRegisterMode {
                                    await state.register(
                                        email: email,
                                        password: password,
                                        name: name.isEmpty ? "Alex" : name,
                                        mode: mode,
                                        partnerName: partnerName,
                                        seedDemo: seedDemoOnRegister
                                    )
                                } else {
                                    await state.login(email: email, password: password)
                                }
                            }
                        } label: {
                            HStack {
                                if state.isLoading {
                                    ProgressView().tint(AppTheme.background)
                                } else {
                                    Text(isRegisterMode ? "Creează cont" : "Intră în cont")
                                        .fontWeight(.semibold)
                                }
                            }
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 14)
                            .background(Color.white.opacity(0.14), in: Capsule())
                            .foregroundStyle(.white)
                        }
                        .disabled(state.isLoading || email.isEmpty || password.isEmpty)
                    }
                }

                // Server URL toggle (switch between localhost:8080 Docker sandbox & Render live URL)
                DisclosureGroup("Server Backend URL", isExpanded: $showServerConfig) {
                    VStack(alignment: .leading, spacing: 10) {
                        TextField("http://localhost:8080", text: $serverInput)
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled()
                            .textFieldStyle(DoibaniTextFieldStyle())
                        Button("Salvează URL Server") {
                            state.serverURL = serverInput
                            state.showToast("Server URL actualizat")
                        }
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(AppTheme.lavender)
                    }
                    .padding(.top, 8)
                }
                .tint(AppTheme.textSecondary)
                .font(.footnote)
                .foregroundStyle(AppTheme.textSecondary)
                .padding(.horizontal, 4)
            }
            .padding(.horizontal, 20)
            .padding(.bottom, 40)
        }
    }
}

struct DoibaniTextFieldStyle: TextFieldStyle {
    func _body(configuration: TextField<Self._Label>) -> some View {
        configuration
            .padding(.horizontal, 14)
            .padding(.vertical, 12)
            .background(
                RoundedRectangle(cornerRadius: 12, style: .continuous)
                    .fill(Color.white.opacity(0.06))
                    .overlay(
                        RoundedRectangle(cornerRadius: 12, style: .continuous)
                            .stroke(Color.white.opacity(0.10), lineWidth: 1)
                    )
            )
            .foregroundStyle(.white)
    }
}
