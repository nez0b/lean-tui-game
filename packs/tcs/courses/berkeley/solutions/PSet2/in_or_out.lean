-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 2. MIT.
import Voyage.Berkeley.BitMachines

/- # Specification and machine

  Two descriptions of the same words. One says what we want, the other is a
  machine that hopefully does it.

      the specification                      the machine

      endsWithIWord []       = False         start in false
      endsWithIWord [O]      = False         O sends you to false
      endsWithIWord [I]      = True          I sends you to true
      endsWithIWord (_ :: w) = endsWithIWord w    accept in true

      endsWithI_lang = { w | endsWithIWord w }

  The specification looks ahead through the word. The machine only remembers.
  Before proving that they agree on all words, test both on tiny ones.

  TODO: two facts about the specification, three about the machine.
-/

open Berkeley Bit

theorem I_in_endsWithI_lang : [I] ∈ endsWithI_lang := by
  simp [endsWithI_lang, endsWithIWord]

theorem O_not_in_endsWithI_lang : [O] ∉ endsWithI_lang := by
  simp [endsWithI_lang, endsWithIWord]

theorem endsWithI_accepts_I : accepts endsWithI [I] = true := by
  simp [accepts, run, endsWithI]

theorem endsWithI_rejects_O : accepts endsWithI [O] = false := by
  simp [accepts, run, endsWithI]

theorem endsWithI_rejects_empty : accepts endsWithI [] = false := by
  simp [accepts, run, endsWithI]
