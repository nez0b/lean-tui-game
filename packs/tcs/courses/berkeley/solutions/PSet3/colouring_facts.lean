-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 3. MIT.
import Voyage.Berkeley.Graph

/- # Two facts about colourings

      G.ProperOn S k c  :=  ∀ {x y}, x ∈ S → y ∈ S → G.adj x y → c x ≠ c y

  The curly brackets mean that you never write x and y: Lean reads them off
  the other arguments. So `h hx hy hadj` is a proof of `c x ≠ c y`.

  A subset relation is also a function. `hST : S ⊆ T` turns a proof of `x ∈ S`
  into a proof of `x ∈ T`, by plain application: `hST hx`.

  Useful fact:
  - `Ne.symm : a ≠ b → b ≠ a`

  TODO: flip the inequality, then shrink the set.
-/

universe u

namespace Berkeley.MyGraph

variable {V : Type u} {G : MyGraph V}

theorem ProperOn.symm {S : Finset V} {k : ℕ} {c : V → Fin k}
    (h : G.ProperOn S k c) {x y : V} (hx : x ∈ S) (hy : y ∈ S)
    (hadj : G.adj x y) : c y ≠ c x := by
  exact Ne.symm (h hx hy hadj)

theorem ProperOn.mono {S T : Finset V} {k : ℕ} {c : V → Fin k}
    (h : G.ProperOn T k c) (hST : S ⊆ T) : G.ProperOn S k c := by
  intro x y hxS hyS hxy
  exact h (hST hxS) (hST hyS) hxy

end Berkeley.MyGraph
