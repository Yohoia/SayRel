# Swift helper changes

## 2026-11-05 — Local encrypted credentials migration

- `KeychainHelper.swift`: added `keychainGetStatus`, retaining the old ABI.
  Return the actual OSStatus so one-time migration distinguishes a missing
  entry from a denied, locked, or invalid read. New saves use local encrypted
  SQLite; existing Keychain entries are retained as backups.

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

## 2026-11-04 — M3 FFT waveform

- `AudioHelper.swift`: added `audioBand()` and an Accelerate-based FFT so the
  floating-bar waveform is driven like the original renderer's
  `AnalyserNode` instead of the RMS level. On every hardware-rate tap buffer
  the helper accumulates a non-overlapping 2048-sample window, applies a
  Blackman window, runs `vDSP_fft_zrip`, normalises the magnitude so a
  full-scale sine is 0 dBFS, maps bins 14..140 to AnalyserNode byte frequency
  data (min/max decibels -100/-30), averages them, and smooths the result with
  `smoothingTimeConstant = 0.7` (`1 - exp(-fftSize / (0.7 * hardwareRate))`).
  The accumulated window and smoothed band reset on `audioStart`/`audioStop`.

## 2026-11-04 — M4 keychain

- `KeychainHelper.swift`: new helper. `keychainSet`, `keychainGet` and
  `keychainDelete` store generic passwords in the macOS keychain for a
  `service` + `account` pair. It replaces Electron `safeStorage` for
  persisting provider API credentials.

## 2026-11-05 — Ask anything editable capability

- `InputHelper.swift`: `getCurrentInputState` additionally reports `isEditable`,
  using AX writability of `AXValue` / `AXSelectedText` on text inputs. This
  adapts Typeless's `input_capabilities.is_editable` for reply/replace routing;
  an AX text-field role alone is insufficient because it also covers read-only
  fields. Existing paste, clipboard restoration and verification are unchanged.

## 2026-11-06 — microphone diagnosis

- `AudioHelper.swift`: new `audioDiagnosePermission` ports Typeless
  `permission:diagnose-microphone` (restricted → 2, denied/not determined → 1,
  otherwise 0). The floating alert uses it to choose between the
  "Microphone unavailable" and "Microphone permission required" variants.
  `audioPermissionStatus` is unchanged.

## 2026-11-06 — accessibility-only selection

- `InputHelper.swift`: new `getSelectedTextAccessibility` returns the AX
  selection without the synthetic Cmd+C fallback. It ports Typeless
  `getSelectedText({ disableSimulateCopy: true })`, used for Finder so a
  copy never targets files. `getSelectedText` is unchanged.

## 2026-11-07 — empty Notes input snapshots

- `InputHelper.swift`: Notes returns `AXError.noValue` for `AXValue` in a
  blank editor, while exposing zero characters and a valid zero-length
  selection. Preserve that confirmed empty value as `""` so insertion can be
  verified and dictionary learning can capture its pre-insertion snapshot.
  Unsupported/failed reads, nonempty fields and invalid ranges remain
  unreadable; secure-input, IME and 12000 UTF-16 limits are unchanged.
- Typeless reference: `readNativeInputText` in its original InputHelper
  (`0x5174`; arm64 `0x5334–0x5350` defaults an absent/non-string AXValue to
  empty, then validates the selection). SayRel's readable helper only accepts
  an explicit String, which omitted this blank-editor case. The port requires
  an explicit zero character count instead of masking other read failures.
- Regression: `python3 scripts/check_native_flow.py --dictionary-learning`
  uses an owned Cocoa NSTextView exposing Notes' empty-value contract, then
  exercises real native insertion, AX verification and edit-to-candidate
  tracking without recording or model requests.

## 2026-11-10 — LiquidType pure learning text bridge

- Added `LearningHelper.swift`, a Foundation-only helper based on LiquidType
  v0.2.0 commit `f74e168dd05d411ccf09d9f8b1314e85c9135fb5` (MIT).
  `dictatedSpan`, `typedOver`, `kept`, `locate`, punctuation and caret helpers
  retain the source implementations. `begin` extracts the original 24-unit
  composed-character anchors and insertion search without AX access.
- New ABI: `learningText(const char *json) -> char *` synchronously returns
  owned UTF-8 JSON; `learningTextFree(char *)` frees that response. The loader
  binds both symbols once. All request/response memory is local to one call;
  no callbacks or mutable Swift watch state. The helper logs no input text.
- This preserves Swift CollectionDifference alignment, Character counts and
  canonical equivalence, plus NSString anchor-range matching. Go Myers/rune
  and grapheme ports produced different spans for repeated Chinese text and
  different evidence for combined accents. Go still owns watch lifecycle,
  provider requests and SQLite persistence.
- Existing `InputHelper` ABI, focused-input/secure/IME contract and 12,000
  UTF-16 input limit remain unchanged. This helper does not read user input,
  access Accessibility or modify the clipboard.
- Built universal arm64/x86_64 with `native/build.sh LearningHelper`;
  upstream differential and Go regression checks use synthetic strings only.

## 2026-11-10 — Retain the original learning input

- Added `LearningInputHelper.swift`, following LiquidType v0.2.0
  `HotwordLearner.swift` begin/value/selection/stillFocused contracts after
  source review. `captureLearningInput(timeout)` returns an owned UInt64
  handle and snapshot; `readLearningInput(handle, timeout, holding)` reads the
  same retained AX element; `releaseLearningInput(handle)` releases it.
  `freeLearningInputString` frees each returned JSON buffer. A locked handle
  registry prevents stale reads/release races; read retains a local reference.
- Captures before paste to preserve the input even if focus changes immediately
  afterwards. Each delayed begin still has to locate the inserted passage.
  Reads original text before testing stable + frontmost/focus stop, so a final
  edit immediately followed by a focus switch is not lost.
- Learning permits missing caret/selection and up to 20,000 UTF-16 units;
  no-caret fields use the original six-second settle fallback. InputHelper's
  strict paste/replacement ABI and 12,000-unit verification remain unchanged.
- Retains secure-input and marked-text guards, confirmed-empty Notes handling,
  cancel/config invalidation and explicit handle cleanup on failed insertion,
  canceled observation and completed watch. No synthetic copy or text logging.
- Does not duplicate LiquidType's separate AssistiveMode browser accessibility
  activation/restoration module. Retention requires an obtainable focused AX
  element; Chrome/Electron tree activation remains a distinct compatibility gap.
