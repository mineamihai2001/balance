import SwiftUI

enum AppTheme {
    // Deep obsidian backgrounds matching Doibani
    static let background = Color(hex: "0B0A14")
    static let surface = Color(hex: "161522")
    static let surfaceElevated = Color(hex: "1E1D2D")
    static let cardBorder = Color.white.opacity(0.08)

    // Brand & 50/30/20 Category Colors
    static let lavender = Color(hex: "B4A7F5")
    static let lavenderMuted = Color(hex: "B4A7F5").opacity(0.18)
    static let amber = Color(hex: "F5A623")
    static let emerald = Color(hex: "34C77B")
    static let coral = Color(hex: "FF6B6B")

    static let textPrimary = Color.white
    static let textSecondary = Color.white.opacity(0.62)
    static let textMuted = Color.white.opacity(0.40)

    static let partnerBlue = Color(hex: "5B9BD5")
    static let partnerPink = Color(hex: "E06C9F")

    static func categoryColor(_ category: BudgetCategory) -> Color {
        switch category {
        case .needs: return lavender
        case .wants: return amber
        case .savings: return emerald
        }
    }
}

extension Color {
    init(hex: String) {
        let cleaned = hex.trimmingCharacters(in: CharacterSet.alphanumerics.inverted)
        var int: UInt64 = 0
        Scanner(string: cleaned).scanHexInt64(&int)
        let r, g, b: UInt64
        switch cleaned.count {
        case 6:
            (r, g, b) = ((int >> 16) & 0xFF, (int >> 8) & 0xFF, int & 0xFF)
        default:
            (r, g, b) = (180, 167, 245)
        }
        self.init(
            .sRGB,
            red: Double(r) / 255.0,
            green: Double(g) / 255.0,
            blue: Double(b) / 255.0,
            opacity: 1.0
        )
    }
}

enum MoneyFormatter {
    private static let formatter: NumberFormatter = {
        let f = NumberFormatter()
        f.numberStyle = .decimal
        f.groupingSeparator = "."
        f.decimalSeparator = ","
        f.maximumFractionDigits = 0
        f.minimumFractionDigits = 0
        return f
    }()

    private static let decimalFormatter: NumberFormatter = {
        let f = NumberFormatter()
        f.numberStyle = .decimal
        f.groupingSeparator = "."
        f.decimalSeparator = ","
        f.maximumFractionDigits = 2
        f.minimumFractionDigits = 0
        return f
    }()

    static func format(_ amount: Double, currency: String = "lei", showDecimals: Bool = false) -> String {
        let fmt = showDecimals ? decimalFormatter : formatter
        let num = fmt.string(from: NSNumber(value: amount)) ?? "\(Int(amount))"
        return "\(num) \(currency)"
    }

    static func numberOnly(_ amount: Double) -> String {
        formatter.string(from: NSNumber(value: amount)) ?? "\(Int(amount))"
    }
}

enum MonthHelper {
    static func currentMonthKey() -> String {
        let f = DateFormatter()
        f.dateFormat = "yyyy-MM"
        return f.string(from: Date())
    }

    static func shift(_ monthKey: String, by months: Int) -> String {
        let f = DateFormatter()
        f.dateFormat = "yyyy-MM"
        guard let date = f.date(from: monthKey),
              let shifted = Calendar.current.date(byAdding: .month, value: months, to: date) else {
            return monthKey
        }
        return f.string(from: shifted)
    }

    static func displayName(_ monthKey: String, language: String) -> String {
        let inFmt = DateFormatter()
        inFmt.dateFormat = "yyyy-MM"
        guard let date = inFmt.date(from: monthKey) else { return monthKey }

        let outFmt = DateFormatter()
        outFmt.locale = Locale(identifier: language == "en" ? "en_US" : "ro_RO")
        outFmt.dateFormat = "LLLL yyyy"
        let raw = outFmt.string(from: date)
        return raw.prefix(1).uppercased() + raw.dropFirst()
    }
}
