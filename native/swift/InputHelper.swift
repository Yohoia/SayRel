import Cocoa
import Carbon.HIToolbox
import CoreGraphics
import Foundation

// MARK: - C ABI
//
// Every exported function is `@_cdecl` so that the resulting dylib can be
// loaded through koffi exactly like a plain C library. Strings are returned as
// malloc'd UTF-8 buffers and freed by `freeString`.

private func cString(_ value: String?) -> UnsafeMutablePointer<CChar>? {
    guard let value else { return nil }
    return strdup(value)
}

@_cdecl("freeString")
public func freeString(_ pointer: UnsafeMutablePointer<CChar>?) {
    guard let pointer else { return }
    free(pointer)
}

/// Whether the process may post synthetic keyboard events.
@_cdecl("checkAccessibilityPermission")
public func checkAccessibilityPermission(_ prompt: Int32) -> Int32 {
    let options = [kAXTrustedCheckOptionPrompt.takeUnretainedValue() as String: prompt != 0]
    return AXIsProcessTrustedWithOptions(options as CFDictionary) ? 1 : 0
}

/// Inserts plain text into the currently focused element.
///
/// Zero means the paste shortcut was dispatched, not that the target accepted it.
/// The caller verifies the target text before reporting success.
@_cdecl("insertText")
public func insertText(_ textPointer: UnsafeMutablePointer<CChar>?) -> Int32 {
    guard let textPointer else { return -1 }
    let text = String(cString: textPointer)
    guard !text.isEmpty else { return 0 }
    let blocked = insertionBlockCode()
    guard blocked == 0 else { return blocked }

    let pasteboard = NSPasteboard.general
    let saved = savePasteboard(pasteboard)
    pasteboard.clearContents()
    pasteboard.setString(text, forType: .string)
    let ownedChangeCount = pasteboard.changeCount

    let pasted = simulatePasteCommand()
    if !pasted {
        restorePasteboard(pasteboard, from: saved, ifUnchangedSince: ownedChangeCount)
        return -2
    }

    // Restore the user's clipboard after the paste has had time to land.
    DispatchQueue.main.asyncAfter(deadline: .now() + 0.25) {
        restorePasteboard(pasteboard, from: saved, ifUnchangedSince: ownedChangeCount)
    }
    return 0
}

@_cdecl("insertRichText")
public func insertRichText(
    _ htmlPointer: UnsafeMutablePointer<CChar>?,
    _ textPointer: UnsafeMutablePointer<CChar>?
) -> Int32 {
    guard let textPointer else { return -1 }
    let text = String(cString: textPointer)
    let html = htmlPointer.map { String(cString: $0) }
    let blocked = insertionBlockCode()
    guard blocked == 0 else { return blocked }

    let pasteboard = NSPasteboard.general
    let saved = savePasteboard(pasteboard)
    pasteboard.clearContents()
    pasteboard.setString(text, forType: .string)
    if let html {
        pasteboard.setString(html, forType: .html)
    }
    let ownedChangeCount = pasteboard.changeCount
    let pasted = simulatePasteCommand()
    if !pasted {
        restorePasteboard(pasteboard, from: saved, ifUnchangedSince: ownedChangeCount)
        return -2
    }
    DispatchQueue.main.asyncAfter(deadline: .now() + 0.25) {
        restorePasteboard(pasteboard, from: saved, ifUnchangedSince: ownedChangeCount)
    }
    return 0
}

/// Deletes `count` characters backwards from the caret.
@_cdecl("deleteBackward")
public func deleteBackward(_ count: Int32) -> Int32 {
    guard count > 0 else { return 0 }
    let source = CGEventSource(stateID: .combinedSessionState)
    let keyCode = CGKeyCode(kVK_Delete)
    for _ in 0..<count {
        if let down = CGEvent(keyboardEventSource: source, virtualKey: keyCode, keyDown: true),
           let up = CGEvent(keyboardEventSource: source, virtualKey: keyCode, keyDown: false) {
            down.post(tap: .cgAnnotatedSessionEventTap)
            up.post(tap: .cgAnnotatedSessionEventTap)
        }
    }
    return 0
}

/// Reads the current selection, falling back to a synthetic copy when the
/// accessibility tree does not expose it.
@_cdecl("getSelectedText")
public func getSelectedText(_ timeoutMs: Int32) -> UnsafeMutablePointer<CChar>? {
    if let viaAX = selectedTextViaAccessibility(), !viaAX.isEmpty {
        return cString(viaAX)
    }
    return cString(selectedTextViaCopy(timeoutMs: timeoutMs))
}

