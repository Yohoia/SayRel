import AVFoundation
import CoreMediaIO
import CoreAudio
import Foundation
import Accelerate

// MARK: - C ABI
//
// Captures the selected input device, converts it to 16 kHz mono int16 and
// invokes a persistent C callback with each 2048-frame chunk plus an RMS level.
// The callback runs on AVAudioEngine's internal thread; the host must copy the
// PCM buffer before returning because it is reused by the engine.
//
// audioBand additionally exposes the AnalyserNode-equivalent frequency energy
// that drives the floating-bar waveform: an fftSize-2048 Blackman-windowed FFT
// over the hardware-rate input, mapped to byte frequency data (0..255) and
// smoothed with smoothingTimeConstant 0.7, then averaged across bins 14..140.

public typealias AudioCallback = @convention(c) (UnsafePointer<Int16>?, Int32, Float) -> Void

private var audioEngine: AVAudioEngine?
private var audioCallback: AudioCallback?
private var latestLevel: Float = 0

private let targetSampleRate: Double = 16000
private let targetBufferFrames: AVAudioFrameCount = 2048

private let fftSize = 2048
private let fftLog2n: vDSP_Length = 11
private var fftSetup: FFTSetup?
private var fftReal: [Float] = []
private var fftImag: [Float] = []
private var blackmanWindow: [Float] = []
private var blackmanGain: Float = 1
private var fftWindow: [Float] = []
private var smoothedBand: Float = 0
private var bandSmoothing: Float = 0.06

@_cdecl("audioStart")
public func audioStart(_ deviceIdPointer: UnsafeMutablePointer<CChar>?, _ cb: AudioCallback?) -> Int32 {
    _ = audioStop()
    guard let cb else { return -1 }

    let permission = audioPermissionStatus()
    if permission == 0 {
        if audioRequestPermission() != 1 { return -3 }
    } else if permission != 1 {
        return -3
    }

    let deviceId = deviceIdPointer.map { String(cString: $0) } ?? ""
    let engine = AVAudioEngine()
    let input = engine.inputNode

    guard let target = AVAudioFormat(
        commonFormat: .pcmFormatInt16,
        sampleRate: targetSampleRate,
        channels: 1,
        interleaved: false
    ) else {
        return -1
    }

    if !deviceId.isEmpty {
        selectInputDevice(deviceId, input: input)
    }

    // installTap must use the hardware format; asking for 16 kHz Int16 there
    // raises an uncaught NSException ("format mismatch") and kills the app.
    let hardware = input.outputFormat(forBus: 0)
    guard hardware.sampleRate > 0, hardware.channelCount > 0,
          let converter = AVAudioConverter(from: hardware, to: target) else {
        return -2
    }
    pending = []
    pending.reserveCapacity(Int(targetBufferFrames) * 2)
    fftWindow.removeAll(keepingCapacity: true)
    smoothedBand = 0
    ensureFFT()
    bandSmoothing = Float(1 - exp(-Double(fftSize) / (0.7 * hardware.sampleRate)))

    let tapFrames = AVAudioFrameCount(hardware.sampleRate * 0.1)
    input.installTap(onBus: 0, bufferSize: tapFrames, format: hardware) { buffer, _ in
        convertAndDeliver(buffer, converter: converter, target: target)
    }

    audioCallback = cb
    do {
        try engine.start()
    } catch {
        input.removeTap(onBus: 0)
        audioCallback = nil
        return -1
    }

    audioEngine = engine
    return 0
}

@_cdecl("audioStop")
public func audioStop() -> Int32 {
    if let engine = audioEngine {
        engine.inputNode.removeTap(onBus: 0)
        engine.stop()
    }
    audioEngine = nil
    audioCallback = nil
    latestLevel = 0
    fftWindow.removeAll(keepingCapacity: true)
    smoothedBand = 0
    return 0
}

@_cdecl("audioLevel")
public func audioLevel() -> Float {
    latestLevel
}

