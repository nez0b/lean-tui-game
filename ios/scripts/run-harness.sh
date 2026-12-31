#!/usr/bin/env bash
# Run core mission checks in small process batches to bound Lean memory growth.
set -euo pipefail

BUNDLE_ID="${BUNDLE_ID:-dev.nez0b.LeanVoyage}"
BATCH="${BATCH:-8}"
TOTAL="${TOTAL:-214}"
LOG="${LOG:-build/harness-batched.log}"

: >"$LOG"
sol_pass=0; sol_fail=0; tpl_fail=0; tpl_pass=0; failed_batches=0

for ((start=0; start<TOTAL; start+=BATCH)); do
  count=$BATCH
  if (( start + count > TOTAL )); then count=$((TOTAL - start)); fi
  echo "=== launching batch start=$start count=$count ===" | tee -a "$LOG"
  xcrun simctl terminate booted "$BUNDLE_ID" >/dev/null 2>&1 || true
  # console-pty streams stdout; capture until process exits
  if ! xcrun simctl launch --console-pty booted "$BUNDLE_ID" -testBatch "$start" "$count" 2>&1 | tee -a "$LOG"; then
    echo "batch failed start=$start" | tee -a "$LOG"
    failed_batches=$((failed_batches + 1))
  fi
done

echo "=== done failed_batches=$failed_batches ===" | tee -a "$LOG"
# Parse summaries
python3 - <<'PY' | tee -a "$LOG"
import re, pathlib
text = pathlib.Path("build/harness-batched.log").read_text(errors="replace")
sp=sf=tf=tp=0
summaries = list(re.finditer(r"solutions: pass=(\d+) fail=(\d+)", text))
for m in summaries:
    sp += int(m.group(1)); sf += int(m.group(2))
for m in re.finditer(r"templates: fail=(\d+) unexpectedPass=(\d+)", text):
    tf += int(m.group(1)); tp += int(m.group(2))
print(f"AGGREGATE solutions pass={sp} fail={sf}")
print(f"AGGREGATE templates fail={tf} unexpectedPass={tp}")
print(f"AGGREGATE batch summaries={len(summaries)}")
# Full core pack is 214 graded missions; require a complete pass.
ok = sf == 0 and tp == 0 and sp == 214 and tf == 214
raise SystemExit(0 if ok else 1)
PY
