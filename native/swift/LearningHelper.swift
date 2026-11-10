// Pure text functions from LiquidType v0.2.0, commit
// f74e168dd05d411ccf09d9f8b1314e85c9135fb5 (MIT; THIRD_PARTY_NOTICES.md).
// No AX, clipboard, input, model or storage access. Swift retains the original
// CollectionDifference, Character, NSString and canonical-equivalence semantics.
import Foundation

enum LearningText {
    static func dictatedSpan(of inserted: String, in passage: String) -> NSRange {
        let old = Array(inserted.utf16), p = Array(passage.utf16)
        var removed = Set<Int>(), added = Set<Int>()
        for change in p.difference(from: old) {
            switch change {
            case .remove(let offset, _, _): removed.insert(offset)
            case .insert(let offset, _, _): added.insert(offset)
            }
        }
        // Where in `passage` each deletion happened
        var deletedAt = Set<Int>()
        var i = 0, j = 0
        while i < old.count || j < p.count {
            if removed.contains(i) { deletedAt.insert(j); i += 1 }
            else if added.contains(j) { j += 1 }
            else { i += 1; j += 1 }
        }
        guard let first = p.indices.first(where: { !added.contains($0) }),
              let last = p.indices.last(where: { !added.contains($0) }) else { return NSRange(location: 0, length: p.count) }
        var lo = first, hi = last + 1
        // A run of new text at either end joins the span if dictated text was deleted within it (a replacement)
        var runEnd = hi
        while runEnd < p.count, added.contains(runEnd) { runEnd += 1 }
        if (hi...runEnd).contains(where: deletedAt.contains) { hi = runEnd }
        var runStart = lo
        while runStart > 0, added.contains(runStart - 1) { runStart -= 1 }
        if (runStart...lo).contains(where: deletedAt.contains) { lo = runStart }
        func latin(_ u: UInt16) -> Bool { u < 0x80 ? (u >= 0x30 && u <= 0x39) || ((u | 0x20) >= 0x61 && (u | 0x20) <= 0x7A) : (u >= 0xC0 && u <= 0x24F) }
        if latin(p[hi - 1]) { while hi < p.count, latin(p[hi]) { hi += 1 } }
        if latin(p[lo]) { while lo > 0, latin(p[lo - 1]) { lo -= 1 } }
        return NSRange(location: lo, length: hi - lo)
    }

    /// Ends in punctuation ("…了呀。", "…ComfyUI?"), not mid-word or on a space
    static func endsWithPunctuation(_ s: String) -> Bool {
        guard let last = s.unicodeScalars.last else { return false }
        return CharacterSet.punctuationCharacters.contains(last)
    }

    /// The caret or selection (relative to the passage) is clear of the dictated span, not touching it
    static func caretIsAway(_ sel: NSRange, from span: NSRange, passageLength: Int) -> Bool {
        let lo = sel.location, hi = sel.location + sel.length
        return hi < span.location || lo > span.location + span.length
    }

    /// The passage is whatever now sits between the text that was right before it and right after it
    static func locate(in ns: NSString, before: String, after: String, near: Int, nearEnd: Int) -> (Int, String)? {
        var start = 0
        if !before.isEmpty {
            // The same words can come right before other passages too (say the same sentence twice and both end
            // alike): of every match within reach, take the one ending closest to where the passage started last time
            let from = min(ns.length, max(0, near - (before as NSString).length - 2000))
            let to = min(ns.length, near + 2000)
            var best: Int?
            var cursor = from
            while cursor < to {
                let r = ns.range(of: before, options: [], range: NSRange(location: cursor, length: to - cursor))
                guard r.location != NSNotFound else { break }
                let end = r.location + r.length
                if best == nil || abs(end - near) < abs(best! - near) { best = end }
                cursor = r.location + 1
            }
            guard let best else { return nil }
            start = best
        }
        var end = ns.length
        if !after.isEmpty {
            // Likewise the nearest match to where the passage ended: a short anchor like "\n" also turns up
            // inside a multi-line passage, and the first one would cut it short
            var best: Int?
            var cursor = start
            while cursor < ns.length {
                let r = ns.range(of: after, options: [], range: NSRange(location: cursor, length: ns.length - cursor))
                guard r.location != NSNotFound else { break }
                if best == nil || abs(r.location - nearEnd) < abs(best! - nearEnd) { best = r.location }
                if r.location > nearEnd + 2000 { break }
                cursor = r.location + 1
            }
            guard let best else { return nil }
            end = best
        }
        return (start, ns.substring(with: NSRange(location: start, length: end - start)))
    }

    /// Share of `typed` still there, in order, in `now` (ignoring case: fixing it is an edit, not new text)
    static func kept(of typed: String, in now: String) -> Double {
        let a = Array(typed.lowercased())
        guard !a.isEmpty else { return 1 }
        let removed = Array(now.lowercased()).difference(from: a).removals.count
        return Double(a.count - removed) / Double(a.count)
    }