@_cdecl("audioPermissionStatus")
public func audioPermissionStatus() -> Int32 {
    switch AVCaptureDevice.authorizationStatus(for: .audio) {
    case .authorized:
        return 1
    case .denied, .restricted:
        return 2
    case .notDetermined:
        return 0
    @unknown default:
        return 0
    }
}

// Typeless main permission:diagnose-microphone: getMediaAccessStatus
// "restricted" → 2 systemPermissionRestricted, "denied"/"not-determined" → 1
// systemPermissionDenied, otherwise 0 systemPermissionGrantedButDeviceUnavailable.
@_cdecl("audioDiagnosePermission")
public func audioDiagnosePermission() -> Int32 {
    switch AVCaptureDevice.authorizationStatus(for: .audio) {
    case .restricted:
        return 2
    case .denied, .notDetermined:
        return 1
    default:
        return 0
    }
}

@_cdecl("audioRequestPermission")
public func audioRequestPermission() -> Int32 {
    if audioPermissionStatus() == 1 { return 1 }
    if audioPermissionStatus() == 2 { return 2 }
    let semaphore = DispatchSemaphore(value: 0)
    var granted = false
    AVCaptureDevice.requestAccess(for: .audio) { ok in
        granted = ok
        semaphore.signal()
    }
    semaphore.wait()
    return granted ? 1 : 2
}

@_cdecl("audioBand")
public func audioBand() -> Float {
    smoothedBand
}

// MARK: - Private

// Converted samples waiting to fill a targetBufferFrames chunk. Only touched
// on the tap thread (and reset in audioStart before the tap is installed).
private var pending: [Int16] = []

private func convertAndDeliver(_ buffer: AVAudioPCMBuffer, converter: AVAudioConverter, target: AVAudioFormat) {
    guard buffer.frameLength > 0 else { return }
    accumulateFFT(buffer)
    let ratio = target.sampleRate / buffer.format.sampleRate
    let capacity = AVAudioFrameCount(Double(buffer.frameLength) * ratio) + 32
    guard let out = AVAudioPCMBuffer(pcmFormat: target, frameCapacity: capacity) else { return }

    var consumed = false
    var error: NSError?
    let status = converter.convert(to: out, error: &error) { _, inputStatus in
        if consumed {
            inputStatus.pointee = .noDataNow
            return nil
        }
        consumed = true
        inputStatus.pointee = .haveData
        return buffer
    }
    guard status != .error, out.frameLength > 0, let data = out.int16ChannelData?[0] else { return }
    pending.append(contentsOf: UnsafeBufferPointer(start: data, count: Int(out.frameLength)))

    let chunk = Int(targetBufferFrames)
    while pending.count >= chunk {
        pending.withUnsafeBufferPointer { ptr in
            deliver(ptr.baseAddress!, count: chunk)
        }
        pending.removeFirst(chunk)
    }
}

private func deliver(_ samples: UnsafePointer<Int16>, count: Int) {
    guard let cb = audioCallback else { return }
    latestLevel = rmsInt16(samples, count: count)
    cb(samples, Int32(count), latestLevel)
}

private func rmsInt16(_ samples: UnsafePointer<Int16>, count: Int) -> Float {
    var sum: Double = 0
    for i in 0..<count {
        let s = Double(samples[i])
        sum += s * s
    }
    let mean = sum / Double(count)
    return Float(sqrt(mean) / 32768.0)
}

// MARK: - AnalyserNode-equivalent band energy

private func ensureFFT() {
    guard fftSetup == nil else { return }
    fftSetup = vDSP_create_fftsetup(fftLog2n, FFTRadix(kFFTRadix2))
    fftReal = [Float](repeating: 0, count: fftSize)
    fftImag = [Float](repeating: 0, count: fftSize)
    let n = Float(fftSize)
    blackmanWindow = (0..<fftSize).map { i in
        let x = Float(i)
        return 0.42 - 0.5 * cos(2 * Float.pi * x / (n - 1)) + 0.08 * cos(4 * Float.pi * x / (n - 1))
    }
    blackmanGain = blackmanWindow.reduce(0, +) / n
}

