#!/usr/bin/env python3
"""Native macOS quit regression; use --ref <commit> to check an older version.

Runs the real app with isolated data and without Swift helpers. A Go overlay
adds a timed quit probe, so no test hook is included in the shipping app.
"""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile

from go_overlay import add_imports

ROOT = Path(__file__).resolve().parent.parent
PROBE = r'''
func init() {
    mygo.App.SetPath(mygo.PathUserData, os.Getenv("SAYREL_QUIT_TEST_DATA"))
    mygo.App.SetPath(mygo.PathResources, os.Getenv("SAYREL_QUIT_TEST_DATA"))
    mygo.App.OnQuit(func() { log.Println("[quit-test] cleanup reached") })
    mygo.App.WhenReady(func() {
        go func() {
            time.Sleep(500 * time.Millisecond)
            mygo.RunOnMain(func() {
                var hub, answer *mygo.Window
                for _, w := range mygo.Windows() {
                    if os.Getenv("SAYREL_CHECK_OVERLAYS") != "" && w.IsPanel() {
                        w.SetBounds(mygo.Rectangle{X: 100, Y: 100, Width: 750, Height: 500})
                        frame, content := w.Bounds(), w.ContentBounds()
                        if frame != content { panic(fmt.Sprintf("overlay has native frame: window=%q frame=%+v content=%+v", w.Title(), frame, content)) }
                    }
                    switch w.Title() {
                    case "SayRel": if !w.IsPanel() { hub = w }
                    case "AI result": answer = w
                    }
                }
                if hub == nil || answer == nil { panic("quit-test: app windows missing") }
                switch os.Getenv("SAYREL_QUIT_TEST_SCENARIO") {
                case "close-windows":
                    for _, w := range []*mygo.Window{hub, answer} {
                        w.Show()
                        w.Close()
                        if w.IsDestroyed() || w.IsVisible() { panic(fmt.Sprintf("quit-test: close %s: destroyed=%v visible=%v", w.Title(), w.IsDestroyed(), w.IsVisible())) }
                    }
                case "visible-answer":
                    hub.Show()
                    answer.Show()
                }
                if os.Getenv("SAYREL_CHECK_ACTIVATION") != "" {
                    app := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
                    delegate := app.Send(objc.RegisterName("delegate"))
                    for _, visible := range []bool{false, true} {
                        hub.Hide()
                        // The same native delegate method macOS calls for a Dock click.
                        objc.Send[bool](delegate, objc.RegisterName("applicationShouldHandleReopen:hasVisibleWindows:"), app, visible)
                        if !hub.IsVisible() {
                            panic(fmt.Sprintf("activation-test: Dock reopen (visible=%v) did not show the hub", visible))
                        }
                    }
                    log.Println("[activation-test] Dock reopen showed the hub")
                }
                log.Println("[quit-test] requesting quit")
                mygo.App.Quit()
            })
        }()
    })
}
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ref", help="Read app source files from this Git ref")
    parser.add_argument("--build-only", action="store_true", help="Compile the probe without opening any windows")
    parser.add_argument("--check-overlays", action="store_true", help="Also reject native title bars on floating panels")
    parser.add_argument("--check-activation", action="store_true", help="Also check Dock reopen with hidden windows and a visible answer card")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="sayrel-quit-") as directory:
        temp = Path(directory)
        source_root = ROOT
        if args.ref:
            # Use a complete snapshot: mixing an older main.go with current
            # packages breaks when declarations move between source files.
            archive = temp / "source.tar"
            with archive.open("wb") as output:
                subprocess.run(["git", "archive", "--format=tar", args.ref], cwd=ROOT,
                               stdout=output, check=True)
            source_root = temp / "source"
            source_root.mkdir()
            subprocess.run(["tar", "-xf", str(archive), "-C", str(source_root)], check=True)
        # Current sources keep lifecycle code in internal/app. Historical
        # snapshots may still have it in the executable package.
        lifecycle = source_root / "internal/app/lifecycle.go"
        if not lifecycle.is_file():
            lifecycle = source_root / "main.go"
        source = lifecycle.read_text()
        source = add_imports(source, ("fmt", "log", "os", "time",
                                     "github.com/egoist/mygo",
                                     "github.com/ebitengine/purego/objc"))
        source = source.replace('mygo.App.SetName("SayRel")',
                                'mygo.App.SetName("SayRel Quit Test")', 1) + PROBE
        target = temp / "lifecycle.go"
        target.write_text(source)
        replacements = {str(lifecycle): str(target)}
        overlay = temp / "overlay.json"
        overlay.write_text(json.dumps({"Replace": replacements}))
        binary = temp / "quit-test"
        env = dict(os.environ, GOCACHE="/private/tmp/mygo-sayrel-gocache")
        env.pop("SAYREL_SHOW_HUB", None)
        if args.check_activation:
            env["SAYREL_CHECK_ACTIVATION"] = "1"
        else:
            env.pop("SAYREL_CHECK_ACTIVATION", None)
        if args.check_overlays:
            env["SAYREL_CHECK_OVERLAYS"] = "1"
        else:
            env.pop("SAYREL_CHECK_OVERLAYS", None)
        subprocess.run(["go", "build", "-overlay", str(overlay), "-o", str(binary), "."],
                       cwd=source_root, env=env, check=True)
        if args.build_only:
            print("PASS quit probe compiled (not launched)")
            return
        for scenario in ("hidden", "close-windows", "visible-answer"):
            data = temp / scenario
            data.mkdir()
            env.update(SAYREL_QUIT_TEST_DATA=str(data), SAYREL_QUIT_TEST_SCENARIO=scenario)
            try:
                result = subprocess.run([str(binary)], cwd=source_root, env=env, capture_output=True,
                                        text=True, timeout=12)
            except subprocess.TimeoutExpired as error:
                output = error.stderr or b""
                if isinstance(output, bytes):
                    output = output.decode(errors="replace")
                requested = "[quit-test] requesting quit" in output
                raise SystemExit(f"FAIL {scenario}: {'quit requested but process stayed alive' if requested else 'startup timed out'}")
            if result.returncode or "[quit-test] cleanup reached" not in result.stderr:
                print(result.stderr)
                raise SystemExit(f"FAIL {scenario}: exit={result.returncode}, cleanup not confirmed")
            if args.check_activation and "[activation-test]" not in result.stderr:
                raise SystemExit(f"FAIL {scenario}: Dock reopen not confirmed")
            if args.check_activation:
                print(f"PASS {scenario}: Dock reopen showed the hub", flush=True)
            print(f"PASS {scenario}: process exited and cleanup ran", flush=True)


if __name__ == "__main__":
    main()
