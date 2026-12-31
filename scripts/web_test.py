#!/usr/bin/env python3
"""Checks every mission of the web version in a real browser, with the game's own code.

  WEB_TAGS=webtest WEB_OUT=/some/www/webtest scripts/build-web.sh /webtest
  python3 -m http.server -d /some/www 8791   (or any other server)
  scripts/web_test.py http://127.0.0.1:8791/webtest/

Every reference solution must pass. Untouched templates, templates with an unknown
name for each sorry, and cheats must not.
Needs agent-browser. Each tab takes about 1.3 GB, so there are four.
"""
import concurrent.futures, json, subprocess, sys, time

URL, TABS = sys.argv[1], 4
ONLY = sys.argv[2] if len(sys.argv) > 2 else ""

RUN = """(async () => {
  window.verdicts = []; window.finished = 0;
  const judge = async (kind, m, text) => { const v = JSON.parse(await voyageJudge(m, text)); v.kind = kind; verdicts.push(v); };
  const mine = voyageMissions().filter((m) => m.startsWith(%s)).filter((_, i) => i %% %d === %d);
  for (const m of mine) {
    const [template, solution] = voyageTexts(m);
    await judge("template", m, template);
    await judge("solution", m, solution);
    await judge("broken", m, template.replaceAll("sorry", "undefined_thing"));
  }
  if (%d === 0) for (const [kind, m, text] of %s) {
    const [template, solution] = voyageTexts(m);
    await judge(kind, m, text.replace("TEMPLATE", () => template).replace("SOLUTION", () => solution));
  }
  window.finished = 1;
})(); 0"""

G = 'intro/00_intro/intro1'
T = 'intro/21_cases_have/cases2'
THEOREM = '''theorem zero_or_pos (n : Nat) : n = 0 ∨ n > 0 := by
  %s
theorem bool_and_comm (a b : Bool) : (a && b) = (b && a) := by
  %s
'''
CHEATS = [
    ["cheat: sorry", G, "def greeting : String := sorry"],
    ["cheat: other type", G, 'def greeting : Nat := 5'],
    ["cheat: other value", G, 'def greeting : String := "x"'],
    ["cheat: own axiom", G, 'axiom cheat : String\nnoncomputable def greeting : String := cheat'],
    ["cheat: unknown import", G, 'import Mathlib\nSOLUTION'],
    ["honest theorem", T, THEOREM % ("omega", "revert a b; decide")],
    ["cheat: axiom in a theorem", T, "axiom cheat {p : Prop} : p\n" + THEOREM % ("exact cheat", "exact cheat")],
    ["cheat: native_decide", T, THEOREM % ("omega", "revert a b; native_decide")],
    ["after the cheats", G, "SOLUTION"],
]


def browser(tab, *args, text=None):
    r = subprocess.run(["agent-browser", "--session", tab, *args], input=text, capture_output=True, text=True, timeout=90)
    return r.stdout.strip().split("\n")[-1]


def work(i):
    tab = f"webtest{i}"
    browser(tab, "open", URL)
    try:
        for _ in range(60):
            if browser(tab, "eval", "!!window.voyageJudge && !!window.voyageKeys") == "true":
                break
            time.sleep(1)
        else:
            raise SystemExit(f"tab {i}: the game did not start")
        browser(tab, "eval", "--stdin", text=RUN % (json.dumps(ONLY), TABS, i, i, json.dumps(CHEATS)))
        end = time.time() + 400
        while browser(tab, "eval", "window.finished") != "1" and time.time() < end:
            time.sleep(2)
        return json.loads(json.loads(browser(tab, "eval", "JSON.stringify([verdicts, finished, voyageMissions().length])")))
    finally:
        browser(tab, "close")


def main():
    began = time.time()
    with concurrent.futures.ThreadPoolExecutor(TABS) as pool:
        tabs = list(pool.map(work, range(TABS)))
    verdicts = [v for t in tabs for v in t[0]]
    json.dump(verdicts, open("/tmp/web_test.json" if len(sys.argv) < 4 else sys.argv[3], "w"), indent=1, ensure_ascii=False)
    bad = [v for v in verdicts if (v["outcome"] == "passed") != (v["kind"] in ("solution", "honest theorem", "after the cheats")) or v["outcome"].startswith("error")]
    for v in bad:
        print(v["kind"], v["mission"], v["outcome"], v["detail"][:200], v["axioms"], str(v["diagnostics"])[:400], str(v["checks"])[:400])
    for v in verdicts:
        if v["kind"].startswith(("cheat", "honest", "after")):
            print(f'{v["kind"]}: {v["outcome"]}')
    ms = sorted(v["ms"] for v in verdicts)
    solved = sum(v["kind"] == "solution" for v in verdicts)
    print(f"{solved} of {tabs[0][2]} missions, {len(bad)} problems, median {ms[len(ms) // 2]} ms, slowest {ms[-1]} ms, {time.time() - began:.0f} s")
    if bad or not all(t[1] for t in tabs) or (not ONLY and solved != tabs[0][2]):
        sys.exit(1)


main()