private func accumulateFFT(_ buffer: AVAudioPCMBuffer) {
    guard buffer.frameLength > 0,
          let channel = buffer.floatChannelData?[0] else { return }
    ensureFFT()
    let frames = Int(buffer.frameLength)
    let src = UnsafeBufferPointer(start: channel, count: frames)
    var offset = 0
    while offset < frames {
        let take = min(frames - offset, fftSize - fftWindow.count)
        for i in 0..<take {
            fftWindow.append(src[offset + i])
        }
        offset += take
        if fftWindow.count == fftSize {
            processFFTBlock()
            fftWindow.removeAll(keepingCapacity: true)
        }
    }
}

private func processFFTBlock() {
    guard let setup = fftSetup, fftWindow.count == fftSize else { return }
    for i in 0..<fftSize {
        fftReal[i] = fftWindow[i] * blackmanWindow[i]
        fftImag[i] = 0
    }
    fftReal.withUnsafeMutableBufferPointer { realBuf in
        fftImag.withUnsafeMutableBufferPointer { imagBuf in
            var split = DSPSplitComplex(realp: realBuf.baseAddress!, imagp: imagBuf.baseAddress!)
            vDSP_fft_zrip(setup, &split, 1, fftLog2n, FFTDirection(FFT_FORWARD))
        }
    }
    let end = min(140, fftSize / 2 - 1)
    guard end >= 14 else { return }
    var byteSum: Float = 0
    let count = Float(end - 14 + 1)
    for k in 14...end {
        let re = fftReal[k]
        let im = fftImag[k]
        let magnitude = 2 * sqrt(re * re + im * im) / Float(fftSize) / blackmanGain
        let db = 20 * log10(max(magnitude, 1e-7))
        let byte = max(0, min(255, (db + 100) / 70 * 255))
        byteSum += byte
    }
    let raw = byteSum / count
    smoothedBand += bandSmoothing * (raw - smoothedBand)
}

private func selectInputDevice(_ uid: String, input: AVAudioIONode) {
    guard let deviceID = audioDeviceID(forUID: uid) else { return }
    guard let unit = input.audioUnit else { return }
    var id = deviceID
    _ = AudioUnitSetProperty(
        unit,
        kAudioOutputUnitProperty_CurrentDevice,
        kAudioUnitScope_Global,
        0,
        &id,
        UInt32(MemoryLayout<AudioDeviceID>.size)
    )
}

private func audioDeviceID(forUID uid: String) -> AudioDeviceID? {
    var address = AudioObjectPropertyAddress(
        mSelector: kAudioHardwarePropertyDevices,
        mScope: kAudioObjectPropertyScopeGlobal,
        mElement: kAudioObjectPropertyElementMain
    )
    var size: UInt32 = 0
    guard AudioObjectGetPropertyDataSize(AudioObjectID(kAudioObjectSystemObject), &address, 0, nil, &size) == noErr else {
        return nil
    }
    let count = Int(size) / MemoryLayout<AudioDeviceID>.size
    var ids = [AudioDeviceID](repeating: 0, count: count)
    guard AudioObjectGetPropertyData(AudioObjectID(kAudioObjectSystemObject), &address, 0, nil, &size, &ids) == noErr else {
        return nil
    }
    for id in ids {
        var uidAddress = AudioObjectPropertyAddress(
            mSelector: kAudioDevicePropertyDeviceUID,
            mScope: kAudioObjectPropertyScopeGlobal,
            mElement: kAudioObjectPropertyElementMain
        )
        var value: CFString = "" as CFString
        var valueSize = UInt32(MemoryLayout<CFString>.size)
        let status = withUnsafeMutablePointer(to: &value) { ptr in
            AudioObjectGetPropertyData(id, &uidAddress, 0, nil, &valueSize, ptr)
        }
        if status == noErr, (value as String) == uid {
            return id
        }
    }
    return nil
}
