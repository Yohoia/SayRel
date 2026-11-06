#!/usr/bin/env python3
"""Opt-in configured-model routing check with generated non-sensitive text.

Runs against a private SQLite backup and settings copy. No recording, browser
opening, production history writes or secret/model-text output occurs.
"""
import os
import argparse
from pathlib import Path
import shutil
import sqlite3
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent.parent


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--web-answers', action='store_true', help='Check the configured model with synthetic retrieval pages; no Firecrawl account is used')
    parser.add_argument('--live-search', action='store_true', help='Run one public query using the configured DeepSeek Search API account')
    args = parser.parse_args()
    source = Path.home() / "Library/Application Support/SayRel"
    required = ["settings.json", "credentials/master.key", "credentials/credentials.db"]
    if not all((source / name).is_file() for name in required):
        raise SystemExit("Existing SayRel model configuration is unavailable")
    with tempfile.TemporaryDirectory(prefix="sayrel-voice-actions-") as directory:
        target = Path(directory)
        (target / "credentials").mkdir(mode=0o700)
        for name in required[:2]:
            shutil.copyfile(source / name, target / name)
            (target / name).chmod(0o600)
        original = sqlite3.connect(f"file:{source}/credentials/credentials.db?mode=ro", uri=True)
        copy = sqlite3.connect(target / "credentials/credentials.db")
        try:
            original.backup(copy)
        finally:
            copy.close()
            original.close()
        (target / "credentials/credentials.db").chmod(0o600)
        env = dict(os.environ, GOCACHE="/private/tmp/mygo-sayrel-gocache", SAYREL_LIVE_TEST_CONFIG=str(target))
        test = '^TestWebAnswersLiveModel$' if args.web_answers else '^TestVoiceActionsLiveRouting$'
        if args.live_search:
            test = '^TestWebAnswersLiveSearch$'
            env['SAYREL_LIVE_SEARCH'] = '1'
        subprocess.run(["go", "test", "./internal/flow", "-run", test, "-count=1", "-v"],
                       cwd=ROOT, env=env, check=True, timeout=300)


if __name__ == "__main__":
    main()
