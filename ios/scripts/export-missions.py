#!/usr/bin/env python3
"""Export packs/core/manifest.json → ios/build/content/missions.json for the iOS app."""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
MANIFEST = REPO_ROOT / "packs" / "core" / "manifest.json"
OUT_DIR = REPO_ROOT / "ios" / "build" / "content"
OUT_FILE = OUT_DIR / "missions.json"

COURSE_AXIOMS = {
    "nng": [
        "MyNat.add_zero",
        "MyNat.add_succ",
        "MyNat.mul_zero",
        "MyNat.mul_succ",
        "MyNat.pow_zero",
        "MyNat.pow_succ",
    ],
}

NUMBER_PREFIX = re.compile(r"^\d+_")
CAMEL = re.compile(r"([a-z])([A-Z])")
HEADING = re.compile(r"(?m)^/- # (.+)$")
NUMBERED = re.compile(r"^[A-Za-z' ]+ \d+: ")


def tidy_name(unit_id: str) -> str:
    s = NUMBER_PREFIX.sub("", unit_id)
    s = CAMEL.sub(r"\1 \2", s).replace("_", " ")
    return s[:1].upper() + s[1:] if s else unit_id


def comment_end(src: str, start: int) -> int:
    depth = 0
    i = start
    while i + 1 < len(src):
        pair = src[i : i + 2]
        if pair == "/-":
            depth += 1
            i += 2
        elif pair == "-/":
            depth -= 1
            i += 2
            if depth == 0:
                return i
        else:
            i += 1
    return -1


def strip_line_comments(src: str) -> str:
    lines = []
    for line in src.split("\n"):
        if "--" in line:
            line = line.split("--", 1)[0]
        lines.append(line)
    return "\n".join(lines) + "\n"


def dedent(text: str) -> str:
    lines = text.split("\n")
    shared = -1
    for line in lines[1:]:
        if not line.strip():
            continue
        n = len(line) - len(line.lstrip(" "))
        if shared < 0 or n < shared:
            shared = n
    if lines:
        lines[0] = lines[0].strip()
    for i in range(1, len(lines)):
        lines[i] = lines[i].rstrip()
        if shared > 0 and len(lines[i]) >= shared:
            lines[i] = lines[i][shared:]
    return "\n".join(lines).strip("\n")


def split_template(src: str) -> tuple[str, str]:
    start = 0
    while True:
        i = src.find("/-", start)
        if i < 0:
            return "", src
        if src.startswith("/--", i):
            return "", src
        break
    end = comment_end(src, i)
    if end < 0:
        return "", src
    prefix = strip_line_comments(src[:i])
    if "theorem " in prefix or "def " in prefix:
        return "", src
    text = src[i + 2 : end - 2]
    if text.startswith("!"):
        text = text[1:]
    cut = end
    while cut < len(src) and src[cut] in "\n ":
        cut += 1
    nl = src[end:cut].rfind("\n")
    if nl >= 0:
        cut = end + nl + 1
    return dedent(text), src[cut:]


def lesson_title(src: str, name: str) -> str:
    m = HEADING.search(src)
    if not m:
        return name
    t = m.group(1).strip().removesuffix("-/").strip()
    t = NUMBERED.sub("", t)
    return t.replace("`", "")


def main() -> int:
    raw = json.loads(MANIFEST.read_text(encoding="utf-8"))
    missions: list[dict] = []
    for course in raw.get("courses", []):
        course_id = course["id"]
        course_axioms = COURSE_AXIOMS.get(course_id, [])
        units = {u["id"]: u for u in course.get("units", [])}
        for ex in course.get("exercises", []):
            unit_id = ex["unit"]
            unit = units.get(unit_id, {})
            key = f"{course_id}/{unit_id}/{ex['name']}"
            template = ex.get("source", "")
            lesson, _body = split_template(template)
            title = ex.get("title") or lesson_title(template, ex.get("name", ""))
            missions.append(
                {
                    "key": key,
                    "course": course_id,
                    "unit": unit_id,
                    "name": ex.get("name", ""),
                    "title": title,
                    "lesson": lesson,
                    "template": template,
                    "solution": ex.get("solution", ""),
                    "tests": ex.get("checks", ""),
                    "contracts": ex.get("contracts", ""),
                    "expectedOutput": ex.get("expectedOutput"),
                    "axioms": course_axioms,
                    "ungraded": bool(ex.get("ungraded", False)),
                }
            )

    OUT_DIR.mkdir(parents=True, exist_ok=True)
    payload = {
        "schemaVersion": raw.get("schemaVersion", 1),
        "leanToolchain": raw.get("leanToolchain", ""),
        "missions": missions,
    }
    OUT_FILE.write_text(json.dumps(payload, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"Wrote {len(missions)} missions → {OUT_FILE}")
    return 0


if __name__ == "__main__":
    sys.exit(main())