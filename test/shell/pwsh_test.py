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
# F2 dumps the three screen rows around the cursor: characters, then their colors.
Set-PSReadLineKeyHandler -Key F2 -ScriptBlock {
    $y = [Console]::CursorTop
    $cells = $Host.UI.RawUI.GetBufferContents([System.Management.Automation.Host.Rectangle]::new(0, $y - 1, 119, $y + 1))
    $rows = foreach ($r in 0..2) {
        -join (0..119 | ForEach-Object { $cells[$r, $_].Character })
        (0..119 | ForEach-Object { "$([int]$cells[$r, $_].ForegroundColor).$([int]$cells[$r, $_].BackgroundColor)" }) -join ' '
    }
    [IO.File]::AppendAllLines($env:ANITERM_DUMP, [string[]]$rows)
}
"""
open(hook_path, "w").write(HOOK + QUIET)
os.environ.pop("WT_SESSION", None)  # setting a style must not edit the real terminal
os.environ["ANITERM_CONFIG"] = os.path.join(tmp, "config.json")


def aniterm(*args):
    subprocess.run([EXE, *args], check=True, capture_output=True)


aniterm("speed", "4")

LEFT, HOME, END = "\x1b[D", "\x1b[H", "\x1b[F"
CTRL_LEFT, SHIFT_LEFT, SHIFT_HOME, F2 = "\x1b[1;5D", "\x1b[1;2D", "\x1b[1;2H", "\x1bOQ"

# (name, keys, output line expected, how many times)
# A number among the keys is a pause in seconds.
CASES = [
    ("typing", ["echo ONE", "\r"], "ONE", 1),
    ("backspace", ["echo TWOX", "\x7f", "\r"], "TWO", 1),
    ("history", ["echo HIST", "\r", "\x1b[A", "\r"], "HIST", 2),
    ("special chars", ["echo 'a`b;c'", "\r"], "a`b;c", 1),
    ("repeated up", ["echo A", "\r", "echo B", "\r", "\x1b[A\x1b[A", "\r"], "A", 2),
    ("left arrow", ["echo AC", 1, LEFT, 1, "B", 1, "\r"], "ABC", 1),
    ("home and end", ["cho HE", 1, HOME, 1, "e", 1, END, 1, "Z", "\r"], "HEZ", 1),
    ("word jump", ["echo one two", 1, CTRL_LEFT, 1, "X", 1, "\r"], "Xtwo", 1),
    ("type over selection", ["echo XXX", 1, SHIFT_LEFT, SHIFT_LEFT, SHIFT_LEFT, 1, "O", 1, "K", 1, "\r"], "OK", 1),
    ("delete selection", ["echo GOODbad", 1, SHIFT_LEFT, 1, SHIFT_LEFT, 1, SHIFT_LEFT, 1, "\x7f", 1, "\r"], "GOOD", 1),
    ("select to home", ["junk", 1, SHIFT_HOME, 1, "e", 1, "cho SEL", "\r"], "SEL", 1),
    ("held arrow", ["echo ABCDE", 1, LEFT * 4, 1, "-", 1, "\r"], "A-BCDE", 1),
    ("wrapped line", ["echo " + "w" * 230, 1, HOME, 1, END, 1, "q", 1, "\r"], "w" * 230 + "q", 1),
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


def run(shell, keys, raw=False):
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
    try:
        proc.terminate(force=True)
    except PermissionError:  # Windows: it is already on its way out
        pass
    if raw:
        return "".join(out)
    # CSI, OSC (ended by BEL or ESC \) and the cursor save/restore pair.
    text = re.sub(r"\x1b\[[0-9;?]*[a-zA-Z]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[78]", "", "".join(out))
    return [line.strip() for line in text.replace("\r", "\n").split("\n")], text


def check(shell, name, keys, want, times, screen="", forbidden=None):
    lines, text = run(shell, keys)
    ok = lines.count(want) >= times and screen in text and forbidden not in lines and "custom key handler" not in text
    print(f"{'ok  ' if ok else 'FAIL'} {shell:10} {name}", flush=True)
    if not ok:
        print(text[-600:])
    return not ok


def check_effects(shell):
    """Effects must show up while keys are pressed and leave the screen as they found it."""
    typed = [step for ch in "echo 'x' -n" for step in (ch, .5)]
    moves = [HOME, 1, END, 1, SHIFT_LEFT, 1, LEFT, 1, "\x7f", 1, "n", 1]
    screens, painted = [], []
    for power in ("on", "off"):
        dump = os.path.join(tmp, f"dump-{shell}-{power}.txt")
        os.environ["ANITERM_DUMP"] = dump
        aniterm("reset")
        aniterm("typing", "none")
        aniterm("backspace", "none")
        aniterm("power", power)
        output = run(shell, typed + moves + [F2, 2], raw=True)
        painted.append("48;2;" in output)
        rows = open(dump, encoding="utf-8-sig").read().splitlines() if os.path.exists(dump) else []
        screens.append(rows)
    ok = painted == [True, False] and screens[0] == screens[1] and any("echo 'x'" in r for r in screens[0])
    print(f"{'ok  ' if ok else 'FAIL'} {shell:10} effects paint and clean up", flush=True)
    if not ok:
        print("painted (on, off):", painted)
        print(*screens, sep="\n---\n")
    return not ok


def check_particles(shell):
    """With particles on, edits still do what they should and the marker is painted."""
    settings = os.path.join(tmp, "wt.json")
    open(settings, "w").write('{"profiles":{"defaults":{}}}')
    local = os.environ["LOCALAPPDATA"]
    os.environ.update(ANITERM_WT_SETTINGS=settings, LOCALAPPDATA=tmp, WT_SESSION="test")
    aniterm("reset")
    aniterm("particles", "on")
    keys = ["echo PARX", 1, "\x7f", 1, "T", 1, HOME, 1, END, 1, SHIFT_LEFT, 1, LEFT, 1, END, 1, "\r", 2,
            "\x1b[A", 1, "\r"]
    output = run(shell, keys, raw=True)
    lines, text = run(shell, keys)
    ok = lines.count("PART") >= 2 and "custom key handler" not in text and "48;2;1;254;3" in output
    # Held keys must not lose or reorder anything.
    fast, fast_text = run(shell, ["echo FAST123\x7f\x7f\x7f\r"])
    ok = ok and "FAST" in fast and "custom key handler" not in fast_text
    # Keys that interrupt typing must still leave the borrowed cells restored: the last
    # rectangle copy has to be page 2 back to page 1, never a save.
    raw = run(shell, ["abc\x03", 2, "de\x1b[3~", 2], raw=True)
    copies = re.findall(r"\[1;\d+;1;\d+;(\d);1;\d+;\d\$v", raw)
    if not copies or copies[-1] != "2" or copies.count("1") != copies.count("2"):
        print("cells not restored, rectangle copies from page:", copies[-12:])
        ok = False
    print(f"{'ok  ' if ok else 'FAIL'} {shell:10} particles", flush=True)
    if not ok:
        print(text[-900:])
    os.environ.pop("WT_SESSION")
    os.environ["LOCALAPPDATA"] = local
    return not ok


failures = 0
for shell in SHELLS:
    aniterm("reset")
    aniterm("speed", "4")
    for case in CASES:
        failures += check(shell, *case)
    failures += check_effects(shell)
    failures += check_particles(shell)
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