    static func typedOver(_ word: String, from old: String, to new: String) -> Bool {
        let a = Array(old), b = Array(new), w = Array(word)
        guard !w.isEmpty, w.count <= b.count else { return false }
        var removed = Set<Int>(), inserted = Set<Int>()
        for change in b.difference(from: a) {
            switch change {
            case .remove(let offset, _, _): removed.insert(offset)
            case .insert(let offset, _, _): inserted.insert(offset)
            }
        }
        // Walk both sides in step to see where in `new` each deletion happened
        var deletedAt = Set<Int>()
        var i = 0, j = 0
        while i < a.count || j < b.count {
            if removed.contains(i) { deletedAt.insert(j); i += 1 }
            else if inserted.contains(j) { j += 1 }
            else { i += 1; j += 1 }
        }
        for start in 0...(b.count - w.count) where Array(b[start..<start + w.count]) == w {
            let r = start..<start + w.count
            // Nothing typed in it, but something deleted between its letters: a pure-deletion fix
            if !r.contains(where: inserted.contains) {
                if (r.lowerBound + 1..<r.upperBound).contains(where: deletedAt.contains) { return true }
                continue
            }
            if !r.allSatisfy(inserted.contains) { return true }
            // Entirely new: stretch to the whole inserted run and look for a deletion inside or at its edges
            var lo = r.lowerBound, hi = r.upperBound
            while lo > 0, inserted.contains(lo - 1) { lo -= 1 }
            while hi < b.count, inserted.contains(hi) { hi += 1 }
            if (lo...hi).contains(where: deletedAt.contains) { return true }
        }
        return false
    }


    static func begin(inserted: String, value: String, caret: Int) -> [String: Any]? {
        let ns = value as NSString, len = (inserted as NSString).length
        guard len > 0, ns.length <= 20_000 else { return nil }
        var loc = NSNotFound
        if caret >= len, caret <= ns.length, ns.substring(with: NSRange(location: caret - len, length: len)) == inserted {
            loc = caret - len
        } else {
            let upTo = max(0, min(ns.length, caret + len))
            loc = ns.range(of: inserted, options: [.backwards, .literal], range: NSRange(location: 0, length: upTo)).location
            if loc == NSNotFound { loc = ns.range(of: inserted, options: [.backwards, .literal]).location }
        }
        guard loc != NSNotFound else { return nil }
        let c = 24
        let beforeRange = ns.rangeOfComposedCharacterSequences(for: NSRange(location: max(0, loc - c), length: min(c, loc)))
        let before = ns.substring(with: NSRange(location: beforeRange.location, length: loc - beforeRange.location))
        let afterStart = loc + len
        let afterRange = ns.rangeOfComposedCharacterSequences(for: NSRange(location: afterStart, length: min(c, ns.length - afterStart)))
        return ["start": loc, "before": before, "after": ns.substring(with: afterRange)]
    }
}

// One synchronous request → one owned UTF-8 JSON response. Go must release it
// with learningTextFree. Invalid requests fail closed and expose no text logs.
@_cdecl("learningText")
public func learningText(_ raw: UnsafePointer<CChar>?) -> UnsafeMutablePointer<CChar>? {
    guard let raw, let data = String(cString: raw).data(using: .utf8),
          let q = (try? JSONSerialization.jsonObject(with: data)) as? [String: Any],
          let op = q["op"] as? String else { return nil }
    let a = q["a"] as? String ?? "", b = q["b"] as? String ?? ""
    var result: [String: Any] = ["ok": true]
    switch op {
    case "begin":
        guard let r = LearningText.begin(inserted: a, value: b, caret: q["caret"] as? Int ?? 0) else { return encode(["ok": false]) }
        result.merge(r) { _, new in new }
    case "locate":
        let near = q["near"] as? Int ?? 0, nearEnd = q["nearEnd"] as? Int ?? 0
        guard near >= 0, nearEnd >= 0,
              let r = LearningText.locate(in: b as NSString, before: q["before"] as? String ?? "", after: q["after"] as? String ?? "", near: near, nearEnd: nearEnd) else { return encode(["ok": false]) }
        result["start"] = r.0; result["text"] = r.1
    case "span":
        let r = LearningText.dictatedSpan(of: a, in: b)
        result["start"] = r.location; result["end"] = r.location + r.length
    case "kept": result["ratio"] = LearningText.kept(of: a, in: b)
    case "count": result["count"] = a.count
    case "equal": result["value"] = a == b
    case "punctuation": result["value"] = LearningText.endsWithPunctuation(a)
    case "typedOver": result["value"] = LearningText.typedOver(q["word"] as? String ?? "", from: a, to: b)
    case "terms":
        let terms = q["terms"] as? [String] ?? []
        result["terms"] = terms.filter { $0.count <= 40 && !a.contains($0) && LearningText.typedOver($0, from: a, to: b) }
    case "evaluate":
        let before = a.trimmingCharacters(in: .whitespacesAndNewlines)
        let after = b.trimmingCharacters(in: .whitespacesAndNewlines)
        result["before"] = before; result["after"] = after
        result["value"] = before != after && after.count <= before.count * 3 + 200
    default: return nil
    }
    return encode(result)
}

private func encode(_ value: [String: Any]) -> UnsafeMutablePointer<CChar>? {
    guard let data = try? JSONSerialization.data(withJSONObject: value), let s = String(data: data, encoding: .utf8) else { return nil }
    return strdup(s)
}

@_cdecl("learningTextFree")
public func learningTextFree(_ value: UnsafeMutablePointer<CChar>?) { free(value) }
