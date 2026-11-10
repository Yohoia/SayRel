// Retained AX input contract for LiquidType v0.2.0 hotword observation (MIT).
// begin/value/selection/stillFocused follow HotwordLearner.swift. Handles are
// local to one observation and explicitly released; no text is logged.
import AppKit
import Carbon.HIToolbox

private struct LearningInput {
    let element: AXUIElement
    let pid: pid_t
}
private let learningInputLock = NSLock()
private var learningInputs: [UInt64: LearningInput] = [:]
private var nextLearningInput: UInt64 = 0

private func attribute<T>(_ el: AXUIElement, _ name: String) -> T? {
    var value: CFTypeRef?
    guard AXUIElementCopyAttributeValue(el, name as CFString, &value) == .success else { return nil }
    return value as? T
}
private func selection(_ el: AXUIElement) -> CFRange? {
    guard let value: AXValue = attribute(el, kAXSelectedTextRangeAttribute) else { return nil }
    var range = CFRange()
    guard AXValueGetValue(value, .cfRange, &range), range.location >= 0, range.length >= 0 else { return nil }
    return range
}
private func text(_ el: AXUIElement) -> String? {
    if let value: String = attribute(el, kAXValueAttribute) { return value }
    // Preserve SayRel's confirmed-empty Notes contract without treating an
    // unreadable nonempty field as empty.
    if let count: NSNumber = attribute(el, kAXNumberOfCharactersAttribute), count.intValue == 0 { return "" }
    return nil
}
private func encode(_ payload: [String: Any]) -> UnsafeMutablePointer<CChar>? {
    guard let data = try? JSONSerialization.data(withJSONObject: payload),
          let value = String(data: data, encoding: .utf8) else { return nil }
    return strdup(value)
}
private func snapshot(_ input: LearningInput, handle: UInt64, holding: String, timeout: Int32) -> UnsafeMutablePointer<CChar>? {
    AXUIElementSetMessagingTimeout(input.element, Float(max(50, timeout)) / 1000)
    let secure = IsSecureEventInputEnabled() || (attribute(input.element, kAXSubroleAttribute) as String?) == (kAXSecureTextFieldSubrole as String)
    if secure { return encode(["trackingHandle": handle, "targetId": "learning:\(handle)", "secureInput": true, "hasFocus": false, "hasMarkedText": false]) }
    let app = AXUIElementCreateApplication(input.pid)
    AXUIElementSetMessagingTimeout(app, Float(max(50, timeout)) / 1000)
    let focused: AXUIElement? = attribute(app, kAXFocusedUIElementAttribute)
    // Chromium sometimes creates a fresh object for the same field. Keep the
    // source's passage fallback; absent focus information leaves time/caret in charge.
    let stillFocused = focused.map { CFEqual($0, input.element) || (!holding.isEmpty && (text($0)?.contains(holding) ?? false)) } ?? true
    let frontmost = NSWorkspace.shared.frontmostApplication?.processIdentifier == input.pid
    var payload: [String: Any] = ["trackingHandle": handle, "targetId": "learning:\(handle)",
        "secureInput": false, "hasFocus": stillFocused && frontmost, "hasMarkedText": false]
    if let value = text(input.element), value.utf16.count <= 20_000 {
        payload["value"] = value
        if let range = selection(input.element), range.location + range.length <= value.utf16.count {
            payload["caretLocation"] = range.location
            payload["selectionLength"] = range.length
        }
    }
    if let marked: AXValue = attribute(input.element, "AXMarkedTextRange") {
        var range = CFRange()
        if AXValueGetValue(marked, .cfRange, &range) { payload["hasMarkedText"] = range.length > 0 }
    }
    return encode(payload)
}

// Capture before insertion so a focus change immediately after paste cannot
// redirect the observer to a different field. Text/caret may be unavailable;
// the five delayed begin attempts still have to find the inserted passage.
@_cdecl("captureLearningInput")
public func captureLearningInput(_ timeout: Int32) -> UnsafeMutablePointer<CChar>? {
    guard !IsSecureEventInputEnabled(), let app = NSWorkspace.shared.frontmostApplication else { return nil }
    let appEl = AXUIElementCreateApplication(app.processIdentifier)
    AXUIElementSetMessagingTimeout(appEl, Float(max(50, timeout)) / 1000)
    guard let element: AXUIElement = attribute(appEl, kAXFocusedUIElementAttribute),
          (attribute(element, kAXSubroleAttribute) as String?) != (kAXSecureTextFieldSubrole as String) else { return nil }
    let input = LearningInput(element: element, pid: app.processIdentifier)
    learningInputLock.lock()
    nextLearningInput &+= 1
    let handle = nextLearningInput
    learningInputs[handle] = input
    learningInputLock.unlock()
    return snapshot(input, handle: handle, holding: "", timeout: timeout)
}

@_cdecl("readLearningInput")
public func readLearningInput(_ handle: UInt64, _ timeout: Int32, _ holding: UnsafePointer<CChar>?) -> UnsafeMutablePointer<CChar>? {
    learningInputLock.lock()
    let input = learningInputs[handle]
    learningInputLock.unlock()
    guard let input else { return nil }
    return snapshot(input, handle: handle, holding: holding.map { String(cString: $0) } ?? "", timeout: timeout)
}

@_cdecl("releaseLearningInput")
public func releaseLearningInput(_ handle: UInt64) {
    learningInputLock.lock()
    learningInputs.removeValue(forKey: handle)
    learningInputLock.unlock()
}

@_cdecl("freeLearningInputString")
public func freeLearningInputString(_ pointer: UnsafeMutablePointer<CChar>?) { free(pointer) }
