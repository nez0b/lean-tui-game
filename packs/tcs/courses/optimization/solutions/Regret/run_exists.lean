import Regret.nearest_exists

/- # The algorithm really runs

  Your theorems say "if `x` is a run of the algorithm, then ...". If no run
  existed, they would be true and worthless. So build one.

  The gradient may depend on the current point, so the opponent is a function
  `g t y`: the vector shown in round `t` when you play `y`. You want

      x 0 = x₀,       x (t+1) = a nearest point to  x t - η • g t (x t)

  Two tools do it:

  - `choose proj hproj using h`, for `h : ∀ y, ∃ p, IsNearest K y p`, gives a
    function `proj : E → E` with `hproj : ∀ y, IsNearest K y (proj y)`. This is
    the axiom of choice, as a tactic.
  - `Nat.rec x₀ (fun t xt => ...) t` is recursion on `t`: start at `x₀`, and make
    the value at `t + 1` from `t` and the value `xt` at `t`. Both equations then
    hold by definition, so `rfl` proves the first.

  The second theorem is a small one you will use often: a run never leaves `K`.

  Useful fact:
  - `nearest_exists hne hcl hK y : ∃ p, IsNearest K y p`; here `hne` can be
    `⟨x₀, h₀⟩`

  TODO: build the run. Then prove `run_stays` by looking at `t`: either it is the
  start, or it came out of a projection.
-/

theorem run_exists {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]
    [CompleteSpace E] {K : Set E} (hcl : IsClosed K) (hK : Convex ℝ K) {x₀ : E}
    (h₀ : x₀ ∈ K) (η : ℝ) (g : ℕ → E → E) :
    ∃ x : ℕ → E, x 0 = x₀ ∧ ∀ t, IsNearest K (x t - η • g t (x t)) (x (t + 1)) := by
  choose proj hproj using nearest_exists ⟨x₀, h₀⟩ hcl hK
  exact ⟨fun t => Nat.rec x₀ (fun t xt => proj (xt - η • g t xt)) t, rfl,
    fun t => hproj _⟩

theorem run_stays {E : Type*} [NormedAddCommGroup E] {K : Set E} {x y : ℕ → E}
    (h₀ : x 0 ∈ K) (hx : ∀ t, IsNearest K (y t) (x (t + 1))) (t : ℕ) : x t ∈ K := by
  cases t with
  | zero => exact h₀
  | succ n => exact (hx n).1
