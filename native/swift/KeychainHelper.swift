import Foundation
import Security

// MARK: - C ABI
//
// Generic macOS Keychain access for provider credentials. Every exported
// function is `@_cdecl`; returned strings are malloc'd UTF-8 buffers and
// freed by `freeString`, matching the other SayRel helpers.

@_cdecl("freeString")
public func freeString(_ pointer: UnsafeMutablePointer<CChar>?) {
    guard let pointer else { return }
    free(pointer)
}

private func fromCString(_ pointer: UnsafePointer<CChar>?) -> String? {
    guard let pointer else { return nil }
    return String(cString: pointer)
}

/// Upserts a generic password for `service` + `account`. Returns 0 on
/// success or an OSStatus otherwise.
@_cdecl("keychainSet")
public func keychainSet(
    _ servicePtr: UnsafePointer<CChar>?,
    _ accountPtr: UnsafePointer<CChar>?,
    _ valuePtr: UnsafePointer<CChar>?
) -> Int32 {
    guard let service = fromCString(servicePtr),
          let account = fromCString(accountPtr),
          let value = fromCString(valuePtr) else { return -1 }

    let query: [String: Any] = [
        kSecClass as String: kSecClassGenericPassword,
        kSecAttrService as String: service,
        kSecAttrAccount as String: account
    ]
    let attributes: [String: Any] = [kSecValueData as String: Data(value.utf8)]

    let updateStatus = SecItemUpdate(query as CFDictionary, attributes as CFDictionary)
    if updateStatus == errSecSuccess {
        return 0
    }
    if updateStatus != errSecItemNotFound {
        return Int32(updateStatus)
    }
    var add = query
    add[kSecValueData as String] = Data(value.utf8)
    let addStatus = SecItemAdd(add as CFDictionary, nil)
    return addStatus == errSecSuccess ? 0 : Int32(addStatus)
}

/// Returns the stored password, or nil when it does not exist or cannot be
/// read. The caller releases the result with `freeString`.
@_cdecl("keychainGet")
public func keychainGet(
    _ servicePtr: UnsafePointer<CChar>?,
    _ accountPtr: UnsafePointer<CChar>?
) -> UnsafeMutablePointer<CChar>? {
    return keychainGetStatus(servicePtr, accountPtr, nil)
}

/// Migration must distinguish a missing entry from a denied/locked read.
@_cdecl("keychainGetStatus")
public func keychainGetStatus(
    _ servicePtr: UnsafePointer<CChar>?,
    _ accountPtr: UnsafePointer<CChar>?,
    _ statusPtr: UnsafeMutablePointer<Int32>?
) -> UnsafeMutablePointer<CChar>? {
    statusPtr?.pointee = Int32(errSecParam)
    guard let service = fromCString(servicePtr),
          let account = fromCString(accountPtr) else { return nil }

    let query: [String: Any] = [
        kSecClass as String: kSecClassGenericPassword,
        kSecAttrService as String: service,
        kSecAttrAccount as String: account,
        kSecReturnData as String: true,
        kSecMatchLimit as String: kSecMatchLimitOne
    ]
    var result: CFTypeRef?
    let status = SecItemCopyMatching(query as CFDictionary, &result)
    statusPtr?.pointee = Int32(status)
    guard status == errSecSuccess else { return nil }
    guard let data = result as? Data,
          let value = String(data: data, encoding: .utf8) else {
        statusPtr?.pointee = Int32(errSecDecode)
        return nil
    }
    return strdup(value)
}

/// Deletes the stored password. Missing items count as success so callers can
/// use this to clear credentials idempotently.
@_cdecl("keychainDelete")
public func keychainDelete(
    _ servicePtr: UnsafePointer<CChar>?,
    _ accountPtr: UnsafePointer<CChar>?
) -> Int32 {
    guard let service = fromCString(servicePtr),
          let account = fromCString(accountPtr) else { return -1 }

    let query: [String: Any] = [
        kSecClass as String: kSecClassGenericPassword,
        kSecAttrService as String: service,
        kSecAttrAccount as String: account
    ]
    let status = SecItemDelete(query as CFDictionary)
    return (status == errSecSuccess || status == errSecItemNotFound) ? 0 : Int32(status)
}
