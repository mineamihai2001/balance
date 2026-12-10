import Foundation

enum APIError: LocalizedError {
    case invalidURL
    case serverError(String)
    case unauthorized
    case decodingError

    var errorDescription: String? {
        switch self {
        case .invalidURL: return "Invalid server URL"
        case .serverError(let msg): return msg
        case .unauthorized: return "Session expired. Please log in again."
        case .decodingError: return "Failed to parse server response"
        }
    }
}

final class APIClient {
    static let shared = APIClient()

    private let decoder: JSONDecoder = {
        let d = JSONDecoder()
        return d
    }()

    private let encoder = JSONEncoder()

    var baseURL: String {
        get {
            UserDefaults.standard.string(forKey: "balance_server_url") ?? "http://localhost:8080"
        }
        set {
            let trimmed = newValue.trimmingCharacters(in: .whitespacesAndNewlines)
                .trimmingCharacters(in: CharacterSet(charactersIn: "/"))
            UserDefaults.standard.set(trimmed.isEmpty ? "http://localhost:8080" : trimmed, forKey: "balance_server_url")
        }
    }

    var authToken: String? {
        get { UserDefaults.standard.string(forKey: "balance_jwt_token") }
        set { UserDefaults.standard.set(newValue, forKey: "balance_jwt_token") }
    }

    func request<T: Decodable>(
        _ method: String,
        path: String,
        body: Encodable? = nil,
        requiresAuth: Bool = true
    ) async throws -> T {
        guard let url = URL(string: "\(baseURL)\(path)") else {
            throw APIError.invalidURL
        }

        var req = URLRequest(url: url)
        req.httpMethod = method
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        if requiresAuth, let token = authToken {
            req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }

        if let body {
            req.httpBody = try encoder.encode(AnyEncodable(body))
        }

        let (data, response) = try await URLSession.shared.data(for: req)
        guard let http = response as? HTTPURLResponse else {
            throw APIError.serverError("No HTTP response")
        }

        if http.statusCode == 401 {
            throw APIError.unauthorized
        }

        if !(200...299).contains(http.statusCode) {
            if let errDict = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
               let msg = errDict["error"] as? String {
                throw APIError.serverError(msg)
            }
            throw APIError.serverError("HTTP \(http.statusCode)")
        }

        if T.self == EmptyResponse.self {
            return EmptyResponse() as! T
        }

        do {
            return try decoder.decode(T.self, from: data)
        } catch {
            throw APIError.decodingError
        }
    }

    func requestVoid(_ method: String, path: String, body: Encodable? = nil) async throws {
        let _: EmptyResponse = try await request(method, path: path, body: body, requiresAuth: true)
    }
}

struct EmptyResponse: Codable {}

private struct AnyEncodable: Encodable {
    private let encodeFunc: (Encoder) throws -> Void
    init(_ wrapped: Encodable) { self.encodeFunc = wrapped.encode }
    func encode(to encoder: Encoder) throws { try encodeFunc(encoder) }
}

// MARK: - Request Payloads

struct RegisterPayload: Encodable {
    let email: String
    let password: String
    let name: String
    let mode: String
    let partnerName: String
    let language: String
    let seedDemo: Bool
}

struct LoginPayload: Encodable {
    let email: String
    let password: String
}

struct UpdateProfilePayload: Encodable {
    let name: String
    let avatarColor: String
    let language: String
}

struct UpdateHouseholdPayload: Encodable {
    let name: String
    let mode: String
    let currency: String
    let partners: [Partner]
}

struct JoinHouseholdPayload: Encodable {
    let inviteCode: String
}

struct UpsertIncomePayload: Encodable {
    let partnerId: String
    let month: String
    let label: String
    let kind: String
    let plannedAmount: Double
    let realizedAmount: Double
    let isRecurring: Bool
}

struct CreateExpensePayload: Encodable {
    let month: String
    let title: String
    let category: String
    let icon: String
    let plannedAmount: Double
    let paidAmount: Double
    let assignedPartnerId: String
    let scope: String
    let fundingSource: String
    let isRecurring: Bool
    let linkedGoalId: String
    let linkedLoanId: String
}

struct PayExpensePayload: Encodable {
    let amount: Double
    let mode: String
}

struct RolloverPayload: Encodable {
    let fromMonth: String
    let toMonth: String
}

struct CreateAssetPayload: Encodable {
    let name: String
    let kind: String
    let balance: Double
    let institution: String
    let ownerPartnerId: String
    let icon: String
}

struct CreateGoalPayload: Encodable {
    let name: String
    let icon: String
    let currentAmount: Double
    let targetAmount: Double
    let targetDate: String
    let isEmergencyFund: Bool
}

struct ContributeGoalPayload: Encodable {
    let amount: Double
}

struct CreateLoanPayload: Encodable {
    let name: String
    let lender: String
    let originalAmount: Double
    let remainingBalance: Double
    let monthlyInstallment: Double
    let interestRate: Double
    let remainingMonths: Int
    let assignedPartnerId: String
    let dueDay: Int
}

struct PayLoanPayload: Encodable {
    let amount: Double
    let partnerId: String
    let month: String
}

struct CreateInsurancePayload: Encodable {
    let name: String
    let kind: String
    let provider: String
    let insuredPerson: String
    var coverageAmount: Double
    let premiumAmount: Double
    let frequency: String
    let renewalDate: String
}

struct CreateTransactionPayload: Encodable {
    let month: String
    let date: String
    let title: String
    let amount: Double
    let type: String
    let category: String
    let partnerId: String
    let scope: String
    let plannedExpenseId: String
    let icon: String
}

struct BankSyncPayload: Encodable {
    let bankName: String
    let partnerId: String
    let month: String
}

struct ImportCSVPayload: Encodable {
    let csv: String
    let partnerId: String
    let bankName: String
    let month: String
}