/// Typeless getSelectedText({ disableSimulateCopy: true }): the
/// accessibility selection only, never a synthetic Cmd+C.
@_cdecl("getSelectedTextAccessibility")
public func getSelectedTextAccessibility() -> UnsafeMutablePointer<CChar>? {
    return cString(selectedTextViaAccessibility() ?? "")
}

/// Snapshot of the caret surroundings, used to decide whether a trailing space
/// or capitalisation is needed.
private var trackedInputElement: AXUIElement?
private var trackedInputGeneration: UInt64 = 0

@_cdecl("getCurrentInputState")
public func getCurrentInputState(_ timeoutMs: Int32) -> UnsafeMutablePointer<CChar>? {
    let secureInput = IsSecureEventInputEnabled()
    var payload: [String: Any] = ["secureInput": secureInput]
    if secureInput { return cString("{\"secureInput\":true,\"hasFocus\":false}") }
    if let element = focusedElement() {
        AXUIElementSetMessagingTimeout(element, Float(max(50, timeoutMs)) / 1000)
        var subrole: CFTypeRef?
        AXUIElementCopyAttributeValue(element, kAXSubroleAttribute as CFString, &subrole)
        if subrole as? String == "AXSecureTextField" { return cString("{\"secureInput\":true,\"hasFocus\":false}") }
        if trackedInputElement == nil || !CFEqual(trackedInputElement, element) {
            trackedInputGeneration &+= 1
            trackedInputElement = element
        }
        var pid: pid_t = 0
        AXUIElementGetPid(element, &pid)
        payload["targetId"] = "\(pid):\(trackedInputGeneration)"
        var range: CFTypeRef?
        if AXUIElementCopyAttributeValue(element, kAXSelectedTextRangeAttribute as CFString, &range) == .success,
           let cfRange = range, CFGetTypeID(cfRange) == AXValueGetTypeID() {
            var nsRange = CFRange()
            if AXValueGetValue(cfRange as! AXValue, .cfRange, &nsRange) {
                payload["caretLocation"] = nsRange.location
                payload["selectionLength"] = nsRange.length
            }
        }
        var role: CFTypeRef?
        if AXUIElementCopyAttributeValue(element, kAXRoleAttribute as CFString, &role) == .success {
            payload["role"] = role as? String
        }
        if ["AXTextArea", "AXTextField", "AXComboBox"].contains(role as? String ?? "") {
            // Typeless exposes input_capabilities.is_editable. Report the
            // actual AX capability; the role alone also covers read-only fields.
            var valueSettable = DarwinBoolean(false)
            var selectionSettable = DarwinBoolean(false)
            AXUIElementIsAttributeSettable(element, kAXValueAttribute as CFString, &valueSettable)
            AXUIElementIsAttributeSettable(element, kAXSelectedTextAttribute as CFString, &selectionSettable)
            payload["isEditable"] = valueSettable.boolValue || selectionSettable.boolValue
            var value: CFTypeRef?
            let valueStatus = AXUIElementCopyAttributeValue(element, kAXValueAttribute as CFString, &value)
            if valueStatus == .success,
               let text = value as? String, text.utf16.count <= 12000 {
                payload["value"] = text
            } else if valueStatus == .noValue,
                      payload["caretLocation"] as? Int == 0,
                      payload["selectionLength"] as? Int == 0 {
                // Notes exposes AXValue=noValue for a genuinely empty editor.
                // Typeless readNativeInputText also treats an absent value as
                // empty with a valid selection. Confirm zero characters here
                // so an unreadable nonempty field never becomes an empty one.
                var count: CFTypeRef?
                if AXUIElementCopyAttributeValue(element, kAXNumberOfCharactersAttribute as CFString, &count) == .success,
                   let number = count as? NSNumber, number.intValue == 0 {
                    payload["value"] = ""
                }
            }
            var marked: CFTypeRef?
            var markedRange = CFRange()
            var hasMarkedText = false
            if AXUIElementCopyAttributeValue(element, "AXMarkedTextRange" as CFString, &marked) == .success,
               let marked, CFGetTypeID(marked) == AXValueGetTypeID(),
               AXValueGetValue(marked as! AXValue, .cfRange, &markedRange) {
                hasMarkedText = markedRange.length > 0
            }
            payload["hasMarkedText"] = hasMarkedText
        } else {
            payload["isEditable"] = false
        }
        payload["hasFocus"] = true
    } else {
        payload["hasFocus"] = false
    }
    guard let data = try? JSONSerialization.data(withJSONObject: payload),
          let json = String(data: data, encoding: .utf8) else {
        return cString("{}")
    }
    return cString(json)
}

// MARK: - Private

