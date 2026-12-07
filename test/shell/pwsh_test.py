#!/usr/bin/env python3
"""End-to-end checks for the PowerShell hook (Windows only, needs pywinpty).

Starts an interactive PowerShell in a ConPTY with the hook loaded, types keys,
and checks what the shell ran and that no key handler raised an error.

Usage: pwsh_test.py aniterm.exe aniterm.ps1 [pwsh powershell]
"""
import os
import re
import subprocess
import sys
import tempfile
import threading
import time

import winpty

EXE = os.path.abspath(sys.argv[1])
HOOK = open(sys.argv[2]).read().replace("__ANITERM_BIN__", EXE)
SHELLS = sys.argv[3:] or ["pwsh", "powershell"]

tmp = tempfile.mkdtemp()
hook_path = os.path.join(tmp, "hook.ps1")
open(hook_path, "w").write(HOOK)
os.environ["ANITERM_CONFIG"] = os.path.join(tmp, "config.json")
subprocess.run([EXE, "speed", "4"], check=True, capture_output=True)

# (name, keys, output line expected, how many times)
CASES = [
    ("typing", ["echo ONE", "\r"], "ONE", 1),
    ("backspace", ["echo TWOX", "\x7f", "\r"], "TWO", 1),
    ("history", ["echo HIST", "\r", "\x1b[A", "\r"], "HIST", 2),
    ("special chars", ["echo 'a`b;c'", "\r"], "a`b;c", 1),
    ("repeated up", ["echo A", "\r", "echo B", "\r", "\x1b[A\x1b[A", "\r"], "A", 2),
]


def run(shell, keys):
    proc = winpty.PtyProcess.spawn(
        [shell, "-NoLogo", "-NoProfile", "-NoExit", "-Command", f". '{hook_path}'"], dimensions=(40, 200))
    out = []

    def pump():
        while proc.isalive():
            try:
                out.append(proc.read(4096))
            except Exception:
                break

    threading.Thread(target=pump, daemon=True).start()
    deadline = time.time() + 40  # a cold Windows PowerShell can take a while to start
    while time.time() < deadline and not any("PS " in chunk for chunk in out):
        time.sleep(0.2)
    time.sleep(1)
    for key in keys:
        proc.write(key)
        time.sleep(0.15)
    time.sleep(3)
    proc.terminate(force=True)
    text = re.sub(r"\x1b\[[0-9;?]*[a-zA-Z]|\x1b\][^\x07]*\x07", "", "".join(out))
    return [line.strip() for line in text.replace("\r", "\n").split("\n")], text


failures = 0
for shell in SHELLS:
    for name, keys, want, times in CASES:
        lines, text = run(shell, keys)
        ok = lines.count(want) >= times and "custom key handler" not in text
        print(f"{'ok  ' if ok else 'FAIL'} {shell:10} {name}")
        if not ok:
            print(text[-600:])
            failures += 1
sys.exit(1 if failures else 0)
