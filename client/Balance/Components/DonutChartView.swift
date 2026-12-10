import SwiftUI

struct DonutSegment: Identifiable {
    let id = UUID()
    let value: Double
    let color: Color
}

struct DonutChartView: View {
    let segments: [DonutSegment]
    var lineWidth: CGFloat = 18

    private var slices: [(start: Double, end: Double, color: Color)] {
        let total = segments.reduce(0) { $0 + max($1.value, 0) }
        guard total > 0 else { return [] }
        var current: Double = 0
        var result: [(Double, Double, Color)] = []
        for seg in segments where seg.value > 0 {
            let frac = seg.value / total
            let start = current
            let end = current + frac
            result.append((start, end, seg.color))
            current = end
        }
        return result
    }

    var body: some View {
        ZStack {
            Circle()
                .stroke(Color.white.opacity(0.08), lineWidth: lineWidth)

            ForEach(Array(slices.enumerated()), id: \.offset) { _, slice in
                Circle()
                    .trim(from: slice.start, to: max(slice.end - 0.008, slice.start))
                    .stroke(slice.color, style: StrokeStyle(lineWidth: lineWidth, lineCap: .butt))
                    .rotationEffect(.degrees(-90))
            }
        }
    }
}
