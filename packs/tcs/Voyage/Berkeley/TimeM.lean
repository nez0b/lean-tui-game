/-
Copyright (c) 2025 Sorrachai Yingchareonthawornhcai. All rights reserved.
Released under Apache 2.0 license (http://www.apache.org/licenses/LICENSE-2.0).
Authors: Sorrachai Yingchareonthawornhcai, Eric Wieser

`TimeM` comes from CSLib (github.com/leanprover/cslib, Cslib/Algorithms/Lean/TimeM.lean).
Changed here: moved to the namespace `Berkeley`, shortened to the parts the missions use.
The examples `max2`, `median3` and the notions around them are adapted from
CS 294-268 (UC Berkeley, Spring 2026), Lecture 7. MIT.
-/
import Mathlib.Tactic
import Mathlib.Data.List.Sort

/-! Programs that count their own steps: the definitions for the first half of Lecture 7. -/

namespace Berkeley

/-- A result together with what it cost to compute. -/
@[ext]
structure TimeM (T : Type*) (α : Type*) where
  /-- The result. -/
  ret : α
  /-- The cost so far. -/
  time : T

namespace TimeM

variable {T : Type*}

/-- A result that cost nothing. -/
protected def pure [Zero T] {α} (a : α) : TimeM T α := ⟨a, 0⟩

/-- Run `m`, hand its result to `f`, and add up the two costs. -/
protected def bind {α β} [Add T] (m : TimeM T α) (f : α → TimeM T β) : TimeM T β :=
  let r := f m.ret
  ⟨r.ret, m.time + r.time⟩

instance [AddZero T] : Monad (TimeM T) where
  pure := TimeM.pure
  bind := TimeM.bind

@[simp] theorem ret_pure {α} [AddZero T] (a : α) : (pure a : TimeM T α).ret = a := rfl
@[simp] theorem time_pure {α} [AddZero T] (a : α) : (pure a : TimeM T α).time = 0 := rfl
@[simp] theorem ret_bind {α β} [AddZero T] (m : TimeM T α) (f : α → TimeM T β) :
    (m >>= f).ret = (f m.ret).ret := rfl
@[simp] theorem time_bind {α β} [AddZero T] (m : TimeM T α) (f : α → TimeM T β) :
    (m >>= f).time = m.time + (f m.ret).time := rfl

/-- Spend `c`, compute nothing. -/
def tick (c : T) : TimeM T PUnit := ⟨.unit, c⟩

@[simp] theorem ret_tick (c : T) : (tick c).ret = () := rfl
@[simp] theorem time_tick (c : T) : (tick c).time = c := rfl

/-- `✓[c] x` spends `c`, then runs `x`. -/
macro "✓[" c:term "]" body:doElem : doElem => `(doElem| do TimeM.tick $c; $body:doElem)

/-- `✓ x` spends 1, then runs `x`. -/
macro "✓" body:doElem : doElem => `(doElem| ✓[1] $body)

/-- `⟪m⟫` is the result of `m`, without its cost. -/
scoped notation:max "⟪" tm "⟫" => (TimeM.ret tm)

/-- The larger of two numbers, with one comparison. -/
def max2 (x y : ℕ) : TimeM ℕ ℕ := do
  ✓
  if x ≤ y then
    return y
  else
    return x

variable {α : Type} [LinearOrder α]

/-- The middle one of three values. -/
def median3 (a b c : α) : TimeM ℕ α := do
  ✓
  if a ≤ b then
    ✓
    if b ≤ c then
      return b
    else
      ✓
      if a ≤ c then
        return c
      else
        return a
  else
    ✓
    if a ≤ c then
      return a
    else
      ✓
      if b ≤ c then
        return c
      else
        return b

/-- `x` lies between two of the three values. -/
def isMedian (x a b c : α) : Prop :=
  (a ≤ x ∧ x ≤ b) ∨ (b ≤ x ∧ x ≤ a) ∨
  (a ≤ x ∧ x ≤ c) ∨ (c ≤ x ∧ x ≤ a) ∨
  (b ≤ x ∧ x ≤ c) ∨ (c ≤ x ∧ x ≤ b)

/-- Every entry is at most every later one. -/
abbrev IsSorted (xs : List α) : Prop := List.Pairwise (· ≤ ·) xs

/-- The recurrence for insertion sort: 0, then add 0, 1, 2, ... -/
def timeInsertionSortRec : Nat → Nat
  | 0 => 0
  | n + 1 => timeInsertionSortRec n + n

end TimeM
end Berkeley
