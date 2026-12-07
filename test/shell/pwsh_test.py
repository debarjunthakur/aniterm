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

sys.stdout.reconfigure(encoding="utf-8")

EXE = os.path.abspath(sys.argv[1])
HOOK = open(sys.argv[2]).read().replace("__ANITERM_BIN__", EXE)
SHELLS = sys.argv[3:] or ["pwsh", "powershell"]

tmp = tempfile.mkdtemp()
open(os.path.join(tmp, "zzfile.txt"), "w").close()  # something for Tab to complete
hook_path = os.path.join(tmp, "hook.ps1")
# Keep test commands out of the real history, and stop PSReadLine's own prediction
# from putting text on screen that looks like our ghost.
QUIET = """
Set-PSReadLineOption -HistorySaveStyle SaveNothing
try { Set-PSReadLineOption -PredictionSource None } catch {}
"""
open(hook_path, "w").write(HOOK + QUIET)
os.environ["ANITERM_CONFIG"] = os.path.join(tmp, "config.json")


def aniterm(*args):
    subprocess.run([EXE, *args], check=True, capture_output=True)


aniterm("speed", "4")

# (name, keys, output line expected, how many times)
# A number among the keys is a pause in seconds.
CASES = [
    ("typing", ["echo ONE", "\r"], "ONE", 1),
    ("backspace", ["echo TWOX", "\x7f", "\r"], "TWO", 1),
    ("history", ["echo HIST", "\r", "\x1b[A", "\r"], "HIST", 2),
    ("special chars", ["echo 'a`b;c'", "\r"], "a`b;c", 1),
    ("repeated up", ["echo A", "\r", "echo B", "\r", "\x1b[A\x1b[A", "\r"], "A", 2),
]

# (style settings, name, keys, output line expected, text that must appear on screen)
STYLED = [
    ({"typing": "blur"}, "blur glyphs", ["echo BL", "\r"], "BL", "\u2591"),
    ({"typing": "spring"}, "spring", ["echo spr", "\r"], "spr", ""),
    ({"typing": "tracking"}, "tracking", ["echo trk", "\r"], "trk", ""),
    ({"backspace": "accelerate"}, "ctrl+backspace", ["echo KEEP gone", 1, "\x08", 1, "\r"], "KEEP", ""),
    ({"tab": "snap"}, "snap", ["echo .\\zzf", 1, "\t", 1, "\r"], ".\\zzfile.txt", ""),
    ({"tab": "ghost"}, "ghost not run", ["echo .\\zzf", 4, "\r"], ".\\zzf", "ile.txt"),
    ({"tab": "ghost"}, "ghost then tab", ["echo .\\zzf", 4, "\t", 1, "\r"], ".\\zzfile.txt", "ile.txt"),
    ({"tab": "ghost"}, "fast typing", ["echo QUICK123\r"], "QUICK123", ""),
    ({"tab": "keycap"}, "keycap", ["echo .\\zzf", 4, "\r"], ".\\zzf", "Tab"),
]


def run(shell, keys):
    proc = winpty.PtyProcess.spawn(
        [shell, "-NoLogo", "-NoProfile", "-NoExit", "-Command", f". '{hook_path}'"], cwd=tmp, dimensions=(40, 200))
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
        if isinstance(key, str):
            proc.write(key)
            key = 0.15
        time.sleep(key)
    time.sleep(3)
    proc.terminate(force=True)
    text = re.sub(r"\x1b\[[0-9;?]*[a-zA-Z]|\x1b\][^\x07]*\x07", "", "".join(out))
    return [line.strip() for line in text.replace("\r", "\n").split("\n")], text


def check(shell, name, keys, want, times, screen="", forbidden=None):
    lines, text = run(shell, keys)
    ok = lines.count(want) >= times and screen in text and forbidden not in lines and "custom key handler" not in text
    print(f"{'ok  ' if ok else 'FAIL'} {shell:10} {name}", flush=True)
    if not ok:
        print(text[-600:])
    return not ok


failures = 0
for shell in SHELLS:
    aniterm("reset")
    aniterm("speed", "4")
    for case in CASES:
        failures += check(shell, *case)
    for settings, name, keys, want, screen in STYLED:
        aniterm("reset")
        for kind, style in settings.items():
            aniterm(kind, style)
        forbidden = "gone" if name == "ctrl+backspace" else None
        failures += check(shell, name, keys, want, 1, screen, forbidden)
    # Control: without the ghost style the suggestion must not appear on screen.
    aniterm("reset")
    _, text = run(shell, ["echo .\\zzf", 4, "\r"])
    clean = "ile.txt" not in text
    print(f"{'ok  ' if clean else 'FAIL'} {shell:10} no hint by default", flush=True)
    failures += not clean
sys.exit(1 if failures else 0)
