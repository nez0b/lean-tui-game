# Lecture 8: reductions

A reduction turns every instance of problem A into an instance of problem B, with the same
answer. If B were easy, A would be easy. So if A is hard, B is hard.

    instance of A ──▶ │ translate │ ──▶ instance of B
         │                                   │
         └───────── yes  exactly when  yes ──┘

In Lean, the correctness of a reduction is one `↔`:

    theorem reduction (x : A) : IsYesA x ↔ IsYesB (translate x)

The two directions have names. Completeness turns a solution of `x` into a solution of
`translate x`. Soundness goes back. If you forget soundness, "always say yes" would count
as a translation.

```lean
import Voyage.Berkeley.Partition

namespace Berkeley

/-- Multiply every weight and the target by 2. -/
example {U : Type*} [Fintype U] (w : U → ℕ) (T : ℕ) :
    SubsetSum w T ↔ SubsetSum (fun a => 2 * w a) (2 * T) := by
  constructor
  · intro ⟨S, hS⟩
    exact ⟨S, by rw [← Finset.mul_sum, hS]⟩
  · intro ⟨S, hS⟩
    rw [← Finset.mul_sum] at hS
    exact ⟨S, by omega⟩
```

Both directions use the same set `S`. In the lecture's reductions you must build a new
solution each time, and that is where the ideas are.

What these theorems leave out: that the translation runs in polynomial time. Lean checks
the answer, not the running time. For the reductions here you can see it by looking.

## Sums over a set and its complement

`Partition v` asks for a set that weighs as much as its complement. The lemma you need is

    Finset.sum_add_sum_compl S f :  ∑ i ∈ S, f i + ∑ i ∈ Sᶜ, f i = ∑ i, f i

```lean
import Mathlib.Algebra.BigOperators.Group.Finset.Basic
import Mathlib.Tactic

example {U : Type*} [Fintype U] [DecidableEq U] (v : U → ℕ) (S : Finset U)
    (h : ∑ b ∈ S, v b = ∑ b ∈ Sᶜ, v b) : 2 * ∑ b ∈ S, v b = ∑ b, v b := by
  have hadd := Finset.sum_add_sum_compl S v
  omega
```

`omega` treats each sum as an unknown number. State the facts that link the sums, and leave
the rest to it.

## Gadgets, and let the machine look

The second reduction builds a small graph for each clause. Whether a gadget works is a
question about a few colours and a few truth values, so `decide` can answer it.

```lean
example : ∀ a b c : Fin 3, a ≠ b → b ≠ c → a ≠ c → a + b + c = 0 := by decide
```

Keep such facts separate, with every variable after a `∀`. Then the main proof reads like
the picture, and the finite checking is out of the way.
