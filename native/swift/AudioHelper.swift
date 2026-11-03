import AVFoundation
import CoreAudio
import Foundation

// MARK: - C ABI
//
// Captures the selected input device, converts it to 16 kHz mono int16 and
// invokes a persistent C callback with each 2048-frame chunk plus an RMS level.
// The callback runs on AVAudioEngine's internal thread; the host must copy the
// PCM buffer before returning because it is reused by the engine.

public typealias AudioCallback = @convention(c) (UnsafePointer<Int16>?, Int32, Float) -> Void

private var audioEngine: AVAudioEngine?
private var audioCallback: AudioCallback?
private var latestLevel: Float = 0

private let targetSampleRate: Double = 16000
private let targetBufferFrames: AVAudioFrameCount = 2048

@_cdecl("audioStart")
public func audioStart(_ deviceIdPointer: UnsafeMutablePointer<CChar>?, _ cb: AudioCallback?) -> Int32 {
    _ = audioStop()
    guard let cb else { return -1 }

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
    return 0
}

@_cdecl("audioLevel")
public func audioLevel() -> Float {
    latestLevel
}

// MARK: - Private

// Converted samples waiting to fill a targetBufferFrames chunk. Only touched
// on the tap thread (and reset in audioStart before the tap is installed).
private var pending: [Int16] = []

private func convertAndDeliver(_ buffer: AVAudioPCMBuffer, converter: AVAudioConverter, target: AVAudioFormat) {
    guard buffer.frameLength > 0 else { return }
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
