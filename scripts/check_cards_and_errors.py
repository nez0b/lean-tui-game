#!/usr/bin/env python3
"""Check content/cards/cards.json and content/errors.json against real Lean.

  check_cards_and_errors.py [cards|errors] [--pack core|tcs] [--only TEXT] [--show]

Cards: every source compiles with no error, warning or sorry, holds one proof of
2 to 6 tactic lines, and uses the tactic it is about.
Errors: every sample produces a message that its own note explains. The game takes
the first note that matches, so an earlier note must not catch it, neither for that
message alone nor for the whole output. Core samples run on both Lean versions.

Uses the pinned toolchains of packs/core and packs/tcs (run `lake build` there
first), at most three Lean processes, each with a memory cap and a timeout.
--show prints what each sample produced and which note explains each message.
"""
import argparse, json, os, re, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
WORKERS, MEMORY_MB, TIMEOUT_S = 3, 6000, 120
# The game matches with Go's regexp, which has no lookaround or backreferences.
NOT_GO = re.compile(r"\(\?[=!<]|\\[1-9]|\\Z")
FORBIDDEN = re.compile(r"\b(sorry|admit|native_decide|axiom)\b")


def lean_env(pack):
    out = subprocess.run(["lake", "env", "printenv", "LEAN_PATH"], cwd=ROOT / "packs" / pack, capture_output=True, text=True, check=True)
    return dict(os.environ, LEAN_PATH=out.stdout.strip())


def run(env, pack, source):
    """Compile one file; return its messages in order as (severity, text)."""
    with tempfile.TemporaryDirectory(prefix="voyage-") as tmp:
        path = Path(tmp) / "Check.lean"
        path.write_text(source, encoding="utf-8")
        args = ["lean", "--json", "-M", str(MEMORY_MB), "-j", "2", f"--root={tmp}", str(path)]
        try:
            r = subprocess.run(args, cwd=ROOT / "packs" / pack, env=env, capture_output=True, text=True, timeout=TIMEOUT_S)
        except subprocess.TimeoutExpired:
            return [("crash", f"no answer after {TIMEOUT_S}s")]
    messages = []
    for line in r.stdout.splitlines():
        try:
            m = json.loads(line)
            messages.append((m["severity"], m["data"]))
        except (json.JSONDecodeError, KeyError, TypeError):
            messages.append(("crash", line))
    if r.stderr.strip():
        messages.append(("crash", r.stderr.strip()))
    if r.returncode and not any(s in ("error", "crash") for s, _ in messages):
        messages.append(("crash", f"lean exited with code {r.returncode}"))
    return messages


def tactic_lines(source):
    """Lines after the first line ending in `by`, without blank and case lines."""
    lines = source.rstrip("\n").split("\n")
    start = next((i for i, l in enumerate(lines) if l.endswith(":= by")), None)
    if start is None:
        return []
    return [l.strip() for l in lines[start + 1:] if l.strip() and not l.strip().startswith("|")]


def check_card(card, envs):
    source, pack, problems = card["source"], card["pack"], []
    tactics = tactic_lines(source)
    imports = re.findall(r"^import (\S+)", source, re.M)
    if not 2 <= len(tactics) <= 6:
        problems.append(f"{len(tactics)} tactic lines, want 2 to 6")
    if len(re.findall(r"^(?:example|theorem|lemma)\b", source, re.M)) != 1:
        problems.append("wants exactly one proof")
    names = [n.strip() for n in card["name"].split("/")]
    if not any(re.search(rf"(?<!\w){re.escape(n)}(?![\w?!'])", " ".join(tactics)) for n in names):
        problems.append(f"the proof never uses {card['name']}")
    if FORBIDDEN.search(source):
        problems.append("contains sorry, admit, native_decide or an axiom")
    if (pack == "core") != (not imports) or "Mathlib" in imports:
        problems.append(f"imports {imports} do not suit pack {pack}")
    messages = run(envs[pack], pack, source)
    problems += [f"{s}: {t}" for s, t in messages if s != "information"]
    return problems, messages


def check_error(note, notes, envs, packs):
    def explain(text):
        return next((n["id"] for n in notes if n["re"].search(text)), None)
    problems, shown = [], []
    if note["pack"] not in ("core", "tcs"):
        return [f"unknown pack {note['pack']!r}"], shown
    if NOT_GO.search(note["match"]):
        problems.append("the pattern uses something Go's regexp does not have")
    if note["pack"] == "core" and re.search(r"^import ", note["sample"], re.M):
        problems.append("a core sample cannot import anything")
    for pack in (["core", "tcs"] if note["pack"] == "core" else ["tcs"]):
        if pack not in packs:
            continue
        messages = run(envs[pack], pack, note["sample"])
        texts = [t for _, t in messages]
        shown += [(f"{pack} {s} -> {explain(t)}", t) for s, t in messages]
        if any(s == "crash" for s, _ in messages):
            problems.append(f"{pack}: {[t for s, t in messages if s == 'crash']}")
        elif not any(note["re"].search(t) for t in texts):
            problems.append(f"{pack}: no message matches; Lean said {texts}")
        elif note["id"] not in map(explain, texts):
            problems.append(f"{pack}: caught first by {[explain(t) for t in texts]}")
        elif explain("\n".join(texts)) != note["id"]:
            problems.append(f"{pack}: for the whole output, caught first by {explain(chr(10).join(texts))}")
    return problems, shown


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("what", nargs="?", choices=["cards", "errors"])
    p.add_argument("--pack", choices=["core", "tcs"], help="run only this toolchain")
    p.add_argument("--only", default="", help="only ids that contain this text")
    p.add_argument("--show", action="store_true", help="print every message")
    args = p.parse_args()
    packs = [args.pack] if args.pack else ["core", "tcs"]
    envs = {pack: lean_env(pack) for pack in packs}
    cards = json.loads((ROOT / "content/cards/cards.json").read_text(encoding="utf-8"))
    notes = json.loads((ROOT / "content/errors.json").read_text(encoding="utf-8"))
    for n in notes:
        n["re"] = re.compile(n["match"], re.ASCII)
    jobs = []
    if args.what != "errors":
        jobs += [("card", c["id"], check_card, (c, envs)) for c in cards if c["pack"] in packs and args.only in c["id"]]
    if args.what != "cards":
        jobs += [("error", n["id"], check_error, (n, notes, envs, packs)) for n in notes
                 if (n["pack"] in packs or n["pack"] == "core") and args.only in n["id"]]
    failed = 0
    with ThreadPoolExecutor(WORKERS) as pool:
        for (kind, name, _, _), (problems, shown) in zip(jobs, pool.map(lambda j: j[2](*j[3]), jobs)):
            failed += bool(problems)
            for problem in problems:
                print(f"{kind} {name}: {problem}")
            if args.show:
                for head, text in shown:
                    print(f"  {kind} {name} [{head}] {text.rstrip()}")
    counts = {k: sum(j[0] == k for j in jobs) for k in ("card", "error")}
    print(f"checked {counts['card']} cards and {counts['error']} error notes on {' and '.join(packs)}: {failed} with problems")
    sys.exit(bool(failed) or not jobs)


main()
