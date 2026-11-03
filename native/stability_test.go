package native

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

func manual(t *testing.T) {
	t.Helper()
	if os.Getenv("SAYREL_MANUAL") == "" {
		t.Skip("set SAYREL_MANUAL=1 to run manual native tests")
	}
}

func envInt(name string, def int) int {
	if v := os.Getenv(name); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}

// rssKB reports this process's resident set size in KB via ps(1). It returns
// -1 when the measurement is unavailable so callers can skip assertions.
func rssKB() int64 {
	out, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(os.Getpid())).Output()
	if err != nil {
		return -1
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return -1
	}
	return v
}

// memoryLimitKB is the growth threshold past which a stability test fails.
// Defaults to 128 MB; override with SAYREL_MEM_LIMIT_KB.
func memoryLimitKB(t *testing.T) int64 {
	t.Helper()
	return int64(envInt("SAYREL_MEM_LIMIT_KB", 128*1024))
}

// TestAsyncRequestStress drives the shared request hub through many one-shot
// async calls. It exercises the same persistent purego callback that the
// keyboard and audio paths use, without needing accessibility or mic access.
func TestAsyncRequestStress(t *testing.T) {
	const iterations = 500
	start := time.Now()
	for i := 0; i < iterations; i++ {
		json, err := DeviceIsLidOpenAsync(3 * time.Second)
		if err != nil {
			t.Fatalf("iteration %d: %v", i, err)
		}
		if json == "" {
			t.Fatalf("iteration %d: empty payload", i)
		}
	}
	t.Logf("%d async round-trips in %s", iterations, time.Since(start))

	utilHub.mu.Lock()
	pending := len(utilHub.pending)
	utilHub.mu.Unlock()
	if pending != 0 {
		t.Fatalf("expected drained request hub, got %d pending", pending)
	}
}

// TestManualKeyboardFn drives the persistent event-tap callback with many Fn
// presses. Each press produces a down and an up event, so the default 1000
// events is about 500 presses. Override with SAYREL_FN_EVENTS and
// SAYREL_FN_TIMEOUT_SEC.
func TestManualKeyboardFn(t *testing.T) {
	manual(t)

	target := envInt("SAYREL_FN_EVENTS", 1000)
	timeout := time.Duration(envInt("SAYREL_FN_TIMEOUT_SEC", 600)) * time.Second

	events := make(chan KeyEvent, 256)
	unsub := KeyboardOnKey(func(e KeyEvent) {
		select {
		case events <- e:
		default:
		}
	})
	defer unsub()

	if err := KeyboardStart(); err != nil {
		t.Fatal(err)
	}
	defer KeyboardStop()

	startRSS := rssKB()
	var minRSS, maxRSS = startRSS, startRSS
	start := time.Now()
	count := 0
	sampleEvery := 250

	t.Logf("press/release Fn repeatedly: target %d events, timeout %s", target, timeout)
	deadline := time.After(timeout)
	for count < target {
		select {
		case e := <-events:
			if e.Combination != "Fn" {
				continue
			}
			count++
			if count%sampleEvery == 0 || count == target {
				if kb := rssKB(); kb >= 0 {
					if kb > maxRSS {
						maxRSS = kb
					}
					if kb < minRSS {
						minRSS = kb
					}
					t.Logf("%d events rss=%dKB (Δ%+dKB) elapsed=%s", count, kb, kb-startRSS, time.Since(start).Round(time.Millisecond))
				}
			}
		case <-deadline:
			t.Fatalf("timeout after %s: collected %d/%d events", timeout, count, target)
		}
	}

	elapsed := time.Since(start)
	finalRSS := rssKB()
	if finalRSS > maxRSS {
		maxRSS = finalRSS
	}
	t.Logf("collected %d events in %s (%.1f events/s)", count, elapsed.Round(time.Millisecond), float64(count)/elapsed.Seconds())
	t.Logf("rss start=%dKB min=%dKB max=%dKB final=%dKB growth=%+dKB", startRSS, minRSS, maxRSS, finalRSS, finalRSS-startRSS)
	if startRSS >= 0 && finalRSS >= 0 && finalRSS-startRSS > memoryLimitKB(t) {
		t.Fatalf("memory grew %dKB during %d Fn events; likely callback leak", finalRSS-startRSS, count)
	}
}

// TestManualAudioCapture captures the default mic for SAYREL_AUDIO_SECONDS
// (default 600s) and samples RSS to catch PCM callback leaks.
func TestManualAudioCapture(t *testing.T) {
	manual(t)

	duration := time.Duration(envInt("SAYREL_AUDIO_SECONDS", 600)) * time.Second

	chunks := make(chan int, 512)
	err := AudioStart("", func(data []int16, _ float32) {
		select {
		case chunks <- len(data):
		default:
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer AudioStop()

	startRSS := rssKB()
	var minRSS, maxRSS = startRSS, startRSS
	start := time.Now()
	n := 0
	sampleEvery := 5 * time.Second
	nextSample := start.Add(sampleEvery)

	t.Logf("capturing default microphone for %s", duration)
	deadline := time.After(duration)
	for {
		select {
		case <-chunks:
			n++
			if now := time.Now(); now.After(nextSample) {
				if kb := rssKB(); kb >= 0 {
					if kb > maxRSS {
						maxRSS = kb
					}
					if kb < minRSS {
						minRSS = kb
					}
					t.Logf("%d chunks rss=%dKB (Δ%+dKB) elapsed=%s", n, kb, kb-startRSS, time.Since(start).Round(time.Second))
				}
				nextSample = now.Add(sampleEvery)
			}
		case <-deadline:
			elapsed := time.Since(start)
			finalRSS := rssKB()
			if finalRSS > maxRSS {
				maxRSS = finalRSS
			}
			t.Logf("captured %d chunks in %s (%.1f chunks/s)", n, elapsed.Round(time.Millisecond), float64(n)/elapsed.Seconds())
			t.Logf("rss start=%dKB min=%dKB max=%dKB final=%dKB growth=%+dKB", startRSS, minRSS, maxRSS, finalRSS, finalRSS-startRSS)
			if n == 0 {
				t.Fatal("no audio chunks received; is mic permission granted?")
			}
			if startRSS >= 0 && finalRSS >= 0 && finalRSS-startRSS > memoryLimitKB(t) {
				t.Fatalf("memory grew %dKB during %s audio capture; likely callback leak", finalRSS-startRSS, duration)
			}
			return
		}
	}
}
