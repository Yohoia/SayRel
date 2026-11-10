#!/usr/bin/env python3
"""Exercise native insertion into an owned, isolated app window on macOS.

Mirrors SayRel's diagnostics/audio/insertion-native.cjs. No recording, model
requests, user document edits, settings writes, or keychain reads occur.
"""
import argparse
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import tempfile
import time

from go_overlay import add_imports

ROOT = Path(__file__).resolve().parent.parent


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--build-only", action="store_true", help="Compile the probe without signing or opening an app")
    parser.add_argument("--dictionary-learning", action="store_true", help="Check insertion and learning in an empty native NSTextView, like Notes")
    args = parser.parse_args()
    original = ROOT / "build/darwin-arm64/SayRel.app"
    if not args.build_only and not original.is_dir():
        raise SystemExit("Build the signed app first with go tool mygo build")
    with tempfile.TemporaryDirectory(prefix="sayrel-native-flow-") as directory:
        temp = Path(directory).resolve()
        data = temp / "data"
        data.mkdir()
        lifecycle = ROOT / "internal/app/lifecycle.go"
        source = lifecycle.read_text()
        dependencies = ("encoding/json", "os", "time", "log", "github.com/egoist/mygo",
                        "github.com/yohoia/mygo-sayrel/native",
                        "github.com/yohoia/mygo-sayrel/internal/insertion")
        if args.dictionary_learning:
            dependencies += ("github.com/ebitengine/purego", "github.com/ebitengine/purego/objc",
                             "github.com/yohoia/mygo-sayrel/internal/learning", "context", "path/filepath",
                             "github.com/yohoia/mygo-sayrel/internal/history", "strings")
        else:
            dependencies += ("github.com/egoist/mygo/ui",)
        source = add_imports(source, dependencies)
        overlay_source = temp / "lifecycle.go"
        fixture = "dictionary_learning_probe.go.txt" if args.dictionary_learning else "native_flow_probe.go.txt"
        overlay_source.write_text(source + "\n" + (ROOT / "scripts/fixtures" / fixture).read_text())
        subprocess.run(["gofmt", "-w", str(overlay_source)], check=True)
        entrypoint = temp / "main.go"
        entrypoint.write_text('package main\nimport "github.com/yohoia/mygo-sayrel/internal/app"\n'
                              'func main() { app.RunNativeProbe() }\n')
        overlay = temp / "overlay.json"
        overlay.write_text(json.dumps({"Replace": {str(lifecycle): str(overlay_source),
                                                   str(ROOT / "main.go"): str(entrypoint)}}))
        env = dict(os.environ, GOCACHE="/private/tmp/mygo-sayrel-gocache")
        if args.build_only:
            subprocess.run(["go", "build", "-overlay", str(overlay), "-o", str(temp / "native-flow-test"), "."], cwd=ROOT, env=env, check=True)
            print("PASS native insertion probe compiled (not launched)")
            return
        bundle = temp / "SayRel Acceptance.app"
        shutil.copytree(original, bundle)
        binary = bundle / "Contents/MacOS/SayRel"
        subprocess.run(["go", "build", "-overlay", str(overlay), "-o", str(binary), "."], cwd=ROOT, env=env, check=True)
        config = json.loads((ROOT / "mygo.json").read_text())
        subprocess.run(["codesign", "--force", "--deep", "--options", "runtime", "--sign",
                        config["macos"]["signingIdentity"], "--entitlements", str(ROOT / "sayrel.entitlements"), str(bundle)], check=True, capture_output=True)
        report = temp / "report.json"
        try:
            subprocess.run(["open", "-n", "-a", str(bundle),
                            "--env", f"SAYREL_PROBE_DATA={data}",
                            "--env", f"SAYREL_PROBE_REPORT={report}",
                            "--env", f"SAYREL_PROBE_RESOURCES={original / 'Contents/Resources'}"], check=True)
            deadline = time.monotonic() + 20
            while not report.exists() and time.monotonic() < deadline:
                time.sleep(.1)
            if not report.exists():
                raise SystemExit("BLOCKED: native probe did not report before its deadline")
            result = json.loads(report.read_text())
            print(json.dumps(result, ensure_ascii=False, indent=2))
            expected = ("native_insertion", "dictionary_learning", "undo_rejection", "retained_field_after_focus_switch", "optional_caret_large_field", "released_handle_unreadable", "unreadable_input_protected") if args.dictionary_learning else ("native_insertion", "native_replacement")
            if any(result.get(key) != "passed" for key in expected):
                raise SystemExit(1)
        finally:
            # Only match this exact owned temporary executable; never quit
            # the user's normal SayRel app or remove a bundle still running.
            stop_owned_probe(binary)


def owned_pids(binary):
    result = subprocess.run(["ps", "-axo", "pid=,comm="], text=True, capture_output=True, check=True)
    return [int(parts[0]) for line in result.stdout.splitlines()
            if len(parts := line.strip().split(None, 1)) == 2 and parts[1] == str(binary)]


def stop_owned_probe(binary):
    for sig in (None, signal.SIGTERM, signal.SIGKILL):
        if sig is not None:
            for pid in owned_pids(binary):
                try:
                    os.kill(pid, sig)
                except ProcessLookupError:
                    pass
        deadline = time.monotonic() + 2
        while owned_pids(binary) and time.monotonic() < deadline:
            time.sleep(.1)
        if not owned_pids(binary):
            return
    raise RuntimeError("Owned probe is still running; temporary cleanup could not complete")


if __name__ == "__main__":
    main()
