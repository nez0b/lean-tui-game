-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 4. MIT.
import Voyage.Berkeley.DecisionTree

/- # One question, one flip

  `flipBit x j` is x with bit j flipped. The sensitivity of f at x counts the
  flips that f notices:

      sensitivityAt f x = (Finset.univ.filter
                            (fun j => f x ≠ f (flipBit x j))).card

  Suppose a tree for f starts by asking for bit i, and then runs a subtree that
  computes g. On every input y with y i = x i, f and g give the same answer.

  Now flip a bit j that is not i. The tree still walks into the same subtree.
  So if f notices the flip, g notices it:

      flips f notices   ⊆   {i}  ∪  flips g notices

  Asking one question adds at most one sensitive bit. That is the heart of
  the main theorem of this lecture.

  Useful facts:
  - `Finset.card_le_card : s ⊆ t → s.card ≤ t.card`
  - `Finset.card_insert_le a s : (insert a s).card ≤ s.card + 1`

  TODO: prove the small fact about flips, then the inclusion, then count.
-/

open Berkeley

variable {n : ℕ}

theorem flipBit_other (x : BoolInput n) {i j : Fin n} (h : i ≠ j) :
    flipBit x j i = x i := by
  simp [flipBit, h]

theorem flips_subset {f g : BoolFn n} (i : Fin n) (x : BoolInput n)
    (hfg : ∀ y, y i = x i → f y = g y) :
    Finset.univ.filter (fun j => f x ≠ f (flipBit x j)) ⊆
      insert i (Finset.univ.filter (fun j => g x ≠ g (flipBit x j))) := by
  intro j hj
  by_cases hji : i = j
  · simp [hji]
  · have hflip : f (flipBit x j) = g (flipBit x j) := by
      exact hfg _ (flipBit_other x hji)
    simp at hj ⊢
    right
    rw [← hfg x rfl, ← hflip]
    exact hj

theorem sensitivityAt_step {f g : BoolFn n} (i : Fin n) (x : BoolInput n)
    (hfg : ∀ y, y i = x i → f y = g y) :
    sensitivityAt f x ≤ 1 + sensitivityAt g x := by
  unfold sensitivityAt
  calc (Finset.univ.filter (fun j => f x ≠ f (flipBit x j))).card
    _ ≤ (insert i (Finset.univ.filter (fun j => g x ≠ g (flipBit x j)))).card := by
        exact Finset.card_le_card (flips_subset i x hfg)
    _ ≤ (Finset.univ.filter (fun j => g x ≠ g (flipBit x j))).card + 1 := by
        exact Finset.card_insert_le _ _
    _ = _ := Nat.add_comm _ _