private struct ArchivedRepresentation {
    let type: NSPasteboard.PasteboardType
    let data: Data
}

private struct ArchivedItem {
    let representations: [ArchivedRepresentation]
}

private func savePasteboard(_ pasteboard: NSPasteboard) -> [ArchivedItem] {
    (pasteboard.pasteboardItems ?? []).map { item in
        ArchivedItem(representations: item.types.compactMap { type in
            item.data(forType: type).map { ArchivedRepresentation(type: type, data: $0) }
        })
    }
}

private func restorePasteboard(_ pasteboard: NSPasteboard, from items: [ArchivedItem], ifUnchangedSince changeCount: Int? = nil) {
    if let changeCount, pasteboard.changeCount != changeCount { return }
    pasteboard.clearContents()
    guard !items.isEmpty else { return }
    let restored = items.map { archived in
        let item = NSPasteboardItem()
        for representation in archived.representations {
            item.setData(representation.data, forType: representation.type)
        }
        return item
    }
    pasteboard.writeObjects(restored)
}

private func insertionBlockCode() -> Int32 {
    if IsSecureEventInputEnabled() { return -3 }
    guard AXIsProcessTrusted() else { return -2 }
    if let element = focusedElement() {
        AXUIElementSetMessagingTimeout(element, 0.08)
        var subrole: CFTypeRef?
        AXUIElementCopyAttributeValue(element, kAXSubroleAttribute as CFString, &subrole)
        if subrole as? String == "AXSecureTextField" { return -3 }
        var marked: CFTypeRef?
        var range = CFRange()
        if AXUIElementCopyAttributeValue(element, "AXMarkedTextRange" as CFString, &marked) == .success,
           let marked, CFGetTypeID(marked) == AXValueGetTypeID(),
           AXValueGetValue(marked as! AXValue, .cfRange, &range), range.length > 0 { return -4 }
    }
    return 0
}

@discardableResult
private func simulatePasteCommand() -> Bool {
    let source = CGEventSource(stateID: .combinedSessionState)
    let flags: CGEventFlags = .maskCommand
    guard let down = CGEvent(keyboardEventSource: source, virtualKey: CGKeyCode(kVK_ANSI_V), keyDown: true),
          let up = CGEvent(keyboardEventSource: source, virtualKey: CGKeyCode(kVK_ANSI_V), keyDown: false) else {
        return false
    }
    down.flags = flags
    up.flags = flags
    down.post(tap: .cgAnnotatedSessionEventTap)
    up.post(tap: .cgAnnotatedSessionEventTap)
    return true
}

private func focusedElement() -> AXUIElement? {
    let system = AXUIElementCreateSystemWide()
    var focused: CFTypeRef?
    guard AXUIElementCopyAttributeValue(system, kAXFocusedUIElementAttribute as CFString, &focused) == .success,
          let element = focused, CFGetTypeID(element) == AXUIElementGetTypeID() else {
        return nil
    }
    return (element as! AXUIElement)
}

private func selectedTextViaAccessibility() -> String? {
    guard let element = focusedElement() else { return nil }
    var value: CFTypeRef?
    guard AXUIElementCopyAttributeValue(element, kAXSelectedTextAttribute as CFString, &value) == .success else {
        return nil
    }
    return value as? String
}

private func selectedTextViaCopy(timeoutMs: Int32) -> String? {
    let pasteboard = NSPasteboard.general
    let saved = savePasteboard(pasteboard)
    let marker = "sayrel-selection-\(UUID().uuidString)"
    pasteboard.clearContents()
    pasteboard.setString(marker, forType: .string)

    simulateCopyCommand()

    let deadline = Date().addingTimeInterval(Double(max(timeoutMs, 100)) / 1000)
    var result: String?
    while Date() < deadline {
        if let candidate = pasteboard.string(forType: .string), candidate != marker {
            result = candidate
            break
        }
        RunLoop.current.run(until: Date().addingTimeInterval(0.02))
    }
    restorePasteboard(pasteboard, from: saved)
    return result
}

private func simulateCopyCommand() {
    let source = CGEventSource(stateID: .combinedSessionState)
    guard let down = CGEvent(keyboardEventSource: source, virtualKey: CGKeyCode(kVK_ANSI_C), keyDown: true),
          let up = CGEvent(keyboardEventSource: source, virtualKey: CGKeyCode(kVK_ANSI_C), keyDown: false) else {
        return
    }
    down.flags = .maskCommand
    up.flags = .maskCommand
    down.post(tap: .cgAnnotatedSessionEventTap)
    up.post(tap: .cgAnnotatedSessionEventTap)
}
