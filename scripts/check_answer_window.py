#!/usr/bin/env python3
"""Check the real answer panel on macOS using synthetic text only.

No recording, model requests, user settings, or keychain access. The Go overlay
calls the production answerWindow.Show without starting SayRel's normal services.
"""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile

from go_overlay import add_imports

ROOT = Path(__file__).resolve().parent.parent


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--baseline-ref", help="Compare the answer window from a Git revision without modifying the checkout")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="sayrel-answer-window-") as directory:
        temp = Path(directory)
        lifecycle = ROOT / "internal/app/lifecycle.go"
        source = add_imports(lifecycle.read_text(), (
            "encoding/json", "os", "time", "github.com/ebitengine/purego/objc",
        ))
        probe = temp / "lifecycle.go"
        probe.write_text(source + "\n" + (ROOT / "scripts/fixtures/answer_window_probe.go.txt").read_text())
        subprocess.run(["gofmt", "-w", str(probe)], check=True)
        entry = temp / "main.go"
        entry.write_text('package main\nimport "github.com/yohoia/mygo-sayrel/internal/app"\n'
                         'func main() { app.RunAnswerWindowProbe() }\n')
        overlay = temp / "overlay.json"
        replacements = {
            str(lifecycle): str(probe), str(ROOT / "main.go"): str(entry),
        }
        if args.baseline_ref:
            baseline = temp / "answer_window.go"
            baseline.write_text(subprocess.run(
                ["git", "show", f"{args.baseline_ref}:internal/app/answer_window.go"],
                cwd=ROOT, text=True, capture_output=True, check=True).stdout)
            replacements[str(ROOT / "internal/app/answer_window.go")] = str(baseline)
        overlay.write_text(json.dumps({"Replace": replacements}))
        env = dict(os.environ, GOCACHE="/private/tmp/mygo-sayrel-gocache",
                   SAYREL_PROBE_REPORT=str(temp / "report.json"),
                   SAYREL_PROBE_COVER_REQUEST=str(temp / "cover-request"),
                   SAYREL_PROBE_COVER_READY=str(temp / "cover-ready"))
        binary = temp / "answer-window-probe"
        subprocess.run(["go", "build", "-overlay", str(overlay), "-o", str(binary), "."],
                       cwd=ROOT, env=env, check=True)
        cover = subprocess.Popen([str(binary)], cwd=ROOT, env=dict(env, SAYREL_PROBE_COVER="1"),
                                 stdout=subprocess.DEVNULL)
        try:
            subprocess.run([str(binary)], cwd=ROOT, env=env, check=True, timeout=20,
                           stdout=subprocess.DEVNULL)
        finally:
            cover.terminate()
            try:
                cover.wait(timeout=3)
            except subprocess.TimeoutExpired:
                cover.kill()
                cover.wait()
        result = json.loads((temp / "report.json").read_text())
        print(json.dumps(result, indent=2))
        if not result["passed"]:
            raise SystemExit(1)


if __name__ == "__main__":
    main()
