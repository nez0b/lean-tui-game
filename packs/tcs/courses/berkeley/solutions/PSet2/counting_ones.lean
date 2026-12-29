-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 2. MIT.
import Voyage.Berkeley.BitMachines

/- # Odd and even

  The second machine keeps one bit: is the number of I's so far odd?

               I
        even ◀────▶ odd          O changes nothing
      (false)      (true)        accept in even

  Here the old state matters. Two I's in a row cancel, from either state.

  The specification counts, then asks for an even total:

      countI []       = 0
      countI (O :: w) = countI w
      countI (I :: w) = 1 + countI w

      evenI_lang = { w | Even (countI w) }

  TODO: three facts about the machine, three about the language.
-/

open Berkeley Bit

theorem evenIs_step_O (st : Bool) : evenIs.step st O = st := by
  rfl

theorem evenIs_step_I (st : Bool) : evenIs.step st I = !st := by
  rfl

theorem evenIs_two_I_same_state (st : Bool) : run evenIs st [I, I] = st := by
  cases st <;> simp [run, evenIs]

theorem empty_in_evenI_lang : [] ∈ evenI_lang := by
  simp [evenI_lang, countI]

theorem II_in_evenI_lang : [I, I] ∈ evenI_lang := by
  simp [evenI_lang, countI]

theorem I_not_in_evenI_lang : [I] ∉ evenI_lang := by
  simp [evenI_lang, countI]
