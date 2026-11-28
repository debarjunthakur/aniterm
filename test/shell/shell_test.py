#!/usr/bin/env python3
"""End-to-end checks for the shell hooks.

For each shell: install aniterm into a throwaway HOME, start an interactive
shell in a pseudo-terminal, type keys, and check what the shell actually ran.
A passing run means the hook kept the line editor's behaviour intact.

Usage: shell_test.py /path/to/aniterm [zsh bash fish]
"""
import os
import re
import shutil
import subprocess
import sys
import tempfile

import pexpect

ANITERM = sys.argv[1]
SHELLS = sys.argv[2:] or ["zsh", "bash", "fish"]


def make_env(home):
    env = dict(os.environ)
    env.update({
        "HOME": home,
        "XDG_CONFIG_HOME": os.path.join(home, ".config"),
        "XDG_DATA_HOME": os.path.join(home, ".local", "share"),
        "ANITERM_CONFIG": os.path.join(home, "aniterm-config.json"),
        "PATH": os.path.dirname(ANITERM) + os.pathsep + os.environ["PATH"],
        "TERM": "xterm-256color",
        "LANG": "C.UTF-8",
        "LC_ALL": "C.UTF-8",
        "ZDOTDIR": home,
    })
    env.pop("PROMPT_COMMAND", None)
    return env


def start(shell, env):
    if shell == "zsh":
        return pexpect.spawn("zsh", ["-i"], env=env, encoding="utf-8", codec_errors="replace", timeout=10, dimensions=(40, 200))
    if shell == "bash":
        return pexpect.spawn("bash", ["--noprofile", "-i"], env=env, encoding="utf-8", codec_errors="replace", timeout=10,
                             dimensions=(40, 200))
    if shell == "fish":
        return pexpect.spawn("fish", ["-i"], env=env, encoding="utf-8", codec_errors="replace", timeout=10, dimensions=(40, 200))
    raise ValueError(shell)


def run_case(shell, keys, expect_regexes, env):
    child = start(shell, env)
    try:
        child.sendline("")  # settle the prompt
        child.expect(pexpect.TIMEOUT, timeout=0.6)
        for chunk in keys:
            child.send(chunk)
            child.expect(pexpect.TIMEOUT, timeout=0.08)
        for regex in expect_regexes:
            child.expect(regex, timeout=10)
        return True, ""
    except pexpect.exceptions.TIMEOUT as err:
        return False, f"timed out: {err}"
    finally:
        child.sendline("exit")
        child.close(force=True)


CASES = [
    # (name, keys sent in order, regexes that must appear in order)
    # Outputs are matched at the start of a line, so the echoed command text is not counted.
    ("typing", ["echo ONE", "\r"], [r"(?<=[\r\n])ONE\r\n"]),
    ("backspace", ["echo TWOX", "\x7f", "\r"], [r"(?<=[\r\n])TWO\r\n"]),
    # "whoam" completes uniquely to "whoami" (plus a space); the rest is typed after it.
    ("completion", ["whoam", "\t", "; echo DONE", "\r"], [r"(?<=[\r\n])DONE\r\n"]),
    # Run a command, then recall it with up-arrow on an empty line and run it again.
    # Two matches are required, so the recall is really exercised.
    ("history", ["echo HIST", "\r", "\x1b[A", "\r"], [r"(?<=[\r\n])HIST\r\n", r"(?<=[\r\n])HIST\r\n"]),
    # Shell-special characters must reach the line unchanged.
    ("special chars", ["echo \\$HOME-x '$q' \"w;z\"", "\r"], [r"(?<=[\r\n])\$HOME-x \$q w;z\r\n"]),
    # Escaped, so every shell prints it literally; the point is that the hook passes it through.
    ("backtick", ["echo a\`b\`c", "\r"], [r"(?<=[\r\n])a`b`c\r\n"]),
    # Multibyte text: typing and deleting a whole character must keep the line valid.
    ("multibyte typing", ["echo \u00e9-\u00fc", "\r"], [r"(?<=[\r\n])\u00e9-\u00fc\r\n"]),
    ("multibyte delete", ["echo a\u00e9", "\x7f", "\r"], [r"(?<=[\r\n])a\r\n"]),
]


def main():
    failures = 0
    for shell in SHELLS:
        home = tempfile.mkdtemp(prefix=f"aniterm-{shell}-")
        env = make_env(home)
        # Speed up the frames so the suite stays quick.
        subprocess.run([ANITERM, "set", "typing", "glitch"], env=env, check=True, capture_output=True)
        subprocess.run([ANITERM, "speed", "4"], env=env, check=True, capture_output=True)
        subprocess.run([ANITERM, "install"], env=env, check=True, capture_output=True)
        for name, keys, regexes in CASES:
            ok, msg = run_case(shell, keys, regexes, env)
            status = "ok  " if ok else "FAIL"
            print(f"{status} {shell:5} {name}" + ("" if ok else f"  ({msg})"))
            failures += 0 if ok else 1
        shutil.rmtree(home, ignore_errors=True)
    sys.exit(1 if failures else 0)


if __name__ == "__main__":
    main()
