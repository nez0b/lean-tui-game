-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 3. MIT.
import Voyage.Berkeley.Graph

/- # Dropping never lengthens

  This is the second fact that Lecture 5 took on trust. `p.dropTo x hx` walks
  along p until it stands on x, and returns the rest:

      dropTo nil           x = nil                   x can only be u
      dropTo (cons h rest) x = cons h rest           if u = x
                             = dropTo rest x         otherwise

  So it returns a suffix, and a suffix is no longer than the whole.

  The definition contains a `cast`. When x = u, the walk has type `Walk u v`
  and the answer must have type `Walk x v`. These are equal, but Lean wants to
  be told. After `subst h_eq`, which replaces one name by the other everywhere,
  the cast does nothing and `simp` removes it.

  Useful facts:
  - `simp [dropTo, h_eq]` takes the "otherwise" branch when `h_eq : ¬u = x`
  - `Nat.le_succ n : n ≤ succ n`
  - `le_trans : a ≤ b → b ≤ c → a ≤ c`

  TODO: the empty walk is done. Finish the two cases of the step.
-/

universe u

namespace Berkeley.MyGraph.Walk

variable {V : Type u} [DecidableEq V] {G : MyGraph V}

theorem length_dropTo_le {u v : V} (p : Walk (G := G) u v) (x : V)
    (hx : x ∈ p.toList) :
    (p.dropTo x hx).length ≤ p.length := by
  induction p with
  | nil =>
    rcases (by simpa [toList] using hx) with rfl
    simp [dropTo, length]
  | @cons u v w h_adj p_rest ih =>
    have hx' : x = u ∨ x ∈ p_rest.toList := by
      simpa [toList] using hx
    by_cases h_eq : u = x
    · subst h_eq
      simp [dropTo, length]
    · have h_rest : x ∈ p_rest.toList := by
        cases hx' with
        | inl h0 => exact (h_eq h0.symm).elim
        | inr ht => exact ht
      have ih' := ih h_rest
      simpa [dropTo, h_eq, length] using le_trans ih' (Nat.le_succ _)

end Berkeley.MyGraph.Walk
