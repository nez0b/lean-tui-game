-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Mathlib.Tactic
import Mathlib.Data.Finset.Card
import Mathlib.Data.Fintype.Card
import Mathlib.Algebra.BigOperators.Fin
import Mathlib.InformationTheory.Hamming

/-! Codes, Hamming distance, balls, decoders and erasures: the definitions for Lecture 6. -/

namespace Berkeley

/-- A word of length `n` over the alphabet `α`: one symbol for each position. -/
abbrev Codeword (n : ℕ) (α : Type*) := Fin n → α

/-- A code: a finite set of words, all of length `n`. -/
abbrev Code (n : ℕ) (α : Type*) := Finset (Codeword n α)

variable {α : Type*} [Fintype α] [DecidableEq α] {n : ℕ}

/-- The number of positions where two words differ. Mathlib's `hammingDist` is the same number. -/
def hammingDist' (u v : Codeword n α) : ℕ :=
  (Finset.univ.filter (fun i => u i ≠ v i)).card

/-- `d` is the smallest distance between two different words of `C`. -/
def hasMinDist (C : Code n α) (d : ℕ) : Prop :=
  (∃ u ∈ C, ∃ v ∈ C, u ≠ v ∧ hammingDist u v = d) ∧
  (∀ u ∈ C, ∀ v ∈ C, u ≠ v → hammingDist u v ≥ d)

/-- Send one bit by repeating it `n` times. -/
def repetitionCode (n : ℕ) : Code n Bool :=
  {(fun _ => false), (fun _ => true)}

/-- All binary words with an even number of ones. -/
def parityCode (n : ℕ) : Code n Bool :=
  Finset.univ.filter (fun (c : Fin n → Bool) =>
    (Finset.univ.filter (fun i => c i = true)).card % 2 = 0)

/-- The [7,4,3] Hamming code: the words that pass three parity checks. -/
def hammingCode74 : Code 7 Bool :=
  Finset.univ.filter (fun (x : Fin 7 → Bool) =>
    let s0 := (x 3).xor ((x 4).xor ((x 5).xor (x 6)))
    let s1 := (x 1).xor ((x 2).xor ((x 5).xor (x 6)))
    let s2 := (x 0).xor ((x 2).xor ((x 4).xor (x 6)))
    (!s0) && (!s1) && (!s2))

/-- All words within distance `r` of `u`. -/
def hammingBall (u : Codeword n α) (r : ℕ) : Finset (Codeword n α) :=
  Finset.univ.filter (fun v => hammingDist u v ≤ r)

/-- The number of words in a ball of radius `t`, for an alphabet of size `q`. -/
def ballVol (n t q : ℕ) : ℕ :=
  ∑ i ∈ Finset.range (t + 1), Nat.choose n i * (q - 1) ^ i

/-- Nearest-word decoding: a word of `C` closest to `r`, or `none` if `C` is empty. -/
noncomputable def decode (C : Code n α) (r : Codeword n α) : Option (Codeword n α) :=
  if h : C.Nonempty then
    some (C.exists_min_image (fun c => hammingDist c r) h).choose
  else none

/-- The same decoder for a list of words, and this one runs. On a tie it keeps the first word. -/
def decodeEval (codewords : List (Fin n → α)) (r : Fin n → α) : Option (Fin n → α) :=
  codewords.foldl
    (fun best c =>
      match best with
      | none   => some c
      | some b => if hammingDist c r < hammingDist b r then some c else best)
    none

/-- A received word in which some positions are lost: `none` marks a lost position. -/
abbrev ErasedWord (n : ℕ) (α : Type*) := Fin n → Option α

/-- `c` agrees with `e` wherever `e` was not erased. -/
def consistent (c : Codeword n α) (e : ErasedWord n α) : Prop :=
  ∀ i, e i = none ∨ e i = some (c i)

instance (c : Codeword n α) (e : ErasedWord n α) : Decidable (consistent c e) :=
  Fintype.decidableForallFintype

/-- The number of lost positions. -/
def numErasures (e : ErasedWord n α) : ℕ :=
  (Finset.univ.filter (fun i => e i = none)).card

/-- The first `k` symbols of a word. -/
def project (k : ℕ) (hk : k ≤ n) (c : Codeword n α) : Codeword k α :=
  fun i => c (Fin.castLE hk i)

end Berkeley
