-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 2. MIT.
import PSet2.running_words
import Voyage.Berkeley.BitMachines

/- # A stronger claim is easier

  Try to prove "started in `false`, the machine accepts w exactly when w has an
  even number of I's" by induction. It fails. After reading one I the machine
  is in `true`, and the induction hypothesis says nothing about that state.

  So prove more. For every start state st:

      accept (run evenIs st w)  =  if Even (countI w) then !st else st

      started even, saw an even number:  accept
      started even, saw an odd number:   reject
      started odd:                       the other way round

  A stronger claim gives a stronger induction hypothesis. This is the single
  most useful trick in program verification, where it is called finding the
  invariant.

  The three machine tests at the top are there to warm up on.

  Useful facts:
  - `run_append`, `run_singleton`      from "Reading in two sittings"
  - `Nat.even_add_one : Even (n + 1) ↔ ¬Even n`
  - `Nat.not_even_iff_odd : ¬Even n ↔ Odd n`

  TODO: three tests, then the invariant, then the theorem.
-/

open Berkeley Bit

theorem evenIs_accepts_empty : accepts evenIs [] = true := by
  simp [accepts, run, evenIs]

theorem evenIs_accepts_II : accepts evenIs [I, I] = true := by
  simp [accepts, run, evenIs]

theorem evenIs_rejects_I : accepts evenIs [I] = false := by
  simp [accepts, run, evenIs]

theorem evenIs_language_correct : evenIs.language = evenI_lang := by
  ext w
  simp [DFA.language, evenI_lang, accepts]
  have h_gen : ∀ st, evenIs.accept (run evenIs st w)
      = (if Even (countI w) then !st else st) := by
    induction w with
    | nil =>
      intro st
      simp [run, countI, evenIs]
    | cons a w ih =>
      intro st
      cases a
      · specialize ih (evenIs.step st O)
        rw [← List.singleton_append]
        rw [run_append, run_singleton, ih]
        simp [evenIs, countI]
      · specialize ih (evenIs.step st I)
        rw [← List.singleton_append]
        rw [run_append, run_singleton, ih]
        simp [evenIs, countI]
        simp [Nat.add_comm, Nat.even_add_one]
        simp [← Nat.not_even_iff_odd]
  rw [h_gen]
  simp [evenIs]
