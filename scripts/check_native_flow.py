#!/usr/bin/env python3
"""Exercise native insertion into an owned, isolated app window on macOS.

Mirrors SayRel's diagnostics/audio/insertion-native.cjs. No recording, model
requests, user document edits, settings writes, or keychain reads occur.
"""
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import tempfile
import time

ROOT = Path(__file__).resolve().parent.parent


def main():
    original = ROOT / "build/darwin-arm64/SayRel.app"
    if not original.is_dir():
        raise SystemExit("Build the signed app first with go tool mygo build")
    with tempfile.TemporaryDirectory(prefix="sayrel-native-flow-") as directory:
        temp = Path(directory).resolve()
        data = temp / "data"
        data.mkdir()
        source = (ROOT / "main.go").read_text().replace("func main() {", "func productionMain() {", 1)
        overlay_source = temp / "main.go"
        overlay_source.write_text(source + "\n" + (ROOT / "scripts/native_flow_probe.go.txt").read_text())
        subprocess.run(["gofmt", "-w", str(overlay_source)], check=True)
        overlay = temp / "overlay.json"
        overlay.write_text(json.dumps({"Replace": {str(ROOT / "main.go"): str(overlay_source)}}))
        bundle = temp / "SayRel Acceptance.app"
        shutil.copytree(original, bundle)
        binary = bundle / "Contents/MacOS/SayRel"
        env = dict(os.environ, GOCACHE="/private/tmp/mygo-sayrel-gocache")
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
            if result.get("native_insertion") != "passed" or result.get("native_replacement") != "passed":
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
