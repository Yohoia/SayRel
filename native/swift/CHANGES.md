# Swift helper changes

This directory starts as a verbatim copy of SayRel's `swift/` helpers so the
rewrite can reuse the same native capabilities. Track every deviation from
the upstream files here for easy diffing.

## 2026-11-03 — M0

- Copied `InputHelper.swift`, `KeyboardHelper.swift`, `ContextHelper.swift`
  and `UtilHelper.swift` unchanged from `SayRel/swift/`.

## 2026-11-03 — M1

- `ContextHelper.swift`: `StringCallback` now takes `(Int32, UnsafePointer<CChar>?)`.
  The four `get*Async` functions take a `requestId: Int32` first argument and
  pass it back through the callback, so the host can keep one persistent
  purego callback instead of allocating one per call.
- `UtilHelper.swift`: same `StringCallback` and `requestId` change for
  `deviceIsLidOpenAsync` and `getAudioDevicesJSONAsync`.
- `AudioHelper.swift`: new helper. `audioStart(deviceId, cb)` captures the
  selected/default input through AVAudioEngine, converts to 16 kHz mono int16,
  and invokes `cb(const int16_t*, int32 frames, float level)` with 2048-frame
  chunks. `audioStop` and `audioLevel` are also exported. Device selection is
  best-effort via `kAudioOutputUnitProperty_CurrentDevice`.

## 2026-11-03 — M1 fix

- `AudioHelper.swift`: `audioStart` installed the tap with the 16 kHz Int16
  target format, which AVAudioEngine rejects with an uncaught
  "format mismatch" NSException that terminated the app on the first Fn
  press. The tap now uses the input node's hardware format and an
  `AVAudioConverter` produces 16 kHz mono Int16, re-chunked to 2048 frames.
  Returns -2 when the input has no usable format (no device / no access).
