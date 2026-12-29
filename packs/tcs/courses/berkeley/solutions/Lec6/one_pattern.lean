-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Voyage.Berkeley.Codes

/- # Count one pattern of errors

  Fix a word u and a set s of positions. How many words differ from u at
  exactly the positions in s?

      u       = a b c d e              alphabet of size q
      s       =   *   *
      choices   1 · 1 · 1              outside s: keep the symbol of u
                  ·   ·
                 q-1 q-1               inside s: any other symbol

  The positions are independent, so multiply: (q - 1) ^ |s|.

  In Lean, `Fintype.piFinset t` is the set of all functions v with `v j ∈ t j`
  at every j, and its size is the product of the sizes:

  - `Fintype.card_piFinset t : (piFinset t).card = ∏ j, (t j).card`
  - `Finset.card_erase_of_mem : a ∈ s → (s.erase a).card = s.card - 1`

  The words you want are those with v j ∈ univ.erase (u j) for j in s, and
  v j ∈ {u j} for the others.

  TODO: check that description at one position j, then count.
-/

namespace Berkeley

variable {α : Type*} [Fintype α] [DecidableEq α] {n : ℕ}

theorem pattern_card (u : Codeword n α) (s : Finset (Fin n)) :
    (Finset.univ.filter (fun v : Codeword n α =>
      Finset.univ.filter (fun j => u j ≠ v j) = s)).card
      = (Fintype.card α - 1) ^ s.card := by
  have hpi : (Finset.univ.filter (fun v : Codeword n α =>
      Finset.univ.filter (fun j => u j ≠ v j) = s))
      = Fintype.piFinset (fun j => if j ∈ s then Finset.univ.erase (u j) else {u j}) := by
    ext v
    simp only [Finset.mem_filter, Finset.mem_univ, true_and, Fintype.mem_piFinset,
      Finset.ext_iff]
    refine forall_congr' fun j => ?_
    by_cases hj : j ∈ s <;> simp [hj, eq_comm]
  rw [hpi, Fintype.card_piFinset]
  calc ∏ j, (if j ∈ s then Finset.univ.erase (u j) else {u j}).card
      = ∏ j, (if j ∈ s then Fintype.card α - 1 else 1) := by
        refine Finset.prod_congr rfl fun j _ => ?_
        by_cases hj : j ∈ s <;> simp [hj, Finset.card_erase_of_mem]
    _ = (Fintype.card α - 1) ^ s.card := by
        simp

end Berkeley
