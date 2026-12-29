-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 2. MIT.
import Voyage.Berkeley.BitMachines

/- # One letter at a time

  The machine from Lecture 3 that remembers whether the last letter was an I:

      state false:  the last letter was O, or nothing has been read
      state true:   the last letter was I

               I
         ┌──────────▶ ┌──────┐
      false           │ true │   accepting
         ◀──────────┘ └──────┘
               O

  What it remembers does not depend on the state it was in. Lean sees that by
  computing, even though `st` is unknown: `step` never looks at it.

  TODO: check two steps and two short runs.
-/

open Berkeley Bit

theorem endsWithI_step_O (st : Bool) : endsWithI.step st O = false := by
  rfl

theorem endsWithI_step_I (st : Bool) : endsWithI.step st I = true := by
  rfl

theorem endsWithI_run_false_O : run endsWithI false [O] = false := by
  simp [run, endsWithI]

theorem endsWithI_run_false_I : run endsWithI false [I] = true := by
  simp [run, endsWithI]
