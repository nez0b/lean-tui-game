-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 2. MIT.
import PSet2.running_words
import Voyage.Berkeley.BitMachines

/- # The last letter decides

  Now for a word of any length. Write it as w ++ [I]. By `run_append`, first
  read all of w, then the final I. Whatever state w led to, the final I sends
  the machine to `true`.

  To go from the run to acceptance, unfold `accepts`:

      accepts M w = M.accept (run M M.start w)

  `endsWithI.start` is `false` by definition, but `rw` compares expressions as
  they are written, not what they compute to. The line `h_start` tells it.

  Useful facts:
  - `run_append M q w₁ w₂ : run M q (w₁ ++ w₂) = run M (run M q w₁) w₂`

  TODO: prove the two runs, then the two verdicts.
-/

open Berkeley Bit

theorem endsWithI_run_ends_with_I (w : List Bit) :
    run endsWithI false (w ++ [I]) = true := by
  simp [run_append, run, endsWithI]

theorem endsWithI_run_ends_with_O (w : List Bit) :
    run endsWithI false (w ++ [O]) = false := by
  simp [run_append, run, endsWithI]

theorem endsWithI_accepts_suffix_I (w : List Bit) :
    accepts endsWithI (w ++ [I]) = true := by
  have h_start : endsWithI.start = false := rfl
  rw [accepts, h_start, endsWithI_run_ends_with_I]
  rfl

theorem endsWithI_rejects_suffix_O (w : List Bit) :
    accepts endsWithI (w ++ [O]) = false := by
  have h_start : endsWithI.start = false := rfl
  rw [accepts, h_start, endsWithI_run_ends_with_O]
  rfl
